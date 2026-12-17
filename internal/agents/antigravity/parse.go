package antigravity

import (
	"encoding/json"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/GunjanPatel359/burrow-G/internal/helpers"
)

// folder is the first local folder in workspace_uris, a JSON list of file:// URIs.
func folder(uris string) string {
	var list []string
	if json.Unmarshal([]byte(uris), &list) != nil {
		return ""
	}
	for _, u := range list {
		if p, err := url.Parse(u); err == nil && p.Scheme == "file" && p.Path != "" {
			return p.Path
		}
	}
	return ""
}

// titleOf takes the first title that is set: the user's /rename, agy's own
// title, then its preview (usually a short summary).
func titleOf(titles ...string) string {
	for _, t := range titles {
		if t = helpers.Truncate(t, 60, "…"); t != "" {
			return t
		}
	}
	return "(untitled)"
}

// renamed is the title /rename keeps in annotations/<id>.pbtxt, as
// title:"…" in protobuf text, not in the summaries database.
func (a Source) renamed(id string) string {
	data, err := os.ReadFile(filepath.Join(a.Home, "annotations", id+".pbtxt"))
	if err != nil {
		return ""
	}
	for _, line := range strings.Split(string(data), "\n") {
		value, ok := strings.CutPrefix(strings.TrimSpace(line), "title:")
		if !ok {
			continue
		}
		// Protobuf text escapes like Go: \" and octal UTF-8 bytes.
		if t, err := strconv.Unquote(strings.TrimSpace(value)); err == nil {
			return t
		}
	}
	return ""
}

// parseTime reads agy's times, stored as text like
// "2026-12-16 11:54:41.786483235+00:00".
func parseTime(s string) time.Time {
	for _, layout := range []string{"2006-01-02 15:04:05.999999999-07:00", time.RFC3339Nano} {
		if t, err := time.Parse(layout, strings.TrimSpace(s)); err == nil {
			return t
		}
	}
	return time.Time{}
}
