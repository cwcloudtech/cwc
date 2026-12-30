package tui

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"
)

// screen is a table or a page, on the pile of those one came through.
type screen struct {
	view   *View
	scope  Scope
	search string // what the server was asked
	filter string // what is hidden here
	rows   []Row
	page   int
	more   bool
	id     string // the row under the cursor, to find it again after a reload

	text  *Text
	lines []string
	left  int
	body  string // as it came, to show the secrets
	bare  bool   // the secrets are shown

	cursor, top int
	loading     bool
	loaded      time.Time
	err         error
	turn        int // the last request: the answers of the others are dropped
	stop        context.CancelFunc
}

// model is the whole state. Everything happens in one goroutine, except what spawn runs.
type model struct {
	cfg    Config
	pile   []*screen
	spaces []string
	panel  panel
	wanted string // the view to open once its scope is known

	message string
	failed  bool
	busy    int

	width, height int
	quit          bool
	outside       func() // what needs the terminal: the loop runs it once the interface is closed

	spawn func(work func() func()) // runs work elsewhere, then what it returns here
	now   func() time.Time
}

func newModel(cfg Config, spawn func(func() func())) *model {
	m := &model{cfg: cfg, spawn: spawn, now: time.Now, width: 80, height: 24}
	if cfg.Spaces != nil {
		spawn(func() func() {
			list, err := cfg.Spaces()
			return func() {
				if err == nil {
					m.spaces = list[:min(len(list), 9)]
				}
			}
		})
	}
	start := cfg.Start
	if start == "" {
		start = cfg.Home
	}
	m.pile = []*screen{{view: cfg.view(cfg.Home), scope: cfg.Scope.With()}}
	if start != cfg.Home {
		m.open(start, cfg.Scope.With(), false)
	} else {
		m.load(m.top(), 1)
	}
	return m
}

func (m *model) top() *screen { return m.pile[len(m.pile)-1] }

func (m *model) say(text string) { m.message, m.failed = clean(text), false }

func (m *model) fail(err error) { m.message, m.failed = clean(err.Error()), true }

// load asks a page of a table, or the text of a page.
func (m *model) load(s *screen, page int) {
	s.turn++
	turn := s.turn
	s.loading = true
	if s.stop != nil {
		s.stop()
		s.stop = nil
	}
	if s.text != nil {
		ctx, stop := context.WithCancel(context.Background())
		s.stop = stop
		text := s.text
		m.spawn(func() func() {
			body, err := text.Load(ctx)
			if err != nil && text.Secrets {
				err = errors.New(hide(err.Error(), text.Values))
			}
			return func() {
				if s.turn != turn {
					return
				}
				atEnd := s.top >= s.last(m)
				first := s.loaded.IsZero()
				s.loading, s.loaded, s.err = false, m.now(), err
				if err == nil || body != "" {
					s.body = body
					s.write()
				}
				if text.End && (first || atEnd) {
					s.top = s.last(m)
				}
				s.top = max(0, min(s.top, s.last(m)))
			}
		})
		return
	}
	q := Query{Scope: s.scope, Search: s.search, Page: page}
	view := s.view
	m.spawn(func() func() {
		p, err := view.Load(q)
		for i := range p.Rows {
			for j, c := range p.Rows[i].Cells {
				p.Rows[i].Cells[j] = clean(c)
			}
		}
		return func() {
			if s.turn != turn {
				return
			}
			s.loading, s.loaded, s.err = false, m.now(), err
			if err != nil {
				return
			}
			if page == 1 {
				s.rows = nil
			}
			s.rows, s.page, s.more = append(s.rows, p.Rows...), page, p.More
			s.find(m)
		}
	})
}

// write makes the lines of a page.
func (s *screen) write() {
	body := s.body
	if s.text.Secrets && !s.bare {
		body = hide(body, s.text.Values)
	}
	s.lines = split(body)
}

// secrets tells if a page has some.
func (s *screen) secrets() bool {
	return s.text != nil && s.text.Secrets && s.err == nil && strings.Count(hide(s.body, s.text.Values), hidden) > strings.Count(s.body, hidden)
}

// find puts the cursor on the row it was on.
func (s *screen) find(m *model) {
	rows := s.shown()
	if s.id != "" {
		if i := slices.IndexFunc(rows, func(r Row) bool { return r.ID == s.id }); i >= 0 {
			s.cursor = i
		}
	}
	s.move(m, 0)
}

// shown is the rows that the filter keeps.
func (s *screen) shown() []Row {
	if s.filter == "" {
		return s.rows
	}
	words := strings.Fields(strings.ToLower(s.filter))
	var out []Row
	for _, r := range s.rows {
		line := strings.ToLower(strings.Join(r.Cells, " "))
		if !slices.ContainsFunc(words, func(w string) bool { return !strings.Contains(line, w) }) {
			out = append(out, r)
		}
	}
	return out
}

func (s *screen) row() (Row, bool) {
	rows := s.shown()
	if s.text != nil || s.cursor >= len(rows) {
		return Row{}, false
	}
	return rows[s.cursor], true
}

