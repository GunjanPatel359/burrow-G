package command

import "strings"

// Suggest lists what the last word of line can become.
func (s *Service) Suggest(line string) []Suggestion {
	ws, open := split(line)
	if !open && (line == "" || strings.HasSuffix(line, " ")) {
		ws = append(ws, word{})
	}

	// still typing the command name
	if len(ws) <= 1 {
		typed := ""
		if len(ws) == 1 {
			typed = ws[0].text
		}
		rows := make([]Suggestion, 0, len(s.commands))
		for _, c := range s.commands {
			rows = append(rows, Suggestion{Text: c.Name, Hint: c.Help, Key: c.Key})
		}
		return Match(rows, typed)
	}

	c, ok := s.find(ws[0].text)
	if !ok {
		return nil
	}
	last := ws[len(ws)-1]

	if !last.isTag() {
		_, typed := bareValue(ws)
		return suggest(c.arg(""), s.env, typed)
	}

	// a tag's value: "@name:typed"
	name, typed, ok := strings.Cut(last.text[1:], ":")
	if ok {
		if name == "" {
			return nil
		}
		return suggest(c.arg(name), s.env, typed)
	}

	// a tag's name: "@na" → the tags not used yet
	used := map[string]bool{}
	for _, w := range ws[1 : len(ws)-1] {
		if w.isTag() {
			n, _, _ := strings.Cut(w.text[1:], ":")
			used[n] = true
		}
	}
	var rows []Suggestion
	for _, a := range c.Args {
		if a.Name != "" && !used[a.Name] {
			rows = append(rows, Suggestion{Text: a.Name, Hint: a.Help})
		}
	}
	rows = Match(rows, name)
	for i := range rows {
		rows[i].Text = "@" + rows[i].Text + ":"
	}
	return rows
}

func suggest(a *Arg, env Env, typed string) []Suggestion {
	if a == nil || a.Suggest == nil {
		return nil
	}
	return a.Suggest(env, typed)
}

// bareValue is the bare value at the end of ws and the index of its first
// word. Bare words are one value, because Run joins them with spaces.
func bareValue(ws []word) (first int, text string) {
	first = len(ws) - 1
	for first > 1 && !ws[first-1].isTag() {
		first--
	}
	texts := make([]string, 0, len(ws)-first)
	for _, w := range ws[first:] {
		texts = append(texts, w.text)
	}
	return first, strings.TrimSpace(strings.Join(texts, " "))
}

// Guesses is false when line ends at an empty value whose Arg has NoGuess: the
// bar must not take a suggestion the user never chose there.
func (s *Service) Guesses(line string) bool {
	ws, open := split(line)
	if !open && strings.HasSuffix(line, " ") {
		ws = append(ws, word{})
	}
	if len(ws) < 2 {
		return true // the command's name, still being typed
	}
	c, ok := s.find(ws[0].text)
	if !ok {
		return true
	}
	a := c.arg("")
	if a == nil || !a.NoGuess {
		return true
	}
	_, text := bareValue(ws)
	return text != ""
}

// Complete puts v in place of the last word of line, or of the whole bare value.
func (s *Service) Complete(line string, v Suggestion) string {
	ws, open := split(line)
	if line == "" || (!open && strings.HasSuffix(line, " ")) {
		ws = append(ws, word{start: len(line)})
	}
	last := ws[len(ws)-1]
	text := v.Text
	head := ""
	tagName := last.isTag()
	if tagName {
		if name, _, ok := strings.Cut(last.text[1:], ":"); ok {
			head = "@" + name + ":"
			last.quoted = strings.HasPrefix(line[last.start+len(head):], `"`)
			tagName = false
		}
	} else if len(ws) > 1 {
		first, _ := bareValue(ws)
		last = ws[first]
	}
	if tagName {
		return line[:last.start] + text // its value comes next
	}
	if last.quoted || strings.Contains(text, " ") || strings.HasPrefix(text, "@") {
		text = `"` + text + `"`
	}
	return line[:last.start] + head + text + " "
}
