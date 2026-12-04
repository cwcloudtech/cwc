package admin

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
)

// IpBan is the ban of an address: why, by whom and when.
type IpBan struct {
	Reason string `json:"reason"`
	By     string `json:"by"`
	At     string `json:"at"`
}

// IpUser is a user seen behind an address.
type IpUser struct {
	Id        int    `json:"id"`
	Email     string `json:"email"`
	IsAdmin   bool   `json:"is_admin"`
	Count     int    `json:"count"`
	FirstSeen string `json:"first_seen"`
	LastSeen  string `json:"last_seen"`
}

// IpAddress is an address seen by the API, with its geolocation, ban and users.
type IpAddress struct {
	Ip        string         `json:"ip"`
	Banned    bool           `json:"banned"`
	Ban       *IpBan         `json:"ban"`
	Geo       map[string]any `json:"geo"`
	FirstSeen string         `json:"first_seen"`
	LastSeen  string         `json:"last_seen"`
	Users     []IpUser       `json:"users"`
}

// ResponseIps is a page of addresses.
type ResponseIps struct {
	Total   int         `json:"total"`
	Page    int         `json:"page"`
	Limit   int         `json:"limit"`
	Results []IpAddress `json:"results"`
}

// IpStats counts the addresses.
type IpStats struct {
	Total     int `json:"total"`
	Banned    int `json:"banned"`
	SeenToday int `json:"seen_today"`
	NewToday  int `json:"new_today"`
}

// IpFilter narrows the address list; Banned nil means both.
type IpFilter struct {
	Search string
	Banned *bool
	UserId string
	Page   int
	Limit  int
}

// AuditEntry is one line of the audit trail.
type AuditEntry struct {
	Id        string         `json:"id"`
	UserId    *int           `json:"user_id"`
	Email     string         `json:"email"`
	Action    string         `json:"action"`
	Data      map[string]any `json:"data"`
	CreatedAt string         `json:"created_at"`
}

// ResponseAudit is a page of the audit trail.
type ResponseAudit struct {
	Total   int          `json:"total"`
	Page    int          `json:"page"`
	Limit   int          `json:"limit"`
	Results []AuditEntry `json:"results"`
}

// AuditFilter narrows the audit trail (dates as YYYY-MM-DD or ISO 8601).
type AuditFilter struct {
	UserId   string
	Action   string
	Ip       string
	Search   string
	DateFrom string
	DateTo   string
	Page     int
	Limit    int
}

// IpsQuery is the query string of GET /admin/ips.
func IpsQuery(f IpFilter) string {
	q := url.Values{}
	set(q, "search", f.Search)
	if f.Banned != nil {
		q.Set("banned", strconv.FormatBool(*f.Banned))
	}
	set(q, "user_id", f.UserId)
	paging(q, f.Page, f.Limit)
	return encode(q)
}

// AuditQuery is the query string of GET /admin/audit.
func AuditQuery(f AuditFilter) string {
	q := url.Values{}
	set(q, "user_id", f.UserId)
	set(q, "action", f.Action)
	set(q, "ip", f.Ip)
	set(q, "search", f.Search)
	set(q, "date_from", f.DateFrom)
	set(q, "date_to", f.DateTo)
	paging(q, f.Page, f.Limit)
	return encode(q)
}

func set(q url.Values, key, value string) {
	if value != "" {
		q.Set(key, value)
	}
}

func paging(q url.Values, page, limit int) {
	if page > 0 {
		q.Set("page", strconv.Itoa(page))
	}
	if limit > 0 {
		q.Set("limit", strconv.Itoa(limit))
	}
}

func encode(q url.Values) string {
	if len(q) == 0 {
		return ""
	}
	return "?" + q.Encode()
}

func (c *Client) GetIps(f IpFilter) (*ResponseIps, error) {
	response := ResponseIps{}
	return &response, c.getJson("/admin/ips"+IpsQuery(f), "GET", bytes.Buffer{}, &response)
}

func (c *Client) GetIp(ip string) (*IpAddress, error) {
	response := IpAddress{}
	return &response, c.getJson("/admin/ips/"+url.PathEscape(ip), "GET", bytes.Buffer{}, &response)
}

func (c *Client) GetIpStats() (*IpStats, error) {
	response := IpStats{}
	return &response, c.getJson("/admin/ips/stats", "GET", bytes.Buffer{}, &response)
}

// BanIp bans (ban = true, with an optional reason) or unbans an address.
func (c *Client) BanIp(ip string, ban bool, reason string) (*IpAddress, error) {
	payload := map[string]any{"action": "unban"}
	if ban {
		payload = map[string]any{"action": "ban"}
		if reason != "" {
			payload["reason"] = reason
		}
	}
	buf := bytes.Buffer{}
	if err := json.NewEncoder(&buf).Encode(payload); err != nil {
		return nil, err
	}
	response := IpAddress{}
	return &response, c.getJson("/admin/ips/"+url.PathEscape(ip), "PUT", buf, &response)
}

// RefreshIpGeo geolocates an address again.
func (c *Client) RefreshIpGeo(ip string) (*IpAddress, error) {
	response := IpAddress{}
	return &response, c.getJson("/admin/ips/"+url.PathEscape(ip)+"/geo", "POST", bytes.Buffer{}, &response)
}

func (c *Client) GetAudit(f AuditFilter) (*ResponseAudit, error) {
	response := ResponseAudit{}
	return &response, c.getJson("/admin/audit"+AuditQuery(f), "GET", bytes.Buffer{}, &response)
}

func (c *Client) getJson(path, method string, body bytes.Buffer, out any) error {
	reader, err := c.httpRequest(path, method, body)
	if nil != err {
		return err
	}
	defer reader.Close()
	if err := json.NewDecoder(reader).Decode(out); nil != err {
		return fmt.Errorf("invalid response from %s %s: %w", method, path, err)
	}
	return nil
}
