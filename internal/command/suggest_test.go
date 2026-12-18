package command

import (
	"strings"
	"testing"
)

func texts(rows []Suggestion) []string {
	out := make([]string, len(rows))
	for i, r := range rows {
		out[i] = r.Text
	}
	return out
}

func TestSuggest(t *testing.T) {
	cases := []struct {
		line string
		want []string
	}{
		{"de", []string{"demo"}},
		{"demo @", []string{"@where:"}},
		{"demo @wh", []string{"@where:"}},
		{"demo @where:", []string{"alpha", "beta"}},
		{"demo @where:al", []string{"alpha"}},
		{`demo @where:"al`, []string{"alpha"}},
		{"demo dr", []string{"dracula"}},
		{"demo ", []string{"dracula", "nord"}},
		{"demo @where:alpha ", []string{"dracula", "nord"}},
		{"nope x", nil},
		{"demo @where:alpha @", nil},
		{"demo @nope:x", nil},
		{"plain-less x", nil},
		{"demo ドラ", nil},
		{"demo dracula ", []string{"dracula"}}, // the value typed so far, not a second one
		{"demo two wo", []string{"two words"}}, // bare words are one value, as Run joins them
	}
	s := testService()
	for _, c := range cases {
		got := texts(s.Suggest(c.line))
		if strings.Join(got, ",") != strings.Join(c.want, ",") {
			t.Errorf("Suggest(%q) = %v, want %v", c.line, got, c.want)
		}
	}
}

func TestSuggest_CommandRowsCarryHelpAndKey(t *testing.T) {
	got := testService().Suggest("")
	if len(got) != 3 || got[0] != (Suggestion{Text: "demo", Hint: "a demo", Key: "d"}) {
		t.Errorf("got %+v", got)
	}
	tags := testService().Suggest("demo @")
	if len(tags) != 1 || tags[0].Hint != "a place" {
		t.Errorf("tags %+v", tags)
	}
}

func TestComplete(t *testing.T) {
	cases := []struct{ line, pick, want string }{
		{"", "demo", "demo "},
		{"de", "demo", "demo "},
		{"demo @wh", "@where:", "demo @where:"},
		{"demo @where:al", "alpha", "demo @where:alpha "},
		{"demo @where:", "a b", `demo @where:"a b" `},
		{`demo @where:"al`, "alpha", `demo @where:"alpha" `},
		{"demo dr", "dracula", "demo dracula "},
		{"demo ", "nord", "demo nord "},
		{"demo @where:alpha dr", "dracula", "demo @where:alpha dracula "},
		{`demo @where:"a b" dr`, "dracula", `demo @where:"a b" dracula `},
		{`demo "dr`, "dracula", `demo "dracula" `},
		{"demo two wo", "two words", `demo "two words" `},
		{"demo dracula ", "nord", "demo nord "},
		{"demo @where:alpha two wo", "two words", `demo @where:alpha "two words" `},
		{"demo ", "@me", `demo "@me" `}, // unquoted it would be a tag
		{"demo ", "todo:", "demo todo: "},
	}
	s := testService()
	for _, c := range cases {
		if got := s.Complete(c.line, Suggestion{Text: c.pick}); got != c.want {
			t.Errorf("Complete(%q, %q) = %q, want %q", c.line, c.pick, got, c.want)
		}
	}
}

// An Arg with NoGuess needs its value typed or picked: enter on nothing must
// not take the first suggestion. The command's name still completes.
func TestGuesses(t *testing.T) {
	careful := Command{Name: "careful", Args: []Arg{{Help: "a name", NoGuess: true}}}
	s := NewService(Env{}, demo, careful)
	for line, want := range map[string]bool{
		"careful":        true, // its name: a command row completes it
		"careful ":       false,
		`careful "" `:    false,
		"careful wo":     true,
		"careful two wo": true,
		"demo ":          true,
		"nope ":          true,
	} {
		if got := s.Guesses(line); got != want {
			t.Errorf("Guesses(%q) = %v, want %v", line, got, want)
		}
	}
}
