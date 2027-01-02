//go:build !js

package cmd

import (
	"cwc/tui"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// Entering a bucket lists its folders, page after page, then downloads a file. Entering a registry lists its images, then their versions.
func TestTuiExplore(t *testing.T) {
	for admin, base := range map[bool]string{false: "/v1/%s/scw/fr-par/7", true: "/v1/admin/%s/7"} {
		cfg, _ := api(t, admin)
		bucket, registry := fmt.Sprintf(base, "bucket"), fmt.Sprintf(base, "registry")
		var seen []string
		var srv *httptest.Server
		srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			seen = append(seen, r.URL.RequestURI())
			body, ok := map[string]string{
				bucket + "/objects":                              `{"items":[{"type":"folder","name":"my docs","path":"my docs/","size":null}],"next":null}`,
				bucket + "/objects?path=my+docs%2F":              `{"items":[{"type":"file","name":"a.txt","path":"my docs/a.txt","size":1536,"updated_at":"2027-01-02T03:04:05Z"}],"next":"c+1"}`,
				bucket + "/objects?cursor=c%2B1&path=my+docs%2F": `{"items":[{"type":"file","name":"b.txt","path":"my docs/b.txt","size":5}],"next":null}`,
				bucket + "/download?path=my+docs%2Fb.txt":        `{"url":"` + srv.URL + `/signed?key=abc"}`,
				"/signed?key=abc":                                "hello",
				registry + "/images":                             `{"items":[{"name":"team/web","reference":"h/ns/team/web"}],"next":null}`,
				registry + "/images/versions?image=team%2Fweb":   `{"items":[{"digest":"sha256:aa","tags":["1.0","latest"],"size":null}],"next":null}`,
			}[r.URL.RequestURI()]
			if !ok {
				w.WriteHeader(http.StatusNotFound)
			}
			_, _ = io.WriteString(w, body)
		}))
		defer srv.Close()
		t.Setenv("CWC_ENDPOINT", srv.URL)
		resource := tui.Row{ID: "7", Object: object{"name": "data", "access_key": "a", "secret_key": "s"}}

		step, err := view(t, cfg, "buckets").Open(tui.Scope{"project": "shop (12)"}, resource)
		if err != nil || step.View != "files" {
			t.Fatalf("%+v %v", step, err)
		}
		files := view(t, cfg, "files")
		page, err := files.Load(tui.Query{Scope: step.Scope, Page: 1})
		if err != nil || len(page.Rows) != 1 || page.More || page.Rows[0].Cells[0] != "my docs/" {
			t.Fatalf("%+v %v", page, err)
		}
		step, err = files.Open(step.Scope, page.Rows[0])
		if err != nil || step.View != "files" {
			t.Fatalf("%+v %v", step, err)
		}
		first, err := files.Load(tui.Query{Scope: step.Scope, Page: 1})
		if err != nil || !first.More || first.Rows[0].Cells[1] != "1.5 KB" {
			t.Fatalf("%+v %v", first, err)
		}
		second, err := files.Load(tui.Query{Scope: step.Scope, Page: 2})
		if err != nil || second.More || second.Rows[0].ID != "my docs/b.txt" {
			t.Fatalf("%+v %v", second, err)
		}
		target := filepath.Join(t.TempDir(), "b.txt")
		save := func() error {
			_, err := files.Actions[0].Run(step.Scope, second.Rows[0], map[string]string{"file": target})
			return err
		}
		if err := save(); err != nil {
			t.Fatal(err)
		}
		if b, err := os.ReadFile(target); err != nil || string(b) != "hello" {
			t.Errorf("%q %v", b, err)
		}
		if err := save(); err == nil {
			t.Error("a file which exists was replaced")
		}

		if step, err = view(t, cfg, "registries").Open(nil, resource); err != nil || step.View != "images" {
			t.Fatalf("%+v %v", step, err)
		}
		if page, err = view(t, cfg, "images").Load(tui.Query{Scope: step.Scope, Page: 1}); err != nil || page.Rows[0].ID != "team/web" {
			t.Fatalf("%+v %v", page, err)
		}
		if step, err = view(t, cfg, "images").Open(step.Scope, page.Rows[0]); err != nil || step.View != "versions" {
			t.Fatalf("%+v %v", step, err)
		}
		if page, err = view(t, cfg, "versions").Load(tui.Query{Scope: step.Scope, Page: 1}); err != nil || !slices.Equal(page.Rows[0].Cells, []string{"1.0, latest", "", "", "sha256:aa"}) {
			t.Fatalf("%+v %v", page, err)
		}

		// the keys are never sent, and nothing is asked without them
		if all := strings.Join(seen, " "); strings.Contains(all, "access") || strings.Contains(all, "secret") {
			t.Error(all)
		}
		for _, kind := range []string{"buckets", "registries"} {
			if step, err := view(t, cfg, kind).Open(nil, tui.Row{ID: "7", Object: object{"name": "data", "access_key": "a", "secret_key": nil}}); err != nil || step.View != "" || step.Message == "" {
				t.Errorf("%s without keys: %+v %v", kind, step, err)
			}
		}
	}
}

func TestDownloadName(t *testing.T) {
	for name, want := range map[string]string{"a.txt": "a.txt", "..": "file", `..\..\x`: ".._.._x", "": "file"} {
		if got := downloadFields(nil, tui.Row{Object: object{"name": name}})[0].Value; got != want {
			t.Errorf("%q: %q", name, got)
		}
	}
}
