package tui

import (
	"fmt"
	"strconv"
	"strings"

	gotui "github.com/grindlemire/go-tui"
)

type span = struct {
	text  string
	style gotui.Style
}

type line = []span

// The colours are the sixteen of the terminal: they follow its theme, light or dark.
var (
	plain    = gotui.NewStyle()
	faint    = plain.Dim()
	accent   = plain.Foreground(gotui.Cyan).Bold()
	good     = plain.Foreground(gotui.Green)
	bad      = plain.Foreground(gotui.Red)
	warning  = plain.Foreground(gotui.Yellow)
	info     = plain.Foreground(gotui.Blue)
	selected = plain.Foreground(gotui.Black).Background(gotui.Cyan)
)

var functions = []string{"Help", "Menu", "View", "Edit", "Refresh", "Filter", "New", "Delete", "Command", "Quit"}

const (
	tall     = 6  // the header
	isSmall  = 22 // under this height, the header is one line
	keysWide = 26
)

func (m *model) headerHeight() int {
	if m.height < isSmall {
		return 1
	}
	return tall
}

// bodyHeight is the lines inside the border.
func (m *model) bodyHeight() int {
	h := m.height - m.headerHeight() - 4 // the border, the message and the function keys
	if m.panel != nil {
		h -= len(m.panel.lines(m, m.width))
	}
	return max(1, h)
}

func statusStyle(value string) gotui.Style {
	switch strings.ToLower(value) {
	case "success", "active", "opened", "online", "up", "ok", "running", "poweron", "started", "true":
		return good
	case "failed", "error", "down", "blocked", "offline", "ko", "failure":
		return bad
	case "pending", "created", "starting", "waiting_for_resource", "preparing", "rebooting", "manual", "scheduled":
		return warning
	case "merged":
		return info
	case "canceled", "skipped", "closed", "poweroff", "stopped", "deleted", "inactive", "false":
		return faint
	}
	return plain
}

// place is where a screen is. A list which doesn't depend on the scope is the same everywhere.
func (m *model) place(s *screen) string {
	if s.view != nil && !s.view.Spaced && len(s.view.Needs) == 0 {
		return "all"
	}
	var parts []string
	if v := s.scope[m.cfg.Space]; v != "" && s.scope["project"] == "" {
		parts = append(parts, v)
	}
	for _, k := range []string{"project", "ref", "path"} {
		if v := s.scope[k]; v != "" {
			parts = append(parts, v)
		}
	}
	if len(parts) == 0 {
		return "all"
	}
	return strings.Join(parts, " ")
}

func (m *model) header() []line {
	s := m.top()
	role := ""
	if m.cfg.Admin {
		role = " (admin)"
	}
	if m.headerHeight() == 1 {
		return []line{{{cut(clean(fmt.Sprintf(" %s  %s%s  %s", m.cfg.Name, m.cfg.User, role, m.place(s))), m.width), accent}}}
	}
	out := make([]line, tall)
	left := min(46, m.width/2)
	for i, kv := range [][2]string{{"Server", m.cfg.Server}, {"User", m.cfg.User + role}, {"Where", m.place(s)}, {"Version", m.cfg.Name + " " + m.cfg.Version}} {
		out[i] = line{{cut(" "+kv[0], 10), faint}, {cut(clean(kv[1]), left-11) + " ", accent}}
	}
	for i := range out {
		if out[i] == nil {
			out[i] = line{{strings.Repeat(" ", left), plain}}
		}
	}
	room := m.width - left
	column := func(list [][2]string) {
		for from := 0; from < len(list) && room >= keysWide; from += tall {
			for i := range tall {
				if from+i < len(list) {
					kv := list[from+i]
					key := "<" + kv[0] + "> "
					out[i] = append(out[i], span{key, info}, span{cut(clean(kv[1]), keysWide-len(key)-1) + " ", plain})
				} else {
					out[i] = append(out[i], span{strings.Repeat(" ", keysWide), plain})
				}
			}
			room -= keysWide
		}
	}
	if m.cfg.Space != "" && s.view != nil {
		spaces := [][2]string{{"0", "all"}}
		for i, name := range m.spaces {
			if m.cfg.SpaceOf != nil {
				name = m.cfg.SpaceOf(name)
			}
			spaces = append(spaces, [2]string{strconv.Itoa(i + 1), name})
		}
		column(spaces)
	}
	var keys [][2]string
	if s.view != nil {
		for _, a := range s.view.Actions {
			keys = append(keys, [2]string{a.Key, a.Label})
		}
	}
	column(keys)
	return out
}

