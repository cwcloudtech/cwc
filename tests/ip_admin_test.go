package test

import (
	adminEntity "cwc/admin"
	"testing"
)

func TestIpsQuery(t *testing.T) {
	banned, notBanned := true, false
	cases := []struct {
		filter adminEntity.IpFilter
		want   string
	}{
		{adminEntity.IpFilter{}, ""},
		{adminEntity.IpFilter{Banned: &banned}, "?banned=true"},
		{adminEntity.IpFilter{Banned: &notBanned, Limit: 50}, "?banned=false&limit=50"},
		{adminEntity.IpFilter{Search: "a&b c", UserId: "7", Page: 2, Limit: 10}, "?limit=10&page=2&search=a%26b+c&user_id=7"},
	}
	for _, c := range cases {
		if got := adminEntity.IpsQuery(c.filter); got != c.want {
			t.Errorf("IpsQuery(%+v) = %q, want %q", c.filter, got, c.want)
		}
	}
}

func TestAuditQuery(t *testing.T) {
	got := adminEntity.AuditQuery(adminEntity.AuditFilter{UserId: "3", Action: "ip.ban", Ip: "::1", DateFrom: "2026-12-01", DateTo: "2026-12-04"})
	want := "?action=ip.ban&date_from=2026-12-01&date_to=2026-12-04&ip=%3A%3A1&user_id=3"
	if got != want {
		t.Errorf("AuditQuery = %q, want %q", got, want)
	}
}
