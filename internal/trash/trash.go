// Package trash deletes sessions into burrow-G's trash and brings them back
// (spec 0006). Each agent moves its own files (agents.Source Trash and
// Restore); this package picks the folder, keeps the record, and empties
// items older than Keep.
package trash

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/GunjanPatel359/burrow-G/internal/agents"
	"github.com/GunjanPatel359/burrow-G/internal/db"
	"github.com/GunjanPatel359/burrow-G/internal/session"
)

// Keep is how long a deleted session can be restored.
const Keep = 30 * 24 * time.Hour

// Folder is where s's files go inside dir, burrow-G's trash folder.
func Folder(dir string, s session.Session) (string, error) {
	name := s.Agent + "-" + s.ID
	if s.Agent == "" || s.ID == "" || strings.ContainsAny(name, `/\`) || strings.Contains(name, "..") {
		return "", fmt.Errorf("can't make a trash folder for %q", name)
	}
	return filepath.Join(dir, name), nil
}

// Delete moves s into the trash and records it, at now. If the record
// fails, the files go back.
func Delete(store *db.DB, dir string, src agents.Source, s session.Session, now time.Time) error {
	folder, err := Folder(dir, s)
	if err != nil {
		return err
	}
	if err := src.Trash(s, folder); err != nil {
		return err
	}
	if err := store.Trash(s, now); err != nil {
		return errors.Join(err, src.Restore(s, folder))
	}
	return nil
}

// Restore moves t back into its agent and lists it again. If the record
// fails, the files go back to the trash, so u can be tried again (#77). The
// emptied folder is removed; anything still in it stays, named in the error,
// so a file the agent didn't take back is never lost.
func Restore(store *db.DB, dir string, src agents.Source, t db.Trashed) error {
	folder, err := Folder(dir, t.Session)
	if err != nil {
		return err
	}
	if err := src.Restore(t.Session, folder); err != nil {
		return err
	}
	if err := store.Untrash(t.Session); err != nil {
		return errors.Join(err, src.Trash(t.Session, folder))
	}
	return removeEmpty(folder)
}

// Expire removes items deleted longer than Keep before now: folder first,
// then the record and bookmark. A folder that can't be removed keeps its
// record, to try again next start.
func Expire(store *db.DB, dir string, now time.Time) error {
	return Empty(store, dir, func(t db.Trashed) bool { return now.Sub(t.DeletedAt) >= Keep })
}

// Empty removes the trashed items that which accepts for good (nil: all):
// folder first, then the record and bookmark. A folder that can't be removed
// keeps its record.
func Empty(store *db.DB, dir string, which func(db.Trashed) bool) error {
	list, err := store.Trashed()
	if err != nil {
		return err
	}
	var errs []error
	for _, t := range list {
		if which != nil && !which(t) {
			continue
		}
		folder, err := Folder(dir, t.Session)
		if err == nil {
			err = os.RemoveAll(folder)
		}
		if err == nil {
			err = store.Purge(t.Session)
		}
		errs = append(errs, err)
	}
	return errors.Join(errs...)
}

// removeEmpty removes folder if only empty folders are left in it, and
// otherwise names the first file still there.
func removeEmpty(folder string) error {
	var left string
	err := filepath.WalkDir(folder, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() {
			left = path
			return fs.SkipAll
		}
		return nil
	})
	if err != nil {
		return err
	}
	if left != "" {
		return fmt.Errorf("restored, but %s was left in the trash", left)
	}
	return os.RemoveAll(folder)
}
