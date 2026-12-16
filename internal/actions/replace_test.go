package actions

import (
	"context"
	"errors"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/kooler/MiddayCommander/internal/vfs"
	"github.com/kooler/MiddayCommander/internal/vfs/memfs"
)

// strictFS refuses to rename over an existing file, as plain SFTP servers do,
// and also fails any rename that fail reports true for.
type strictFS struct {
	*memfs.FS
	fail func(oldname, newname string) bool
}

func (f strictFS) Rename(oldname, newname string) error {
	if _, err := f.Stat(newname); err == nil {
		return fs.ErrExist
	}
	if f.fail != nil && f.fail(oldname, newname) {
		return errors.New("rename failed")
	}
	return f.FS.Rename(oldname, newname)
}

func TestCopyOverExistingFile(t *testing.T) {
	isPart := func(name string) bool { return strings.HasSuffix(name, PartSuffix) }
	isBackup := func(name string) bool { return strings.HasSuffix(name, BackupSuffix) }

	for name, tc := range map[string]struct {
		fail    func(oldname, newname string) bool
		wantErr bool
		want    map[string]string
	}{
		"replaced": {
			want: map[string]string{"/dst/f.txt": "new"},
		},
		"nothing can be renamed": {
			fail:    func(_, _ string) bool { return true },
			wantErr: true,
			want:    map[string]string{"/dst/f.txt": "old"},
		},
		"old file put back": {
			fail:    func(o, _ string) bool { return isPart(o) },
			wantErr: true,
			want:    map[string]string{"/dst/f.txt": "old"},
		},
		"old file cannot be put back": {
			fail:    func(o, _ string) bool { return isPart(o) || isBackup(o) },
			wantErr: true,
			want:    map[string]string{"/dst/f.txt" + BackupSuffix: "old"},
		},
	} {
		t.Run(name, func(t *testing.T) {
			mem := memfs.New()
			seedMem(t, mem, map[string]string{"dst/f.txt": "old"})
			src := t.TempDir()
			tree(t, src, map[string]string{"f.txt": "new"})

			dst := vfs.FileRef{FS: &strictFS{FS: mem, fail: tc.fail}, Path: "/dst", Kind: vfs.KindSSH}
			err := Copy(context.Background(), refs(filepath.Join(src, "f.txt")), dst, nil)
			if (err != nil) != tc.wantErr {
				t.Errorf("want error %v, got %v", tc.wantErr, err)
			}
			if got := memTree(t, mem, "/dst"); !maps.Equal(got, tc.want) {
				t.Errorf("want %v, got %v", tc.want, got)
			}
		})
	}
}

func TestCopyFileOverDirectoryKeepsIt(t *testing.T) {
	mem := memfs.New()
	seedMem(t, mem, map[string]string{"dst/f.txt/keep": "k"})
	src := t.TempDir()
	tree(t, src, map[string]string{"f.txt": "new"})

	dst := vfs.FileRef{FS: &strictFS{FS: mem}, Path: "/dst", Kind: vfs.KindSSH}
	if err := Copy(context.Background(), refs(filepath.Join(src, "f.txt")), dst, nil); err == nil {
		t.Error("want an error when a directory is in the way")
	}
	if got := readMem(t, mem, "dst/f.txt/keep"); got != "k" {
		t.Errorf("want the directory untouched, got %q", got)
	}
}

func TestDirIntoItselfIsRefused(t *testing.T) {
	layout := map[string]string{
		"a/":         "",
		"a/b/":       "",
		"a/file.txt": "x",
	}
	ops := map[string]func(src, dst vfs.FileRef) error{
		"copy": func(src, dst vfs.FileRef) error {
			return Copy(context.Background(), []vfs.FileRef{src}, dst, nil)
		},
		"move": func(src, dst vfs.FileRef) error {
			return Move(context.Background(), []vfs.FileRef{src}, dst, nil)
		},
		"copy under a new name": func(src, dst vfs.FileRef) error {
			return CopyAs(context.Background(), src, dst.Join("new").Join("deeper"), nil)
		},
	}

	for name, op := range ops {
		for _, dst := range []string{"a", "a/b", "link"} {
			t.Run(name+" to "+dst, func(t *testing.T) {
				root := t.TempDir()
				tree(t, root, layout)
				links := t.TempDir()
				target := filepath.Join(root, dst)
				if dst == "link" {
					target = filepath.Join(links, "link")
					if err := os.Symlink(filepath.Join(root, "a", "b"), target); err != nil {
						t.Skipf("symlinks unavailable: %v", err)
					}
				}

				if err := op(ref(filepath.Join(root, "a")), ref(target)); err == nil {
					t.Error("want the operation refused")
				}
				wantTree(t, root, layout)
			})
		}
	}
}

func TestCopyDirBesideItself(t *testing.T) {
	root := t.TempDir()
	tree(t, root, map[string]string{"a/file.txt": "x"})

	// "ab" starts with "a" but is not inside it.
	err := CopyAs(context.Background(), ref(filepath.Join(root, "a")), ref(filepath.Join(root, "ab")), nil)
	if err != nil {
		t.Fatalf("copy: %v", err)
	}
	wantTree(t, root, map[string]string{
		"a/": "", "a/file.txt": "x",
		"ab/": "", "ab/file.txt": "x",
	})
}
