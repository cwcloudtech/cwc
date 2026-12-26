package admin

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"time"
)

// The API creates a record in the background: it gives up after 15 minutes.
var (
	dnsJobInterval = 2 * time.Second
	dnsJobTimeout  = 16 * time.Minute
)

// dnsJobMaxErrors is how many readings in a row may fail before giving up.
const dnsJobMaxErrors = 5

// dnsJob is the state of a creation. The API answers the record alone when it's ready at once.
type dnsJob struct {
	JobId   string `json:"job_id"`
	State   string `json:"state"`
	Message string `json:"message"`
}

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

	created_record, job, err := decodeDnsCreation(resp_body)
	if nil != err {
		return nil, err
	}

	if job.JobId == "" {
		return created_record, nil
	}

	return c.waitDnsRecord(created_record, job)
}

func decodeDnsCreation(body io.ReadCloser) (*DnsRecord, dnsJob, error) {
	defer body.Close()
	record, job := &DnsRecord{}, dnsJob{}
	content, err := io.ReadAll(body)
	if nil == err {
		err = json.Unmarshal(content, record)
	}
	if nil == err {
		err = json.Unmarshal(content, &job)
	}
	return record, job, err
}

// waitDnsRecord waits for the end of a creation.
func (c *Client) waitDnsRecord(record *DnsRecord, job dnsJob) (*DnsRecord, error) {
	id, failures := job.JobId, 0
	end := time.Now().Add(dnsJobTimeout)
	fmt.Fprintln(os.Stderr, "The DNS record is being created, please wait...")

	for time.Now().Before(end) {
		switch job.State {
		case "complete":
			return record, nil
		case "error":
			if job.Message == "" {
				job.Message = "unknown reason"
			}
			return nil, errors.New("the DNS record has not been created: " + job.Message)
		}

		time.Sleep(dnsJobInterval)
		body, err := c.httpRequest(fmt.Sprintf("/admin/dns/%s/create/%s", c.provider, id), "GET", bytes.Buffer{})
		var current dnsJob
		if nil == err {
			_, current, err = decodeDnsCreation(body)
		}
		if nil == err {
			job, failures = current, 0
			continue
		}
		if failures++; failures >= dnsJobMaxErrors {
			return nil, fmt.Errorf("the state of the creation can't be read, check the list of the records: %w", err)
		}
	}

	return nil, errors.New("the DNS record is still being created, check the list of the records later")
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
