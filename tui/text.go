package tui

import (
	"encoding/json"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"
	"unicode"

	gotui "github.com/grindlemire/go-tui"
)

var escapes = regexp.MustCompile("\x1b(\\[[0-9;?]*[ -/]*[@-~]|\\][^\x07\x1b]*(\x07|\x1b\\\\)?|[@-Z\\\\-_])")

// clean takes out what would act on the terminal: a title or a log comes from anyone.
func clean(s string) string {
	s = escapes.ReplaceAllString(s, "")
	return strings.Map(func(r rune) rune {
		switch {
		case r == '\t' || r == '\n' || r == '\r':
			return ' '
		case unicode.IsControl(r) || unicode.In(r, unicode.Bidi_Control):
			return -1
		}
		return r
	}, s)
}

// split makes the lines of a page. A \r starts its line again, as the progress bars do.
func split(s string) []string {
	s = strings.TrimRight(strings.ReplaceAll(s, "\r\n", "\n"), "\n")
	lines := strings.Split(s, "\n")
	for i, l := range lines {
		l = strings.TrimRight(l, "\r")
		if at := strings.LastIndexByte(l, '\r'); at >= 0 {
			l = l[at+1:]
		}
		lines[i] = clean(strings.ReplaceAll(l, "\t", "    "))
	}
	return lines
}

// cut makes a text exactly n cells wide.
func cut(s string, n int) string {
	if n <= 0 {
		return ""
	}
	if w := gotui.StringWidth(s); w <= n {
		return s + strings.Repeat(" ", n-w)
	}
	var b strings.Builder
	used := 0
	for s != "" {
		cluster, w, size := gotui.NextCluster(s)
		if used+w > n-1 {
			break
		}
		b.WriteString(cluster)
		used, s = used+w, s[size:]
	}
	return b.String() + "…" + strings.Repeat(" ", n-1-used)
}

// skip takes out the first n cells of a text.
func skip(s string, n int) string {
	for n > 0 && s != "" {
		_, w, size := gotui.NextCluster(s)
		n, s = n-w, s[size:]
	}
	return s
}

// widths shares the width between the columns: the widest ones give way first.
func widths(columns []string, rows []Row, total int) []int {
	out := make([]int, len(columns))
	for i, c := range columns {
		out[i] = gotui.StringWidth(c)
	}
	for _, r := range rows {
		for i := range min(len(out), len(r.Cells)) {
			out[i] = min(max(out[i], gotui.StringWidth(r.Cells[i])), 100)
		}
	}
	for {
		sum, widest := 2*(len(out)-1), 0
		for i, w := range out {
			sum += w
			if w > out[widest] {
				widest = i
			}
		}
		if sum <= total || len(out) == 0 || out[widest] <= 6 {
			return out
		}
		out[widest]--
	}
}

// Describe writes an object with a line for each field. The secrets are hidden.
func Describe(v any) string {
	b, err := json.Marshal(v)
	if err != nil {
		return err.Error()
	}
	dec := json.NewDecoder(strings.NewReader(string(b)))
	dec.UseNumber()
	var out any
	if err := dec.Decode(&out); err != nil {
		return err.Error()
	}
	var w strings.Builder
	describe(&w, out, "")
	return w.String()
}

func describe(w *strings.Builder, v any, indent string) {
	switch x := v.(type) {
	case map[string]any:
		named, _ := x["name"].(string) // a header, or a variable: {"name": "Authorization", "value": "..."}
		for _, k := range slices.Sorted(maps.Keys(x)) {
			switch y := x[k].(type) {
			case map[string]any, []any:
				if n := size(y); n > 0 {
					fmt.Fprintf(w, "%s%s:\n", indent, k)
					describe(w, y, indent+"  ")
				}
			case nil:
			case string:
				switch {
				case y == "":
				case isSecret(k, false), k == "value" && private.MatchString(named):
					fmt.Fprintf(w, "%s%s: %s\n", indent, k, hidden)
				case strings.Contains(y, "\n"):
					fmt.Fprintf(w, "%s%s:\n%s  %s\n", indent, k, indent, strings.ReplaceAll(strings.TrimSpace(y), "\n", "\n"+indent+"  "))
				default:
					fmt.Fprintf(w, "%s%s: %s\n", indent, k, y)
				}
			default:
				fmt.Fprintf(w, "%s%s: %v\n", indent, k, y)
			}
		}
	case []any:
		for _, y := range x {
			if size(y) > 0 {
				var one strings.Builder
				describe(&one, y, indent+"  ")
				fmt.Fprintf(w, "%s- %s", indent, strings.TrimPrefix(one.String(), indent+"  "))
			} else if y != nil && size(y) < 0 {
				fmt.Fprintf(w, "%s- %v\n", indent, y)
			}
		}
	default:
		fmt.Fprintf(w, "%s%v\n", indent, x)
	}
}

// size is the number of fields of an object or of a list, -1 for a simple value.
func size(v any) int {
	switch x := v.(type) {
	case map[string]any:
		return len(x)
	case []any:
		return len(x)
	}
	return -1
}
