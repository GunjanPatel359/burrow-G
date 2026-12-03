package tui

import (
	"encoding/base64"
	"io"
	"regexp"
	"strings"
)

var shellSafe = regexp.MustCompile(`^[A-Za-z0-9_@%+=:,./-]+$`)

// shellQuote leaves plain words alone and single-quotes the rest.
func shellQuote(s string) string {
	if shellSafe.MatchString(s) {
		return s
	}
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

// resumeLine is the line to paste in another terminal.
func resumeLine(dir string, argv []string) string {
	words := make([]string, len(argv))
	for i, a := range argv {
		words[i] = shellQuote(a)
	}
	line := strings.Join(words, " ")
	if dir == "" {
		return line
	}
	return "cd " + shellQuote(dir) + " && " + line
}

// osc52 writes text to the terminal's clipboard; it works over SSH and needs
// no external tool.
func osc52(w io.Writer, text string) {
	io.WriteString(w, "\x1b]52;c;"+base64.StdEncoding.EncodeToString([]byte(text))+"\a")
}
