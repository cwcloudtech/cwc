package tui

import (
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"
)

// panel is what is asked, under the table. It gets all the keys until it closes.
type panel interface {
	key(*model, string)
	lines(*model, int) []line
}

// input is a text being typed.
type input struct {
	text []rune
	at   int
}

func newInput(s string) input { r := []rune(s); return input{r, len(r)} }

func (i *input) String() string { return string(i.text) }

// key tells if the text changed.
func (i *input) key(k string) bool {
	switch k {
	case "left":
		i.at = max(0, i.at-1)
	case "right":
		i.at = min(len(i.text), i.at+1)
	case "home", "ctrl+a":
		i.at = 0
	case "end", "ctrl+e":
		i.at = len(i.text)
	case "backspace":
		if i.at > 0 {
			i.text = slices.Delete(i.text, i.at-1, i.at)
			i.at--
			return true
		}
	case "delete":
		if i.at < len(i.text) {
			i.text = slices.Delete(i.text, i.at, i.at+1)
			return true
		}
	case "ctrl+u":
		i.text, i.at = nil, 0
		return true
	default:
		if utf8.RuneCountInString(k) == 1 {
			r, _ := utf8.DecodeRuneInString(k)
			i.text = slices.Insert(i.text, i.at, r)
			i.at++
			return true
		}
	}
	return false
}

// spans is the text with its cursor, in n cells.
func (i *input) spans(n int, hidden bool) line {
	n = max(n, 2)
	text := slices.Clone(i.text)
	if hidden {
		for j := range text {
			text[j] = '•'
		}
	}
	text = append(text, ' ')
	from := max(0, i.at-n+2)
	end := min(len(text), from+n)
	return line{{string(text[from:i.at]), plain}, {string(text[i.at]), plain.Reverse()}, {string(text[i.at+1 : max(end, i.at+1)]), plain}}
}

// finder is the filter of a table.
type finder struct{ before string }

func (f *finder) key(m *model, k string) {
	s := m.top()
	in := newInput(s.filter)
	switch k {
	case "esc":
		s.filter = f.before
		m.panel = nil
	case "enter":
		m.panel = nil
		if s.view.Search && s.filter != "" { // not only in the rows which are already here
			s.search, s.filter, s.cursor, s.id = s.filter, "", 0, ""
			m.load(s, 1)
			return
		}
	case "up", "down":
		s.move(m, map[string]int{"up": -1, "down": 1}[k])
		return
	default:
		if in.key(k) {
			s.filter, s.cursor = in.String(), 0
		}
	}
	s.move(m, 0)
}

func (f *finder) lines(m *model, width int) []line {
	s := m.top()
	in := newInput(s.filter)
	hint := "  Enter keeps it, Esc cancels"
	if s.view.Search {
		hint = "  Enter searches on the server, Esc cancels"
	}
	return []line{append(append(line{{"/", accent}}, in.spans(max(10, width-len(hint)-1), false)...), span{hint, faint})}
}

// choice is a line of the prompt or of the menu.
type choice struct {
	name, short string
	score       int
	run         func(*model)
}

// prompt opens a view or a command by its name.
type prompt struct {
	in     input
	all    []choice
	list   []choice
	cursor int
}

func newPrompt(m *model) *prompt {
	p := &prompt{}
	for i := range m.cfg.Views {
		v := &m.cfg.Views[i]
		p.all = append(p.all, choice{name: v.Name, short: v.Short, score: 50, run: func(m *model) { m.open(v.Name, m.top().scope, false) }})
	}
	for _, c := range m.cfg.Commands {
		p.all = append(p.all, choice{name: c.Name(), short: c.Short, run: func(m *model) { m.command(c) }})
	}
	p.find(m)
	return p
}

func (p *prompt) find(m *model) {
	p.list, p.cursor = nil, 0
	typed := strings.TrimSpace(p.in.String())
	for _, c := range p.all {
		score := fuzzy(typed, c.name)
		if v := m.cfg.view(typed); v != nil && v.Name == c.name {
			score = 2000
		}
		if score > 0 {
			c.score += score
			p.list = append(p.list, c)
		}
	}
	slices.SortStableFunc(p.list, func(a, b choice) int { return b.score - a.score })
}