func (m *model) title(s *screen) string {
	if s.text != nil {
		t := " " + clean(s.text.Title) + " "
		if s.secrets() {
			t += map[bool]string{true: "(x hides the secrets) ", false: "(x shows the secrets) "}[s.bare]
		}
		return t
	}
	n := strconv.Itoa(len(s.shown()))
	if s.more {
		n += "+"
	}
	t := fmt.Sprintf(" %s(%s)[%s] ", s.view.Name, clean(m.place(s)), n)
	for _, f := range []string{s.search, s.filter} {
		if f != "" {
			t += "</" + clean(f) + "> "
		}
	}
	return t
}

func (m *model) body(width int) []line {
	s := m.top()
	height := m.bodyHeight()
	var out []line
	if s.err != nil {
		for _, l := range split(s.err.Error()) {
			out = append(out, line{{cut(l, width), bad}})
		}
		if len(s.lines) == 0 && len(s.rows) == 0 {
			return out
		}
	}
	if s.text != nil {
		if s.loading && s.loaded.IsZero() {
			return []line{{{"Loading…", faint}}}
		}
		top := max(0, min(s.top, len(s.lines)))
		for _, l := range s.lines[top:min(len(s.lines), top+height-len(out))] {
			out = append(out, line{{cut(skip(l, s.left), width), textStyle(l)}})
		}
		return out
	}
	rows := s.shown()
	if len(rows) == 0 {
		if s.loading {
			return []line{{{"Loading…", faint}}}
		}
		if s.err == nil {
			return []line{{{"Nothing found", faint}}}
		}
		return out
	}
	top := max(0, min(s.top, len(rows)-1))
	seen := rows[top:min(len(rows), max(top, top+height-1-len(out)))]
	w := widths(s.view.Columns, seen, width)
	titles := make([]string, len(w))
	for i, c := range s.view.Columns {
		titles[i] = cut(strings.ToUpper(c), w[i])
	}
	out = append(out, line{{cut(strings.Join(titles, "  "), width), faint.Bold()}})
	for i, r := range seen {
		var l line
		for j := range w {
			value := ""
			if j < len(r.Cells) {
				value = r.Cells[j]
			}
			style := plain
			if c := s.view.Columns[j]; c == "Status" || c == "State" {
				style = statusStyle(value)
			}
			text := cut(value, w[j])
			if j < len(w)-1 {
				text += "  "
			}
			l = append(l, span{text, style})
		}
		if top+i == s.cursor {
			whole := ""
			for _, x := range l {
				whole += x.text
			}
			l = line{{cut(whole, width), selected}}
		}
		out = append(out, l)
	}
	return out
}

// textStyle colours the lines of a diff.
func textStyle(l string) gotui.Style {
	switch {
	case strings.HasPrefix(l, "+++ "), strings.HasPrefix(l, "--- "):
		return plain.Bold()
	case strings.HasPrefix(l, "@@ "):
		return info
	case strings.HasPrefix(l, "+"):
		return good
	case strings.HasPrefix(l, "-") && !strings.HasPrefix(l, "- "):
		return bad
	}
	return plain
}

func (m *model) status() line {
	if m.message != "" {
		if m.failed {
			return line{{cut(" "+m.message, m.width), bad}}
		}
		return line{{cut(" "+m.message, m.width), good}}
	}
	var names []string
	for _, s := range m.pile {
		if s.view != nil {
			names = append(names, s.view.Name)
		} else {
			names = append(names, s.text.Title)
		}
	}
	text := " " + clean(strings.Join(names, " › "))
	if m.busy > 0 || m.top().loading {
		text += "  …"
	}
	return line{{cut(text, m.width), faint}}
}

// functionBar is the last line, as in Midnight Commander.
func (m *model) functionBar() line {
	var out line
	wide := max(5, m.width/len(functions))
	for i, name := range functions {
		n := strconv.Itoa(i + 1)
		out = append(out, span{n, plain.Bold()}, span{cut(name, wide-len(n)), selected})
	}
	return out
}

func functionAt(x, width int) int {
	if n := x/max(5, width/len(functions)) + 1; n <= len(functions) {
		return n
	}
	return 0
}

