// Package cwai holds what the CWAI commands (MCP servers, subscriptions,
// sharing, budget, conversations, usage) share: a JSON call to the CWCloud API
// and the way their answers are printed (table, json or text).
package cwai

import (
	"bytes"
	"cwc/config"
	"cwc/httpcli"
	"cwc/utils"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"sort"
	"strings"

	"github.com/olekukonko/tablewriter"
)

// Object is a decoded JSON object answered by the API.
type Object = map[string]any

// Call sends method path (relative to /v1) with payload as JSON (nil: no body)
// and decodes the JSON answer. The API's error message comes back as the error.
func Call(method, path string, payload any) (Object, error) {
	buf := bytes.Buffer{}
	if payload != nil {
		if err := json.NewEncoder(&buf).Encode(payload); err != nil {
			return nil, err
		}
	}
	body, err := httpcli.HttpRequest(&http.Client{}, path, method, buf)
	if err != nil {
		return nil, err
	}
	defer body.Close()
	raw, err := io.ReadAll(body)
	if err != nil {
		return nil, err
	}
	out := Object{}
	if len(bytes.TrimSpace(raw)) == 0 {
		return out, nil
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		var list []any
		if json.Unmarshal(raw, &list) == nil {
			return Object{"results": list}, nil
		}
		return nil, fmt.Errorf("invalid response from %s %s: %w", method, path, err)
	}
	return out, nil
}

// MustCall is Call exiting with the error.
func MustCall(method, path string, payload any) Object {
	out, err := Call(method, path, payload)
	utils.ExitIfError(err)
	return out
}

// Query encodes the non-empty values as a query string ("" when none).
func Query(values map[string]string) string {
	q := url.Values{}
	for k, v := range values {
		if strings.TrimSpace(v) != "" {
			q.Set(k, v)
		}
	}
	if len(q) == 0 {
		return ""
	}
	return "?" + q.Encode()
}

// Path escapes one path segment.
func Path(segment string) string { return url.PathEscape(segment) }

// Items returns the list under key (or the first list of the answer).
func Items(resp Object, key string) []any {
	if list, ok := resp[key].([]any); ok {
		return list
	}
	return nil
}

// Column is one column of a table: its title and the field it shows.
type Column struct {
	Title string
	Field string
}

// Cols builds the columns from "Title:field" pairs.
func Cols(specs ...string) []Column {
	cols := make([]Column, 0, len(specs))
	for _, s := range specs {
		title, field, found := strings.Cut(s, ":")
		if !found {
			field = title
		}
		cols = append(cols, Column{Title: title, Field: field})
	}
	return cols
}

// PrintList prints the items: a table (pretty), the raw json, or one
// tab-separated line per item (text).
func PrintList(items []any, cols []Column, pretty bool, empty string) {
	switch {
	case config.IsPrettyFormatExpected(&pretty):
		if len(items) == 0 {
			fmt.Println(empty)
			return
		}
		table := tablewriter.NewWriter(os.Stdout)
		titles := make([]string, len(cols))
		for i, c := range cols {
			titles[i] = c.Title
		}
		table.SetHeader(titles)
		table.SetAutoWrapText(false)
		for _, item := range items {
			table.Append(row(item, cols))
		}
		table.Render()
	case config.GetDefaultFormat() == "json":
		utils.PrintJson(items)
	default:
		titles := make([]string, len(cols))
		for i, c := range cols {
			titles[i] = c.Title
		}
		fmt.Println(strings.Join(titles, "\t"))
		for _, item := range items {
			fmt.Println(strings.Join(row(item, cols), "\t"))
		}
	}
}

// PrintObject prints one object: its fields one per line (pretty or text), or
// the raw json. The "status" field of the answer is left out.
func PrintObject(obj Object, pretty bool) {
	obj = withoutStatus(obj)
	if config.GetDefaultFormat() == "json" && !pretty {
		utils.PrintJson(obj)
		return
	}
	keys := make([]string, 0, len(obj))
	for k := range obj {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		fmt.Printf("%s: %s\n", k, Cell(obj[k]))
	}
}

// PrintMessage prints the answer's message, or done when it has none.
func PrintMessage(resp Object, done string) {
	if msg, ok := resp["message"].(string); ok && strings.TrimSpace(msg) != "" {
		fmt.Println(msg)
		return
	}
	fmt.Println(done)
}

func withoutStatus(obj Object) Object {
	out := Object{}
	for k, v := range obj {
		if k != "status" && k != "i18n_code" {
			out[k] = v
		}
	}
	return out
}

func row(item any, cols []Column) []string {
	obj, ok := item.(map[string]any)
	if !ok {
		return []string{Cell(item)}
	}
	out := make([]string, len(cols))
	for i, c := range cols {
		out[i] = Cell(field(obj, c.Field))
	}
	return out
}

// field reads a dotted field ("owner.email").
func field(obj map[string]any, path string) any {
	var cur any = obj
	for _, part := range strings.Split(path, ".") {
		m, ok := cur.(map[string]any)
		if !ok {
			return nil
		}
		cur = m[part]
	}
	return cur
}

// Cell renders a JSON value on one line.
func Cell(v any) string {
	switch t := v.(type) {
	case nil:
		return ""
	case string:
		return t
	case float64:
		if t == float64(int64(t)) {
			return fmt.Sprintf("%d", int64(t))
		}
		return fmt.Sprintf("%g", t)
	case bool:
		return fmt.Sprintf("%t", t)
	default:
		b, _ := json.Marshal(t)
		return string(b)
	}
}

// WriteFile writes v as indented JSON to path ("-" or "": stdout).
func WriteFile(path string, v any) error {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	if path == "" || path == "-" {
		fmt.Println(string(b))
		return nil
	}
	return os.WriteFile(path, append(b, '\n'), 0o600)
}

// ReadFile reads a JSON object from path ("-": stdin).
func ReadFile(path string) (Object, error) {
	var raw []byte
	var err error
	if path == "-" {
		raw, err = io.ReadAll(os.Stdin)
	} else {
		raw, err = os.ReadFile(path)
	}
	if err != nil {
		return nil, err
	}
	out := Object{}
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, fmt.Errorf("%s is not a JSON object: %w", path, err)
	}
	return out, nil
}

// Headers parses "Name: value" (or "Name=value") headers.
func Headers(values []string) ([]Object, error) {
	out := []Object{}
	for _, h := range values {
		name, value, found := strings.Cut(h, ":")
		if !found {
			name, value, found = strings.Cut(h, "=")
		}
		if !found || strings.TrimSpace(name) == "" {
			return nil, fmt.Errorf("invalid header %q: expected \"Name: value\"", h)
		}
		out = append(out, Object{"name": strings.TrimSpace(name), "value": strings.TrimSpace(value)})
	}
	return out, nil
}