func (p *prompt) key(m *model, k string) {
	switch k {
	case "esc":
		m.panel = nil
	case "up":
		p.cursor = max(0, p.cursor-1)
	case "down":
		p.cursor = max(0, min(p.cursor+1, len(p.list)-1))
	case "tab":
		if len(p.list) > 0 {
			p.in = newInput(p.list[p.cursor].name)
			p.find(m)
		}
	case "enter":
		m.panel = nil
		typed := strings.Fields(p.in.String())
		switch {
		case len(typed) == 1 && (typed[0] == "q" || typed[0] == "quit"):
			m.quit = true
		case len(p.list) > 0:
			p.list[p.cursor].run(m)
		case len(typed) == 2 && m.cfg.view(typed[0]) != nil && m.cfg.view(typed[0]).Spaced: // projects my-group
			m.enterSpace(typed[1])
			if v := m.cfg.view(typed[0]); m.top().view != v {
				m.open(v.Name, m.top().scope, true)
			}
		case len(typed) > 0:
			m.fail(fmt.Errorf("there's no view nor command %q", strings.Join(typed, " ")))
		}
	default:
		if p.in.key(k) {
			p.find(m)
		}
	}
}

func (p *prompt) lines(_ *model, width int) []line {
	out := []line{append(line{{":", accent}}, p.in.spans(width-2, false)...)}
	return append(out, choices(p.list, p.cursor, width, 8)...)
}

func choices(list []choice, cursor, width, height int) []line {
	var out []line
	from := max(0, cursor-height+1)
	wide := 12
	for _, c := range list[from:min(len(list), from+height)] {
		wide = max(wide, len(c.name)+2)
	}
	for i := from; i < min(len(list), from+height); i++ {
		style, more := plain, faint
		if i == cursor {
			style, more = selected, selected
		}
		out = append(out, line{{cut(" "+clean(list[i].name), min(wide, width/2)), style}, {cut(clean(strings.ReplaceAll(list[i].short, "\n", " ")), width-min(wide, width/2)), more}})
	}
	return out
}

// menu is the actions of a view.
type menu struct {
	list   []choice
	cursor int
}

func newMenu(s *screen) panel {
	if s.view == nil || len(s.view.Actions) == 0 {
		return nil
	}
	n := &menu{}
	for _, a := range s.view.Actions {
		n.list = append(n.list, choice{name: a.Key, short: a.Label, run: func(m *model) { m.start(a) }})
	}
	return n
}

func (n *menu) key(m *model, k string) {
	switch k {
	case "esc", "f2", "q":
		m.panel = nil
	case "up":
		n.cursor = max(0, n.cursor-1)
	case "down":
		n.cursor = min(n.cursor+1, len(n.list)-1)
	case "enter":
		m.panel = nil
		n.list[n.cursor].run(m)
	default:
		if i := slices.IndexFunc(n.list, func(c choice) bool { return c.name == k }); i >= 0 {
			m.panel = nil
			n.list[i].run(m)
		}
	}
}

func (n *menu) lines(m *model, width int) []line {
	return choices(n.list, n.cursor, width, max(4, m.height/3))
}

// question asks before something which can't be undone.
type question struct {
	text  string
	word  string // to type, y without one
	typed input
	yes   func()
	no    func()
}

func (q *question) key(m *model, k string) {
	accepted := q.word == "" && (k == "y" || k == "Y") || q.word != "" && k == "enter" && q.typed.String() == q.word
	switch {
	case accepted:
		m.panel = nil
		q.yes()
	case k == "esc" || q.word == "":
		m.panel = nil
		m.say("Nothing was done")
		if q.no != nil {
			q.no()
		}
	default:
		q.typed.key(k)
	}
}

func (q *question) lines(_ *model, width int) []line {
	out := []line{{{cut(q.text, width), warning}}}
	if q.word == "" {
		return append(out, line{{"y accepts, any other key cancels", faint}})
	}
	return append(out, append(line{{cut("Type "+clean(q.word)+" to accept: ", min(width/2, len(q.word)+17)), faint}}, q.typed.spans(width/2-2, false)...))
}

