package cmd

import (
	"cwc/tui"
	"errors"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"
)

// pages reads a list which the API gives page after page. Its cursors are kept from one page to the next.
func pages(path func(tui.Scope) string, query func(tui.Scope) url.Values, row func(item any) tui.Row) func(tui.Query) (tui.Page, error) {
	var mu sync.Mutex
	cursors := map[string]string{}
	return func(q tui.Query) (tui.Page, error) {
		address, values := path(q.Scope), query(q.Scope)
		list := address + "?" + values.Encode() + "#"
		if q.Page > 1 {
			mu.Lock()
			cursor := cursors[list+strconv.Itoa(q.Page)]
			mu.Unlock()
			if cursor == "" {
				return tui.Page{}, nil
			}
			values.Set("cursor", cursor)
		}
		if len(values) > 0 {
			address += "?" + values.Encode()
		}
		out, err := call("GET", address, nil)
		if err != nil {
			return tui.Page{}, err
		}
		o, _ := out.(object)
		items, ok := o["items"].([]any)
		if !ok {
			return tui.Page{}, fmt.Errorf("unexpected answer of %s", path(q.Scope))
		}
		next := field(out, "next")
		mu.Lock()
		cursors[list+strconv.Itoa(q.Page+1)] = next
		mu.Unlock()
		page := tui.Page{More: next != ""}
		for _, item := range items {
			page.Rows = append(page.Rows, row(item))
		}
		return page, nil
	}
}

// explore goes in a bucket or in a registry. Without its keys the API can't read it: its details are shown instead.
func explore(kind, view string) func(tui.Scope, tui.Row) (tui.Step, error) {
	return func(_ tui.Scope, r tui.Row) (tui.Step, error) {
		if field(r.Object, "access_key") == "" || field(r.Object, "secret_key") == "" {
			return tui.Step{Message: "This " + kind + " has no keys to read its content: press d to see its details"}, nil
		}
		return tui.Step{View: view, Scope: tui.Scope{kind: projectSpace(r), "ref": projectSpace(r)}}, nil
	}
}

func exploreViews(w where) []tui.View {
	in := func(kind, end string) func(tui.Scope) string {
		return func(s tui.Scope) string { return w.one(kind, projectId(s[kind])) + end }
	}
	return []tui.View{
		{Name: "files", Aliases: []string{"objects"}, Short: "The folders and the files of a bucket", Needs: []string{"bucket"},
			Columns: []string{"Name", "Size", "Updated"},
			Load: pages(in("bucket", "/objects"), func(s tui.Scope) url.Values {
				if s["path"] == "" {
					return url.Values{}
				}
				return url.Values{"path": {s["path"]}}
			}, func(item any) tui.Row {
				name := field(item, "name")
				if field(item, "type") == "folder" {
					name += "/"
				}
				return tui.Row{ID: field(item, "path"), Object: item, Cells: []string{name, size(field(item, "size")), day(field(item, "updated_at"))}}
			}),
			Open: func(s tui.Scope, r tui.Row) (tui.Step, error) {
				if field(r.Object, "type") == "folder" {
					return tui.Step{View: "files", Scope: s.With("path", r.ID)}, nil
				}
				return tui.Step{Message: "Press s to download this file"}, nil
			},
			Actions: []tui.Action{{Key: "s", Label: "Download", Fields: downloadFields, Run: func(s tui.Scope, r tui.Row, values map[string]string) (tui.Step, error) {
				if field(r.Object, "type") == "folder" {
					return tui.Step{}, errors.New("only a file can be downloaded")
				}
				out, err := call("GET", in("bucket", "/download")(s)+"?"+url.Values{"path": {r.ID}}.Encode(), nil)
				if err != nil {
					return tui.Step{}, err
				}
				return download(field(out, "url"), values["file"])
			}}}},
		{Name: "images", Aliases: []string{"image"}, Short: "The images of a registry", Needs: []string{"registry"}, Gives: "image",
			Columns: []string{"Name", "Updated", "Reference"},
			Load: pages(in("registry", "/images"), func(tui.Scope) url.Values { return url.Values{} }, func(item any) tui.Row {
				return tui.Row{ID: field(item, "name"), Object: item, Cells: []string{field(item, "name"), day(field(item, "updated_at")), field(item, "reference")}}
			}),
			Open: func(s tui.Scope, r tui.Row) (tui.Step, error) {
				return tui.Step{View: "versions", Scope: s.With("image", r.ID, "path", r.ID)}, nil
			}},
		{Name: "versions", Aliases: []string{"tags"}, Short: "The digests and the tags of an image", Needs: []string{"registry", "image"},
			Columns: []string{"Tags", "Size", "Updated", "Digest"},
			Load: pages(in("registry", "/images/versions"), func(s tui.Scope) url.Values { return url.Values{"image": {s["image"]}} }, func(item any) tui.Row {
				o, _ := item.(object)
				list, _ := o["tags"].([]any)
				var tags []string
				for _, t := range list {
					tags = append(tags, fmt.Sprint(t))
				}
				return tui.Row{ID: field(item, "digest"), Object: item, Cells: []string{strings.Join(tags, ", "), size(field(item, "size")), day(field(item, "updated_at")), field(item, "digest")}}
			})},
	}
}

// size is a number of bytes for a human.
func size(bytes string) string {
	n, err := strconv.ParseFloat(bytes, 64)
	if err != nil {
		return ""
	}
	unit := 0
	units := []string{"B", "KB", "MB", "GB", "TB"}
	for n >= 1024 && unit < len(units)-1 {
		n /= 1024
		unit++
	}
	if unit == 0 {
		return bytes + " B"
	}
	return fmt.Sprintf("%.1f %s", n, units[unit])
}

func day(date string) string {
	t, err := time.Parse(time.RFC3339, date)
	if err != nil {
		return date
	}
	return t.Local().Format("2006-01-02 15:04")
}
