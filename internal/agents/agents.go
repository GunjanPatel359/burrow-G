// Package agents is what every agent reader implements. Each agent lives in
// its own folder (claude/, codex/, …); cmd/burrow-g/main.go lists them.
package agents

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"syscall"

	"github.com/GunjanPatel359/burrow-G/internal/portable"
	"github.com/GunjanPatel359/burrow-G/internal/session"
)

// ErrMissing is returned by List when the agent's files aren't there: it isn't
// installed, or its folder can't be reached right now.
var ErrMissing = errors.New("agent files not found")

// ErrUnsupported means this agent can't do that yet. Callers check it with
// errors.Is and say so, like ErrMissing.
var ErrUnsupported = errors.New("not supported for this agent")

// Source is implemented by each agent reader.
type Source interface {
	Name() string
	List() ([]session.Session, error)
	ResumeCommand(s session.Session) []string
	// StartCommand starts a new session with prompt as its first message.
	StartCommand(prompt string) []string
	// Trash moves s out of the agent into dir, so the agent no longer finds
	// it; Restore puts it back from dir as Trash left it (spec 0006). Both
	// refuse to overwrite. These are the only methods that change an agent's
	// files. ErrUnsupported when the agent can't do it yet.
	Trash(s session.Session, dir string) error
	Restore(s session.Session, dir string) error
	// Export streams s in the portable format, oldest record first. It uses
	// the agent's own export when that gives structured data, else reads
	// the agent's files itself (spec 0003).
	Export(s session.Session, w *portable.Writer) error
}

// Move renames each path under from to the same path under to, making
// parent folders. It overwrites nothing: if a target exists, nothing moves.
// If a rename fails, the paths already moved go back, and any that can't are
// named in the error. Across disks it copies, then removes the source.
func Move(from, to string, paths []string) error {
	for _, p := range paths {
		_, err := os.Lstat(filepath.Join(to, p))
		if err == nil {
			return fmt.Errorf("%s already exists", filepath.Join(to, p))
		}
		if !errors.Is(err, fs.ErrNotExist) {
			return err
		}
	}
	for i, p := range paths {
		if err := rename(filepath.Join(from, p), filepath.Join(to, p)); err != nil {
			for _, q := range slices.Backward(paths[:i]) {
				err = errors.Join(err, move(filepath.Join(to, q), filepath.Join(from, q)))
			}
			return err
		}
	}
	return nil
}

// renameFn is swapped in tests to fake a cross-disk move.
var renameFn = os.Rename

func rename(from, to string) error {
	if err := os.MkdirAll(filepath.Dir(to), 0o700); err != nil {
		return err
	}
	return move(from, to)
}

// move renames, and on a cross-disk error copies then removes the source,
// so the source only goes once the copy is whole.
func move(from, to string) error {
	err := renameFn(from, to)
	if !errors.Is(err, syscall.EXDEV) {
		return err
	}
	if err := copyTree(from, to); err != nil {
		return errors.Join(err, os.RemoveAll(to))
	}
	return os.RemoveAll(from)
}

func copyTree(from, to string) error {
	return filepath.WalkDir(from, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(from, p)
		if err != nil {
			return err
		}
		dst := filepath.Join(to, rel)
		info, err := d.Info()
		if err != nil {
			return err
		}
		switch {
		case d.IsDir():
			return os.MkdirAll(dst, info.Mode().Perm())
		case info.Mode()&fs.ModeSymlink != 0:
			target, err := os.Readlink(p)
			if err != nil {
				return err
			}
			return os.Symlink(target, dst)
		case info.Mode().IsRegular():
			return copyFile(p, dst, info.Mode().Perm())
		}
		return fmt.Errorf("%s: unsupported file type", p)
	})
}

func copyFile(from, to string, mode fs.FileMode) (err error) {
	in, err := os.Open(from)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(to, os.O_WRONLY|os.O_CREATE|os.O_EXCL, mode)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, out.Close()) }()
	_, err = io.Copy(out, in)
	return err
}
