package tui

import (
	"bytes"
	"encoding/json"
	"regexp"
	"strings"
)

const hidden = "*******"

var (
	// secret is the names of what isn't shown: fields, flags and columns.
	secret = regexp.MustCompile(`(?i)(password|passphrase|secret|token$|api_?key|access_?key|private_?key|credentials$|^headers$|^callbacks$)`)
	// private is the headers and the variables whose value isn't shown.
	private = regexp.MustCompile(`(?i)(authorization|cookie|password|secret|token|key)`)
	// holders is the commands whose values are secrets: variables, vault, settings.
	holders = regexp.MustCompile(`(?i)\b(variable|vault|secret|configure)\b`)
	pair    = regexp.MustCompile(`^(\s*(?:[-➤]\s+)?"?)([A-Za-z][\w .-]*?)("?\s*[:=]\s*)(.+?)(,?)$`)
	inURL   = regexp.MustCompile(`(://[^/\s:@"]*:)[^/\s@"]+@`)
	simple  = regexp.MustCompile(`^("?"?|-?[0-9.]+|true|false|null|~|<nil>|[\[{]+|\[\]|\{\}|map\[\]|\|-?|>-?)$`)
)

// isSecret tells if a name is the one of a secret. values: those named "value" are secrets too.
func isSecret(name string, values bool) bool {
	name = strings.ReplaceAll(strings.ReplaceAll(strings.TrimSpace(name), " ", "_"), "-", "_")
	return secret.MatchString(name) || values && strings.EqualFold(name, "value")
}

// hide takes the secrets out of what a command prints: JSON, YAML, fields, tables or tabs.
func hide(text string, values bool) string {
	var b bytes.Buffer
	if json.Indent(&b, []byte(text), "", "  ") == nil { // on a line of its own, each field can be read
		text = b.String()
	}
	lines := strings.Split(inURL.ReplaceAllString(text, "${1}"+hidden+"@"), "\n")
	var columns []string // the titles of the current table
	separator, last := "", ""
	block := -1 // the indentation of a secret written on several lines
	for i, l := range lines {
		trimmed := strings.TrimSpace(l)
		if block >= 0 {
			if trimmed == "" || len(l)-len(strings.TrimLeft(l, " ")) > block {
				lines[i] = ""
				continue
			}
			block = -1
		}
		if strings.HasPrefix(trimmed, "+-") {
			continue
		}
		s := ""
		if strings.HasPrefix(trimmed, "|") {
			s = "|"
		} else if strings.Contains(l, "\t") && strings.TrimLeft(l, "\t") == l {
			s = "\t"
		}
		if s != separator {
			columns, separator = nil, s
		}
		if s != "" {
			cells := strings.Split(l, s)
			if columns == nil {
				columns = cells
				if !fieldsTable(cells) {
					continue
				}
			}
			lines[i] = strings.Join(hideCells(columns, cells, values), s)
			continue
		}
		m := pair.FindStringSubmatch(l)
		if m == nil {
			continue
		}
		name, value := m[2], strings.TrimSpace(m[4])
		if n := strings.ToLower(name); n == "name" || n == "key" {
			last = value
		}
		if !isSecret(name, values) && (!strings.EqualFold(name, "value") || !private.MatchString(last)) {
			continue
		}
		if strings.HasPrefix(value, "|") || strings.HasPrefix(value, ">") {
			block = len(l) - len(strings.TrimLeft(l, " "))
		}
		if !simple.MatchString(value) {
			if strings.HasPrefix(value, `"`) {
				value = `"` + hidden + `"`
			} else {
				value = hidden
			}
			lines[i] = m[1] + m[2] + m[3] + value + m[5]
		}
	}
	return strings.Join(lines, "\n")
}

// fieldsTable tells if a table has a field by line, without titles.
func fieldsTable(cells []string) bool {
	return len(cells) == 4 && cells[0] == "" && isSecret(cells[1], false)
}

func hideCells(titles, cells []string, values bool) []string {
	column := func(i int) bool { return isSecret(titles[i], values) }
	any := false
	for i := range titles {
		any = any || column(i)
	}
	if len(cells) != len(titles) {
		if any { // the columns can't be told apart
			return []string{hidden}
		}
		return cells
	}
	named := len(cells) == 4 && cells[0] == "" && isSecret(cells[1], false) // | token | abc |
	for i, c := range cells {
		if v := strings.TrimSpace(c); (column(i) || named && i == 2) && !simple.MatchString(v) {
			cells[i] = strings.Replace(c, v, hidden+strings.Repeat(" ", max(0, len(v)-len(hidden))), 1)
		}
	}
	return cells
}