// last is the first line of the last page of a text.
func (s *screen) last(m *model) int { return max(0, len(s.lines)-m.bodyHeight()) }

func (s *screen) move(m *model, by int) {
	if s.text != nil {
		s.top = max(0, min(s.top+by, s.last(m)))
		return
	}
	rows := s.shown()
	s.cursor = max(0, min(s.cursor+by, len(rows)-1))
	s.id = ""
	if s.cursor < len(rows) {
		s.id = rows[s.cursor].ID
	}
	height := m.bodyHeight() - 1 // the titles
	if s.cursor < s.top {
		s.top = s.cursor
	}
	if s.cursor >= s.top+height {
		s.top = s.cursor - height + 1
	}
	s.top = max(0, min(s.top, max(0, len(rows)-height)))
	if s.more && !s.loading && s.err == nil && s.cursor >= len(rows)-5 {
		m.load(s, s.page+1)
	}
}

// push opens a screen over the others.
func (m *model) push(s *screen, replace bool) {
	if replace {
		m.drop()
	}
	m.pile = append(m.pile, s)
	m.load(s, 1)
}

// drop takes the last screen off, and stops what it was waiting for.
func (m *model) drop() {
	s := m.top()
	s.turn++
	if s.stop != nil {
		s.stop()
	}
	m.pile = m.pile[:len(m.pile)-1]
}

func (m *model) back() {
	s := m.top()
	switch {
	case s.filter != "":
		s.filter = ""
		s.find(m)
	case s.search != "":
		s.search, s.cursor = "", 0
		m.load(s, 1)
	case len(m.pile) > 1:
		m.drop()
		m.wanted = ""
		if s = m.top(); s.loaded.IsZero() {
			m.load(s, 1)
		}
	}
}

// open shows a view. Without the project it needs, the projects are shown first.
func (m *model) open(name string, scope Scope, replace bool) {
	view := m.cfg.view(name)
	if view == nil {
		m.fail(fmt.Errorf("there's no view %q", name))
		return
	}
	for _, need := range view.Needs {
		if scope[need] != "" {
			continue
		}
		for i := range m.cfg.Views {
			if giver := &m.cfg.Views[i]; giver.Gives == need {
				m.wanted = view.Name
				m.say("Choose the " + need + " first")
				if m.top().view != giver {
					m.push(&screen{view: giver, scope: scope}, replace)
				}
				return
			}
		}
		m.fail(fmt.Errorf("%s needs a %s", view.Name, need))
		return
	}
	m.wanted = ""
	m.push(&screen{view: view, scope: scope}, replace)
}

// enterSpace goes in a space, "" for all of them: the view stays when it can.
func (m *model) enterSpace(name string) {
	view := m.top().view
	if view == nil || !view.Spaced {
		if view = m.cfg.view(m.cfg.Inside); view == nil {
			view = m.cfg.view(m.cfg.Home)
		}
	}
	if name != "" && !slices.Contains(m.spaces, name) {
		m.spaces = append(m.spaces[:min(len(m.spaces), 8):min(len(m.spaces), 8)], name)
	}
	for len(m.pile) > 0 {
		m.drop()
	}
	m.push(&screen{view: view, scope: Scope{}.With(m.cfg.Space, name)}, false)
}

// follow does what an action asks next.
func (m *model) follow(step Step, err error) {
	if err != nil {
		m.fail(err)
		return
	}
	if step.Message != "" {
		m.say(step.Message)
	}
	if step.Reload {
		m.load(m.top(), 1)
	}
	switch {
	case step.Command != "":
		for _, c := range m.cfg.Commands {
			if c.Name() == step.Command {
				m.command(c)
				return
			}
		}
		m.fail(fmt.Errorf("there's no command %q", step.Command))
	case step.Edit != nil:
		m.edit(step.Edit)
	case step.Text != nil:
		m.push(&screen{text: step.Text, scope: m.top().scope}, step.Replace)
	case step.View != "":
		name := step.View
		if m.wanted != "" {
			if v := m.cfg.view(m.wanted); !slices.ContainsFunc(v.Needs, func(n string) bool { return step.Scope[n] == "" }) {
				name = m.wanted
			}
		}
		m.open(name, step.Scope, step.Replace)
	}
}

// act runs an action elsewhere, then follows it. The screen may have changed in between: only the message is kept then.
func (m *model) act(run func() (Step, error)) {
	from := m.top()
	m.busy++
	m.spawn(func() func() {
		step, err := run()
		return func() {
			m.busy--
			if m.top() != from && err == nil {
				step = Step{Message: step.Message}
			}
			m.follow(step, err)
		}
	})
}

