package actions

import (
	"context"
	"fmt"
	"io"
	"io/fs"
	"time"

	"github.com/kooler/MiddayCommander/internal/vfs"
)

// copyChunk is the max bytes copied between progress reports / cancel checks.
const copyChunk = 256 * 1024

// progressInterval throttles per-file byte progress reports.
const progressInterval = 80 * time.Millisecond

// PartSuffix names the scratch file a transfer writes to before the rename.
const PartSuffix = ".mdc-part"

// Copy recursively copies sources into destDir, which may be on a different
// filesystem. Cancellable via ctx.
func Copy(ctx context.Context, sources []vfs.FileRef, destDir vfs.FileRef, progressFn func(Progress)) error {
	totalFiles, totalBytes := countFilesAndBytes(sources)
	p := Progress{
		Op:         OpCopy,
		TotalFiles: totalFiles,
		TotalBytes: totalBytes,
	}

	for _, src := range sources {
		if err := ctx.Err(); err != nil {
			return ErrCancelled
		}

		info, err := statRef(src)
		if err != nil {
			return fmt.Errorf("stat %s: %w", src.Path, err)
		}

		dst := destDir.Join(src.Base())

		if info.IsDir() {
			if err := checkNotInside(src, dst); err != nil {
				return err
			}
			if err := copyDir(ctx, src, dst, &p, progressFn); err != nil {
				return err
			}
		} else {
			if err := copyFile(ctx, src, dst, info, &p, progressFn); err != nil {
				return err
			}
		}
	}

	return nil
}

// CopyAs copies a single source to destPath (a full path, not a directory).
// Used for single-item copy where the user may have renamed the target.
func CopyAs(ctx context.Context, source, destPath vfs.FileRef, progressFn func(Progress)) error {
	info, err := statRef(source)
	if err != nil {
		return fmt.Errorf("stat %s: %w", source.Path, err)
	}

	if vfs.SamePath(source, destPath) {
		return fmt.Errorf("source and destination are the same: %s", source.Path)
	}

	totalFiles, totalBytes := countFilesAndBytes([]vfs.FileRef{source})
	p := Progress{
		Op:         OpCopy,
		TotalFiles: totalFiles,
		TotalBytes: totalBytes,
	}

	if info.IsDir() {
		if err := checkNotInside(source, destPath); err != nil {
			return err
		}
		return copyDir(ctx, source, destPath, &p, progressFn)
	}
	return copyFile(ctx, source, destPath, info, &p, progressFn)
}

// checkNotInside refuses to copy a directory to itself or somewhere beneath
// it, where the copy would keep finding its own output.
func checkNotInside(src, dst vfs.FileRef) error {
	if vfs.Inside(src, dst) {
		return fmt.Errorf("cannot copy %s into itself: %s", src.Path, dst.Path)
	}
	return nil
}

// statRef does not follow a final symlink, so a link is copied as the file it
// points at rather than recursed into as a directory.
func statRef(ref vfs.FileRef) (fs.FileInfo, error) {
	if l, ok := ref.FS.(vfs.Lstater); ok {
		return l.Lstat(ref.Path)
	}
	return ref.FS.Stat(ref.Path)
}

func writableAt(ref vfs.FileRef) (vfs.WritableFS, error) {
	w, ok := ref.Writable()
	if !ok {
		return nil, fmt.Errorf("%s is read-only", ref.Path)
	}
	return w, nil
}

// applyMode is best-effort: backends without Chmod keep their own default.
func applyMode(w vfs.WritableFS, ref vfs.FileRef, mode fs.FileMode) {
	c, ok := w.(vfs.Chmoder)
	if !ok {
		return
	}
	_ = c.Chmod(ref.Path, mode.Perm())
}

