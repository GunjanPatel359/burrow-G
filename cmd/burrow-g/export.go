package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/GunjanPatel359/burrow-G/internal/agents"
	"github.com/GunjanPatel359/burrow-G/internal/portable"
	"github.com/GunjanPatel359/burrow-G/internal/session"
)

// parseExport reads the arguments after "export": an id and an optional -o
// file. An empty or repeated -o is refused: with "-o $OUT" and OUT unset, the
// session would otherwise go to stdout.
func parseExport(args []string) (id, out string, ok bool) {
	seen := false
	for i := 0; i < len(args); i++ {
		switch {
		case args[i] == "-o" && i+1 < len(args) && !seen && args[i+1] != "":
			i++
			seen, out = true, args[i]
		case id == "" && args[i] != "" && args[i][0] != '-':
			id = args[i]
		default:
			return "", "", false
		}
	}
	if id == "" {
		return "", "", false
	}
	return id, out, true
}

// exportTo writes the portable export of s to w.
func exportTo(w io.Writer, src agents.Source, s session.Session) error {
	pw := portable.NewWriter(w, version)
	if err := src.Export(s, pw); err != nil {
		if errors.Is(err, agents.ErrUnsupported) {
			return fmt.Errorf("%s can't export sessions yet", src.Name())
		}
		return err
	}
	_, err := pw.Close()
	return err
}

// exportToFile writes the export to path (mode 600). It goes through a temp
// file so a failure never leaves half a file or loses an older one.
func exportToFile(path string, src agents.Source, s session.Session) error {
	// The rename would replace whatever path is: write through a symlink to
	// the file it names, and refuse a device or FIFO (as root, -o /dev/null
	// would otherwise replace /dev/null).
	target := path
	if real, err := filepath.EvalSymlinks(path); err == nil {
		target = real
	}
	if info, err := os.Stat(target); err == nil && !info.Mode().IsRegular() {
		return fmt.Errorf("%s is not a regular file", path)
	}
	tmp, err := os.CreateTemp(filepath.Dir(target), "."+filepath.Base(target)+".*") // mode 600
	if err != nil {
		return fmt.Errorf("writing %s: %w", path, err)
	}
	defer os.Remove(tmp.Name()) // a no-op once renamed
	err = exportTo(tmp, src, s)
	if cerr := tmp.Close(); err == nil && cerr != nil {
		err = fmt.Errorf("writing %s: %w", path, cerr)
	}
	if err != nil {
		return err
	}
	if err := os.Rename(tmp.Name(), target); err != nil {
		return fmt.Errorf("writing %s: %w", path, err)
	}
	return nil
}