// start begins an action: its form, its question, then itself.
func (m *model) start(a Action) {
	s := m.top()
	row, ok := s.row()
	if !ok && !a.Always {
		m.fail(errors.New("choose a line first"))
		return
	}
	run := func(values map[string]string) {
		m.act(func() (Step, error) { return a.Run(s.scope, row, values) })
	}
	confirm := func(values map[string]string) {
		if a.Ask == nil {
			run(values)
			return
		}
		word := ""
		if a.Word != nil {
			word = a.Word(s.scope, row)
		}
		m.panel = &question{text: clean(a.Ask(s.scope, row)), word: word, yes: func() { run(values) }}
	}
	if a.Fields == nil {
		confirm(nil)
		return
	}
	m.panel = &form{title: a.Label, fields: a.Fields(s.scope, row), done: func(f []Field) { confirm(values(f)) }}
}

func values(fields []Field) map[string]string {
	out := map[string]string{}
	for _, f := range fields {
		out[f.Name] = f.Value
	}
	return out
}

func (m *model) details() {
	if row, ok := m.top().row(); ok && row.Object != nil {
		m.push(&screen{scope: m.top().scope, text: &Text{Title: row.ID, Load: func(context.Context) (string, error) { return Describe(row.Object), nil }}}, false)
	}
}

func (m *model) enter() {
	s := m.top()
	row, ok := s.row()
	if !ok {
		return
	}
	if s.view.Open == nil {
		m.details()
		return
	}
	m.act(func() (Step, error) { return s.view.Open(s.scope, row) })
}

// tick is called every second: some screens load again by themselves.
func (m *model) tick() {
	s := m.top()
	var every time.Duration
	if s.view != nil {
		every = s.view.Every
	} else if s.text != nil {
		every = s.text.Every
	}
	if every > 0 && !s.loading && !s.loaded.IsZero() && s.page <= 1 && m.now().Sub(s.loaded) >= every {
		m.load(s, 1)
	}
}

// key is what every key does: "a", "enter", "f5", "ctrl+c"...
func (m *model) key(k string) {
	if k == "ctrl+c" {
		m.quit = true
		return
	}
	if m.panel != nil {
		if k == "f10" {
			m.quit = true
			return
		}
		m.panel.key(m, k)
		return
	}
	m.message = ""
	s := m.top()
	page := max(1, m.bodyHeight()-2)
	switch k {
	case "f10":
		m.quit = true
	case "q", "esc", "backspace":
		if k == "q" && len(m.pile) == 1 && s.filter == "" && s.search == "" {
			m.quit = true
			return
		}
		m.back()
	case "up", "k":
		s.move(m, -1)
	case "down", "j":
		s.move(m, 1)
	case "pgup", "ctrl+b":
		s.move(m, -page)
	case "pgdown", "ctrl+f":
		s.move(m, page)
	case "home", "g":
		s.move(m, -1<<30)
	case "end", "G":
		s.move(m, 1<<30)
	case "left":
		s.left = max(0, s.left-8)
	case "right":
		if s.text != nil {
			s.left += 8
		}
	case "?", "f1":
		m.push(&screen{scope: s.scope, text: &Text{Title: "help", Load: func(context.Context) (string, error) { return m.help(s), nil }}}, false)
	case ":", "f9":
		m.panel = newPrompt(m)
	case "/", "f6":
		if s.text == nil {
			m.panel = &finder{before: s.filter}
		}
	case "f5", "ctrl+r":
		m.load(s, 1)
	case "f2":
		m.panel = newMenu(s)
	case "enter", "f3", "d":
		if s.text != nil {
			return
		}
		if a, ok := s.action(k); ok {
			m.start(a)
		} else if k == "enter" {
			m.enter()
		} else {
			m.details()
		}
	case "x":
		if s.secrets() {
			s.bare = !s.bare
			s.write()
			return
		}
		if a, ok := s.action(k); ok {
			m.start(a)
		}
	default:
		if n, err := strconv.Atoi(k); err == nil && m.cfg.Space != "" && s.view != nil {
			if n == 0 {
				m.enterSpace("")
			} else if n <= len(m.spaces) {
				m.enterSpace(m.spaces[n-1])
			}
			return
		}
		if a, ok := s.action(k); ok {
			m.start(a)
		}
	}
}

func (s *screen) action(k string) (Action, bool) {
	if s.view != nil {
		for _, a := range s.view.Actions {
			if a.Key == k || a.F > 0 && k == "f"+strconv.Itoa(a.F) {
				return a, true
			}
		}
	}
	return Action{}, false
}

// wheel and click are the mouse. A click on the line of the cursor opens it.
func (m *model) wheel(by int) {
	if m.panel == nil {
		m.top().move(m, by)
	}
}

func (m *model) click(x, y int) {
	if y == m.height-1 {
		if n := functionAt(x, m.width); n > 0 {
			m.key("f" + strconv.Itoa(n))
		}
		return
	}
	s := m.top()
	at := y - m.headerHeight() - 2 + s.top // the border, then the titles
	if m.panel != nil || s.text != nil || at < s.top || at >= len(s.shown()) || y >= m.headerHeight()+1+m.bodyHeight() {
		return
	}
	if at == s.cursor {
		m.enter()
		return
	}
	s.move(m, at-s.cursor)
}
