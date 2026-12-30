package admin

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

// The API has the id at the end of the path, unlike the other actions on an instance.
func TestAdminRefreshInstance(t *testing.T) {
	var asked string
	s := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) { asked = r.Method + " " + r.URL.Path }))
	defer s.Close()
	t.Setenv("HOME", t.TempDir())
	t.Setenv("CWC_ENDPOINT", s.URL)
	t.Setenv("CWC_PROVIDER", "scaleway")
	c, err := NewClient()
	if err != nil {
		t.Fatal(err)
	}
	if err := c.AdminRefreshInstance("12"); err != nil || asked != "POST /v1/admin/instance/refresh/12" {
		t.Errorf("%s: %v", asked, err)
	}
}