// form asks the fields of an action or of a command.
type form struct {
	title  string
	fields []Field
	cursor int
	in     *input // of the field under the cursor
	done   func([]Field)
	cancel func(*model)
}

func (f *form) focus(to int) {
	f.cursor = (to + len(f.fields)) % len(f.fields)
	in := newInput(f.fields[f.cursor].Value)
	f.in = &in
}

func (f *form) key(m *model, k string) {
	if len(f.fields) == 0 && k == "enter" {
		m.panel = nil
		f.done(nil)
		return
	}
	if k == "esc" {
		m.panel = nil
		m.say("Nothing was done")
		if f.cancel != nil {
			f.cancel(m)
		}
		return
	}
	if len(f.fields) == 0 {
		return
	}
	if f.in == nil {
		f.focus(f.cursor)
	}
	field := &f.fields[f.cursor]
	switch k {
	case "up", "shift+tab":
		f.focus(f.cursor - 1)
		return
	case "down", "tab":
		f.focus(f.cursor + 1)
		return
	case "enter":
		if i := slices.IndexFunc(f.fields, func(x Field) bool { return x.Required && strings.TrimSpace(x.Value) == "" }); i >= 0 {
			m.fail(fmt.Errorf("%s is required", f.fields[i].Name))
			f.focus(i)
			return
		}
		m.panel, m.message = nil, ""
		f.done(f.fields)
		return
	}
	switch {
	case field.Bool:
		if k == " " || k == "left" || k == "right" {
			field.Value = map[bool]string{true: "false", false: "true"}[field.Value == "true"]
		}
	case len(field.Choices) > 0:
		by := map[string]int{" ": 1, "right": 1, "left": -1}[k]
		n := len(field.Choices)
		if by != 0 {
			field.Value = field.Choices[(slices.Index(field.Choices, field.Value)+by+n)%n]
		}
	default:
		f.in.key(k)
		field.Value = f.in.String()
	}
}

func (f *form) lines(m *model, width int) []line {
	if f.in == nil && len(f.fields) > 0 {
		f.focus(f.cursor)
	}
	out := []line{{{cut(clean(f.title), width), accent}}}
	height := max(3, m.height/2-4)
	from := max(0, min(f.cursor-height/2, len(f.fields)-height))
	wide := 0
	for _, x := range f.fields {
		wide = max(wide, len(x.Name)+3)
	}
	wide = min(wide, width/3)
	for i := from; i < min(len(f.fields), from+height); i++ {
		x := f.fields[i]
		name := clean(x.Name)
		if x.Required {
			name += "*"
		}
		style := faint
		if i == f.cursor {
			style = accent
		}
		l := line{{cut(name, wide), style}}
		room := width - wide
		switch {
		case x.Bool:
			l = append(l, span{map[bool]string{true: "[x] ", false: "[ ] "}[x.Value == "true"], style}, span{cut(clean(x.Help), room-4), faint})
		case len(x.Choices) > 0:
			l = append(l, span{"‹ " + x.Value + " ›  ", style}, span{cut(clean(x.Help), room-len(x.Value)-6), faint})
		case i == f.cursor:
			l = append(l, f.in.spans(room-2, x.Secret)...)
		case x.Value != "":
			shown := x.Value
			if x.Secret {
				shown = strings.Repeat("•", utf8.RuneCountInString(shown))
			}
			l = append(l, span{cut(clean(shown), room), plain})
		default:
			help := x.Help
			if x.Default != "" {
				help += " [" + x.Default + "]"
			}
			l = append(l, span{cut(clean(help), room), faint})
		}
		out = append(out, l)
	}
	hint := "Enter sends, Tab goes to the next field, Esc cancels"
	if len(f.fields) > 0 {
		if x := f.fields[f.cursor]; x.Help != "" && !x.Bool && len(x.Choices) == 0 {
			hint = x.Help + " - " + hint
		} else if x.Bool || len(x.Choices) > 0 {
			hint = "Space changes it, " + hint
		}
	}
	return append(out, line{{cut(clean(hint), width), faint}})
}
