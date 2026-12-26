package admin

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
)

// UnmarshalJSON also accepts an id which is a number, as for OVH, and keeps the numbers
// as they are written.
func (r *DnsRecord) UnmarshalJSON(b []byte) error {
	type plain DnsRecord
	record := struct {
		*plain
		Id interface{} `json:"id"`
	}{plain: (*plain)(r)}

	decoder := json.NewDecoder(bytes.NewReader(b))
	decoder.UseNumber()
	err := decoder.Decode(&record)
	if nil != err {
		return err
	}

	r.Id = dnsText(record.Id)
	return nil
}

// TtlText is the TTL to display.
func (r DnsRecord) TtlText() string { return dnsText(r.Ttl) }

// DataText is the values to display, one per line.
func (r DnsRecord) DataText() string { return dnsText(r.Data) }

func dnsText(value interface{}) string {
	switch v := value.(type) {
	case nil:
		return ""
	case []interface{}:
		lines := make([]string, len(v))
		for i := range v {
			lines[i] = dnsText(v[i])
		}
		return strings.Join(lines, "\n")
	default:
		return fmt.Sprintf("%v", v)
	}
}

func (c *Client) AdminAddDnsRecord(recordName string, dnsZone string, dnsType string, ttl int, data string) (*DnsRecord, error) {
	buf := bytes.Buffer{}
	dnsRecord := DnsRecordCreate{
		RecordName: recordName,
		DnsZone:    dnsZone,
		Type:       dnsType,
		Ttl:        ttl,
		Data:       data,
	}

	err := json.NewEncoder(&buf).Encode(dnsRecord)
	if nil != err {
		return nil, err
	}

	resp_body, err := c.httpRequest(fmt.Sprintf("/admin/dns/%s/create", c.provider), "POST", buf)
	if nil != err {
		return nil, err
	}

	created_record := &DnsRecord{}

	err = json.NewDecoder(resp_body).Decode(created_record)
	if nil != err {
		return nil, err
	}

	return created_record, nil
}

func (c *Client) GetAllDnsRecords() (*[]DnsRecord, error) {
	body, err := c.httpRequest(fmt.Sprintf("/admin/dns/%s/list", c.provider), "GET", bytes.Buffer{})
	if nil != err {
		return nil, err
	}

	dnsRecords := []DnsRecord{}

	err = json.NewDecoder(body).Decode(&dnsRecords)
	if nil != err {
		return nil, err
	}

	return &dnsRecords, nil
}

func (c *Client) DeleteDnsRecord(recordId string, recordName string, dnsZone string) error {
	buf := bytes.Buffer{}
	dnsRecord := DnsRecordDelete{
		Id:         recordId,
		RecordName: recordName,
		DnsZone:    dnsZone,
	}

	err := json.NewEncoder(&buf).Encode(dnsRecord)
	if nil != err {
		return err
	}

	_, err = c.httpRequest(fmt.Sprintf("/admin/dns/%s/delete", c.provider), "PATCH", buf)
	if nil != err {
		return err
	}

	return nil
}