func (m *model) help(s *screen) string {
	var b strings.Builder
	section := func(title string, list [][2]string) {
		if len(list) == 0 {
			return
		}
		fmt.Fprintf(&b, "%s\n", title)
		for _, kv := range list {
			fmt.Fprintf(&b, "  %-18s %s\n", kv[0], kv[1])
		}
		b.WriteString("\n")
	}
	var keys, views [][2]string
	if s.view != nil {
		for _, a := range s.view.Actions {
			k := a.Key
			if a.F > 0 {
				k += ", F" + strconv.Itoa(a.F)
			}
			keys = append(keys, [2]string{k, a.Label})
		}
		section("KEYS OF "+strings.ToUpper(s.view.Name), keys)
	}
	section("EVERYWHERE", [][2]string{
		{"Enter", "Open the line"}, {"Esc, q", "Go back (q leaves on the first screen)"}, {"d, F3", "Show the details"},
		{"/, F6", "Filter the lines"}, {":, F9", "Open a view, or run any command of the CLI"}, {"F2", "The menu of the actions"},
		{"0 to 9", "Go in all of them, or in one of those of the header"}, {"F5, Ctrl+R", "Load again"},
		{"arrows, j, k", "Move"}, {"PgUp, PgDn, g, G", "Move by pages, to the start, to the end"}, {"left, right", "Move in the long lines of a page"},
		{"x", "Show or hide the secrets that a command printed"},
		{"F10, Ctrl+C", "Leave"},
	})
	for _, v := range m.cfg.Views {
		views = append(views, [2]string{":" + strings.Join(append([]string{v.Name}, v.Aliases...), ", "), v.Short})
	}
	section("VIEWS", views)
	return b.String()
}

// Render draws the state, with the flexbox of go-tui.
func (m *model) Render(app *gotui.App) *gotui.Element {
	if app != nil {
		m.width, m.height = app.Size()
	}
	m.top().move(m, 0) // the height may have changed
	row := func(l line) *gotui.Element {
		spans := make([]gotui.TextSpan, 0, len(l))
		for _, s := range l {
			if s.text != "" {
				spans = append(spans, gotui.TextSpan{Text: s.text, Style: s.style})
			}
		}
		return gotui.New(gotui.WithHeight(1), gotui.WithFlexShrink(0), gotui.WithWrap(false), gotui.WithRichText(spans...))
	}
	root := gotui.New(gotui.WithDirection(gotui.Column), gotui.WithWidthPercent(100), gotui.WithHeightPercent(100))
	for _, l := range m.header() {
		root.AddChild(row(l))
	}
	border := info
	if m.panel != nil {
		border = faint
	}
	box := gotui.New(gotui.WithDirection(gotui.Column), gotui.WithFlexGrow(1), gotui.WithBorder(gotui.BorderRounded), gotui.WithBorderStyle(border),
		gotui.WithBorderTitle(cut(m.title(m.top()), min(m.width-4, gotui.StringWidth(m.title(m.top()))))), gotui.WithBorderTitleStyle(accent))
	for _, l := range m.body(m.width - 2) {
		box.AddChild(row(l))
	}
	root.AddChild(box)
	if m.panel != nil {
		for _, l := range m.panel.lines(m, m.width) {
			root.AddChild(row(l))
		}
	}
	root.AddChild(row(m.status()), row(m.functionBar()))
	return root
}

// KeyMap gives every key to the model.
func (m *model) KeyMap() gotui.KeyMap {
	return gotui.KeyMap{gotui.OnStop(gotui.AnyKey, func(e gotui.KeyEvent) { m.key(name(e)) })}
}

// HandleMouse gives the clicks and the wheel to the model.
func (m *model) HandleMouse(e gotui.MouseEvent) bool {
	switch {
	case e.Button == gotui.MouseWheelUp:
		m.wheel(-3)
	case e.Button == gotui.MouseWheelDown:
		m.wheel(3)
	case e.Button == gotui.MouseLeft && e.Action == gotui.MousePress:
		m.click(e.X, e.Y)
	default:
		return false
	}
	return true
}

var special = map[gotui.Key]string{
	gotui.KeyEscape: "esc", gotui.KeyEnter: "enter", gotui.KeyTab: "tab", gotui.KeyBackspace: "backspace", gotui.KeyDelete: "delete",
	gotui.KeyUp: "up", gotui.KeyDown: "down", gotui.KeyLeft: "left", gotui.KeyRight: "right", gotui.KeyHome: "home", gotui.KeyEnd: "end",
	gotui.KeyPageUp: "pgup", gotui.KeyPageDown: "pgdown",
}

func name(e gotui.KeyEvent) string {
	if e.Key == gotui.KeyRune {
		if e.Mod&gotui.ModCtrl != 0 {
			return "ctrl+" + strings.ToLower(string(e.Rune))
		}
		if e.Mod&gotui.ModAlt != 0 {
			return "alt+" + string(e.Rune)
		}
		return string(e.Rune)
	}
	if e.Key >= gotui.KeyF1 && e.Key <= gotui.KeyF12 {
		return "f" + strconv.Itoa(int(e.Key-gotui.KeyF1)+1)
	}
	if e.Key == gotui.KeyTab && e.Mod&gotui.ModShift != 0 {
		return "shift+tab"
	}
	return special[e.Key]
}
