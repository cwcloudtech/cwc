package admin

import (
	"cwc/admin"
	"cwc/config"
	"cwc/utils"
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/olekukonko/tablewriter"
)

// ipRow is the one-line view of an address (text format).
type ipRow struct {
	Ip       string
	Banned   bool
	Location string
	Org      string
	Users    string
	LastSeen string
}

func toIpRow(ip admin.IpAddress) ipRow {
	return ipRow{Ip: ip.Ip, Banned: ip.Banned, Location: ipLocation(ip.Geo), Org: geoString(ip.Geo, "org", "isp"),
		Users: ipUsers(ip.Users), LastSeen: ip.LastSeen}
}

func HandleGetIps(response *admin.ResponseIps, pretty *bool) {
	if config.IsPrettyFormatExpected(pretty) {
		displayIpsAsTable(response)
	} else if config.GetDefaultFormat() == "json" {
		utils.PrintJson(response)
	} else {
		rows := make([]ipRow, 0, len(response.Results))
		for _, ip := range response.Results {
			rows = append(rows, toIpRow(ip))
		}
		utils.PrintMultiRow(ipRow{}, rows)
	}
}

func HandleGetIp(ip *admin.IpAddress, pretty *bool) {
	if config.IsPrettyFormatExpected(pretty) {
		displayIp(ip)
	} else if config.GetDefaultFormat() == "json" {
		utils.PrintJson(ip)
	} else {
		utils.PrintRow(toIpRow(*ip))
	}
}

func HandleGetIpStats(stats *admin.IpStats, pretty *bool) {
	if config.IsPrettyFormatExpected(pretty) {
		utils.PrintPretty("IP addresses", *stats)
	} else if config.GetDefaultFormat() == "json" {
		utils.PrintJson(stats)
	} else {
		utils.PrintRow(*stats)
	}
}

func displayIpsAsTable(response *admin.ResponseIps) {
	if len(response.Results) == 0 {
		fmt.Println("No IP addresses found")
		return
	}
	table := tablewriter.NewWriter(os.Stdout)
	table.SetHeader([]string{"IP", "Banned", "Location", "Org", "Users", "Last seen"})
	for _, ip := range response.Results {
		r := toIpRow(ip)
		table.Append([]string{r.Ip, fmt.Sprintf("%t", r.Banned), r.Location, r.Org, r.Users, r.LastSeen})
	}
	table.Render()
	fmt.Printf("Page %d (%d per page), %d addresses in total\n", response.Page, response.Limit, response.Total)
}

func displayIp(ip *admin.IpAddress) {
	fmt.Printf("IP address: %s\n", ip.Ip)
	fmt.Printf("  First seen: %s\n  Last seen: %s\n", ip.FirstSeen, ip.LastSeen)
	if ip.Banned && ip.Ban != nil {
		fmt.Printf("  Banned: yes, by %s at %s, reason: %s\n", ip.Ban.By, ip.Ban.At, orDash(ip.Ban.Reason))
	} else {
		fmt.Println("  Banned: no")
	}
	if len(ip.Geo) == 0 {
		fmt.Println("  Geolocation: unknown")
	} else {
		fmt.Printf("  Geolocation: %s (%s)\n", orDash(ipLocation(ip.Geo)), orDash(geoString(ip.Geo, "org", "isp")))
	}
	if len(ip.Users) == 0 {
		fmt.Println("  Users: none")
		return
	}
	table := tablewriter.NewWriter(os.Stdout)
	table.SetHeader([]string{"User ID", "Email", "Admin", "Requests", "First seen", "Last seen"})
	for _, u := range ip.Users {
		table.Append([]string{fmt.Sprintf("%d", u.Id), u.Email, fmt.Sprintf("%t", u.IsAdmin), fmt.Sprintf("%d", u.Count), u.FirstSeen, u.LastSeen})
	}
	table.Render()
}

// ipLocation is "City, Region, Country" without the unknown parts.
func ipLocation(geo map[string]any) string {
	parts := []string{}
	for _, key := range []string{"city", "region", "country"} {
		if v := geoString(geo, key); v != "" {
			parts = append(parts, v)
		}
	}
	return strings.Join(parts, ", ")
}

// geoString is the first non-empty of the geolocation keys.
func geoString(geo map[string]any, keys ...string) string {
	for _, key := range keys {
		if v, ok := geo[key].(string); ok && strings.TrimSpace(v) != "" {
			return strings.TrimSpace(v)
		}
	}
	return ""
}

func ipUsers(users []admin.IpUser) string {
	emails := make([]string, 0, len(users))
	for _, u := range users {
		emails = append(emails, u.Email)
	}
	return strings.Join(emails, ", ")
}

func orDash(s string) string {
	if strings.TrimSpace(s) == "" {
		return "-"
	}
	return s
}

// auditRow is the one-line view of an audit entry (text format).
type auditRow struct {
	CreatedAt string
	Email     string
	Action    string
	Data      string
}

func toAuditRow(e admin.AuditEntry) auditRow {
	data, _ := json.Marshal(e.Data)
	return auditRow{CreatedAt: e.CreatedAt, Email: e.Email, Action: e.Action, Data: string(data)}
}

func HandleGetAudit(response *admin.ResponseAudit, pretty *bool) {
	if config.IsPrettyFormatExpected(pretty) {
		if len(response.Results) == 0 {
			fmt.Println("No audit entries found")
			return
		}
		table := tablewriter.NewWriter(os.Stdout)
		table.SetHeader([]string{"Date", "User", "Action", "Details"})
		table.SetAutoWrapText(false)
		for _, e := range response.Results {
			r := toAuditRow(e)
			table.Append([]string{r.CreatedAt, orDash(r.Email), r.Action, r.Data})
		}
		table.Render()
		fmt.Printf("Page %d (%d per page), %d entries in total\n", response.Page, response.Limit, response.Total)
	} else if config.GetDefaultFormat() == "json" {
		utils.PrintJson(response)
	} else {
		rows := make([]auditRow, 0, len(response.Results))
		for _, e := range response.Results {
			rows = append(rows, toAuditRow(e))
		}
		utils.PrintMultiRow(auditRow{}, rows)
	}
}
