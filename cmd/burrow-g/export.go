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

// parseExport reads the arguments after "export": an id and an optional -o file.
func parseExport(args []string) (id, out string, ok bool) {
	for i := 0; i < len(args); i++ {
		switch {
		case args[i] == "-o" && i+1 < len(args) && out == "":
			i++
			out = args[i]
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
	tmp, err := os.CreateTemp(filepath.Dir(path), "."+filepath.Base(path)+".*") // mode 600
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name()) // a no-op once renamed
	err = exportTo(tmp, src, s)
	if cerr := tmp.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}
