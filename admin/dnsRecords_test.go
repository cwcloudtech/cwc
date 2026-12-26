package admin

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestAdminAddDnsRecord(t *testing.T) {
	interval, timeout := dnsJobInterval, dnsJobTimeout
	defer func() { dnsJobInterval, dnsJobTimeout = interval, timeout }()
	dnsJobInterval, dnsJobTimeout = time.Millisecond, 200*time.Millisecond

	const record = `"record":"www","zone":"z.io","type":"A","ttl":60,"data":"1.2.3.4"`
	job := func(state string) string { return `{"job_id":"j1","state":"` + state + `",` + record + `}` }
	const ko = "" // the state can't be read

	for name, c := range map[string]struct {
		created string
		states  []string // the last one is repeated
		reads   int      // 0 when it isn't checked
		err     string
	}{
		"ready at once":  {"{" + record + "}", nil, 0, ""},
		"ready later":    {job("in_progress"), []string{job("in_progress"), job("complete")}, 2, ""},
		"failed":         {job("in_progress"), []string{`{"job_id":"j1","state":"error","message":"quota exceeded",` + record + `}`}, 1, "quota exceeded"},
		"network glitch": {job("in_progress"), []string{ko, ko, job("complete")}, 3, ""},
		"unreadable":     {job("in_progress"), []string{ko}, dnsJobMaxErrors, "can't be read"},
		"too long":       {job("in_progress"), []string{job("in_progress")}, 0, "still being created"},
	} {
		t.Run(name, func(t *testing.T) {
			reads := 0
			s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method == http.MethodPost {
					_, _ = io.WriteString(w, c.created)
					return
				}
				if r.URL.Path != "/v1/admin/dns/aws/create/j1" {
					t.Errorf("unexpected path %s", r.URL.Path)
				}
				reads++
				state := c.states[min(reads, len(c.states))-1]
				if state == ko {
					w.WriteHeader(http.StatusServiceUnavailable)
				}
				_, _ = io.WriteString(w, state)
			}))
			defer s.Close()
			t.Setenv("CWC_ENDPOINT", s.URL)

			client := &Client{provider: "aws", httpClient: s.Client()}
			got, err := client.AdminAddDnsRecord("www", "z.io", "A", 60, "1.2.3.4")
			if c.err != "" {
				if err == nil || !strings.Contains(err.Error(), c.err) {
					t.Errorf("error %v, want %q", err, c.err)
				}
			} else if err != nil || got.Record != "www" || got.TtlText() != "60" || got.DataText() != "1.2.3.4" {
				t.Errorf("%+v, %v", got, err)
			}
			if c.reads != 0 && reads != c.reads {
				t.Errorf("%d reads, want %d", reads, c.reads)
			}
		})
	}
}
