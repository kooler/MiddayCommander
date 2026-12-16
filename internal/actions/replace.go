package actions

import (
	"errors"
	"fmt"

	"github.com/kooler/MiddayCommander/internal/vfs"
)

// BackupSuffix names the old file while ReplaceFile swaps in a new one.
const BackupSuffix = ".mdc-old"

// ReplaceFile moves newPath over dstPath. If it fails, the file that was at
// dstPath is still there or, when putting it back fails too, kept under the
// backup name given in the error.
func ReplaceFile(w vfs.WritableFS, newPath, dstPath string) error {
	if r, ok := w.(vfs.Replacer); ok {
		err := r.Replace(newPath, dstPath)
		if !errors.Is(err, errors.ErrUnsupported) {
			return err
		}
	}

	// Enough when nothing is in the way, or the server overwrites anyway.
	err := w.Rename(newPath, dstPath)
	if err == nil {
		return nil
	}

	// Only an existing file may be moved aside.
	info, statErr := statRef(vfs.FileRef{FS: w, Path: dstPath})
	if statErr != nil || info.IsDir() {
		return err
	}

	backup := dstPath + BackupSuffix
	if backupErr := w.Rename(dstPath, backup); backupErr != nil {
		return fmt.Errorf("%w (moving the old file to %s: %v)", err, backup, backupErr)
	}
	if err := w.Rename(newPath, dstPath); err != nil {
		if restoreErr := w.Rename(backup, dstPath); restoreErr != nil {
			return fmt.Errorf("%w (the old file is kept at %s)", err, backup)
		}
		return err
	}
	_ = w.Remove(backup)
	return nil
}
