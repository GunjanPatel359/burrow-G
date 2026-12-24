package main

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"

	"github.com/GunjanPatel359/burrow-G/internal/agents"
	"github.com/GunjanPatel359/burrow-G/internal/handoff"
	"github.com/GunjanPatel359/burrow-G/internal/portable"
	"github.com/GunjanPatel359/burrow-G/internal/session"
	"github.com/GunjanPatel359/burrow-G/internal/tui/components/agentlist"
)

// parseExport reads the arguments after "export": an id, an optional -o file
// and an optional --markdown (or --format md|jsonl). An empty or repeated -o
// is refused: with "-o $OUT" and OUT unset, the session would otherwise go to
// stdout.
func parseExport(args []string) (id, out string, md, ok bool) {
	seen, fmtSeen := false, false
	for i := 0; i < len(args); i++ {
		switch {
		case args[i] == "-o" && i+1 < len(args) && !seen && args[i+1] != "":
			i++
			seen, out = true, args[i]
		case args[i] == "--markdown" && !fmtSeen:
			fmtSeen, md = true, true
		case args[i] == "--format" && i+1 < len(args) && !fmtSeen && (args[i+1] == "md" || args[i+1] == "jsonl"):
			i++
			fmtSeen, md = true, args[i] == "md"
		case id == "" && args[i] != "" && args[i][0] != '-':
			id = args[i]
		default:
			return "", "", false, false
		}
	}
	if id == "" {
		return "", "", false, false
	}
	return id, out, md, true
}

// exportTo writes the portable export of s to w, or with md a Markdown
// transcript of it.
func exportTo(w io.Writer, src agents.Source, s session.Session, md bool) error {
	if md {
		var buf bytes.Buffer
		if err := exportTo(&buf, src, s, false); err != nil {
			return err
		}
		r, err := portable.NewReader(&buf)
		if err != nil {
			return err
		}
		// No cut: a transcript is meant to be read whole.
		return handoff.Render(r, handoff.Options{Agent: agentlist.DisplayName(s.Agent), Budget: math.MaxInt / 2}, w)
	}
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
func exportToFile(path string, src agents.Source, s session.Session, md bool) error {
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
	err = exportTo(tmp, src, s, md)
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