func copyFile(ctx context.Context, src, dst vfs.FileRef, info fs.FileInfo, p *Progress, progressFn func(Progress)) error {
	// Copying a file onto itself has nothing to do, and would lose whatever
	// the copy does not carry over.
	if vfs.SamePath(src, dst) {
		return fmt.Errorf("source and destination are the same: %s", src.Path)
	}

	p.Current = src.Base()
	p.FileTotalBytes = info.Size()
	p.FileDoneBytes = 0
	if progressFn != nil {
		progressFn(*p)
	}

	w, err := writableAt(dst)
	if err != nil {
		return err
	}

	srcFile, err := src.FS.Open(src.Path)
	if err != nil {
		return fmt.Errorf("open %s: %w", src.Path, err)
	}
	defer srcFile.Close()

	// Writing to a scratch name and renaming on success means a cancelled
	// transfer leaves nothing that could be mistaken for a complete file, and
	// does not destroy a file already at the destination.
	partPath := dst.Path + PartSuffix
	dstFile, err := w.Create(partPath)
	if err != nil {
		return fmt.Errorf("create %s: %w", dst.Path, err)
	}
	closed := false
	completed := false
	defer func() {
		if !closed {
			_ = dstFile.Close()
		}
		if !completed {
			_ = w.Remove(partPath)
		}
	}()

	var reader io.Reader = srcFile
	if wt, ok := srcFile.(io.WriterTo); ok && src.Kind == vfs.KindSSH {
		ahead, stop := readAhead(wt)
		defer stop()
		reader = ahead
	}

	lastReport := time.Now()
	pr := &progressReader{ctx: ctx, r: reader, onRead: func(n int) {
		p.FileDoneBytes += int64(n)
		p.DoneBytes += int64(n)
		if progressFn != nil && time.Since(lastReport) >= progressInterval {
			progressFn(*p)
			lastReport = time.Now()
		}
	}}

	var cerr error
	if cw, ok := dstFile.(concurrentWriter); ok {
		// SFTP: keep many write requests in flight instead of waiting for
		// each reply. Gaps left by a failed write don't matter, since the
		// part file is removed.
		_, cerr = cw.ReadFromWithConcurrency(pr, 0)
	} else {
		_, cerr = io.CopyBuffer(writerOnly{dstFile}, pr, make([]byte, copyChunk))
	}
	// The SFTP writer takes io.ErrUnexpectedEOF for a normal end of file, which
	// would pass off a truncated source as a complete copy.
	if cerr == nil {
		cerr = pr.err
	}
	if cerr != nil {
		if ctx.Err() != nil {
			return ErrCancelled
		}
		if pr.err != nil {
			return fmt.Errorf("read %s: %w", src.Path, pr.err)
		}
		return fmt.Errorf("write %s: %w", dst.Path, cerr)
	}

	// Over SFTP the write only completes when the handle closes.
	if cerr := dstFile.Close(); cerr != nil {
		return fmt.Errorf("close %s: %w", dst.Path, cerr)
	}
	closed = true

	if err := ReplaceFile(w, partPath, dst.Path); err != nil {
		return fmt.Errorf("finalise %s: %w", dst.Path, err)
	}
	completed = true
	applyMode(w, dst, info.Mode())

	p.DoneFiles++
	if progressFn != nil {
		progressFn(*p)
	}

	return nil
}

// concurrentWriter is implemented by *sftp.File. Concurrency below one means
// the client's maximum.
type concurrentWriter interface {
	ReadFromWithConcurrency(r io.Reader, concurrency int) (int64, error)
}

// readAhead streams an SFTP file through its WriteTo, which keeps many read
// requests in flight instead of waiting for each batch. stop ends the stream
// and must run before the file is closed.
func readAhead(src io.WriterTo) (r io.Reader, stop func()) {
	pr, pw := io.Pipe()
	done := make(chan struct{})
	go func() {
		defer close(done)
		_, err := src.WriteTo(pw)
		_ = pw.CloseWithError(err)
	}()
	return pr, func() {
		_ = pr.Close()
		<-done
	}
}

// writerOnly hides ReadFrom so io.CopyBuffer uses our chunk size.
type writerOnly struct{ io.Writer }

// progressReader reports bytes read, stops on cancel, and remembers read
// errors so they can be told apart from write errors.
type progressReader struct {
	ctx    context.Context
	r      io.Reader
	onRead func(n int)
	err    error
}

func (pr *progressReader) Read(b []byte) (int, error) {
	if err := pr.ctx.Err(); err != nil {
		return 0, ErrCancelled
	}
	n, err := pr.r.Read(b)
	if n > 0 {
		pr.onRead(n)
	}
	if err != nil && err != io.EOF {
		pr.err = err
	}
	return n, err
}

func copyDir(ctx context.Context, src, dst vfs.FileRef, p *Progress, progressFn func(Progress)) error {
	if err := ctx.Err(); err != nil {
		return ErrCancelled
	}

	srcInfo, err := src.FS.Stat(src.Path)
	if err != nil {
		return err
	}

	w, err := writableAt(dst)
	if err != nil {
		return err
	}
	if err := w.MkdirAll(dst.Path, srcInfo.Mode().Perm()); err != nil {
		return fmt.Errorf("mkdir %s: %w", dst.Path, err)
	}
	applyMode(w, dst, srcInfo.Mode())

	entries, err := src.FS.ReadDir(src.Path)
	if err != nil {
		return fmt.Errorf("readdir %s: %w", src.Path, err)
	}

	for _, entry := range entries {
		srcChild := src.Join(entry.Name())
		dstChild := dst.Join(entry.Name())

		info, err := entry.Info()
		if err != nil {
			return err
		}

		if entry.IsDir() {
			if err := copyDir(ctx, srcChild, dstChild, p, progressFn); err != nil {
				return err
			}
		} else {
			if err := copyFile(ctx, srcChild, dstChild, info, p, progressFn); err != nil {
				return err
			}
		}
	}

	return nil
}

// countFilesAndBytes skips remote sources: a recursive stat over SFTP costs
// seconds before the first byte moves. A zero total makes the dialog show
// files completed instead of a percentage.
func countFilesAndBytes(refs []vfs.FileRef) (int, int64) {
	var files int
	var bytes int64

	for _, ref := range refs {
		if ref.Kind == vfs.KindSSH {
			return 0, 0
		}
	}

	for _, ref := range refs {
		f, b := vfs.CountFilesAndBytes(ref)
		files += f
		bytes += b
	}

	return files, bytes
}
