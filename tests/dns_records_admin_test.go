package test

import (
	"cwc/admin"
	"encoding/json"
	"testing"
)

func TestDecodeDnsRecords(t *testing.T) {
	for name, c := range map[string]struct{ body, id, ttl, data, json string }{
		"scaleway": {`{"id":"a-b","zone":"z.io","record":"www","ttl":3600,"type":"A","data":"1.2.3.4"}`, "a-b", "3600", "1.2.3.4",
			`{"id":"a-b","zone":"z.io","record":"www","ttl":3600,"type":"A","data":"1.2.3.4"}`},
		"ovh": {`{"id":5123456789,"zone":"z.io","record":"www","ttl":0,"type":"A","data":"1.2.3.4"}`, "5123456789", "0", "1.2.3.4",
			`{"id":"5123456789","zone":"z.io","record":"www","ttl":0,"type":"A","data":"1.2.3.4"}`},
		"several values": {`{"id":"z.io/A/www","zone":"z.io","record":"www.z.io","ttl":1000000,"type":"A","data":["1.2.3.4","5.6.7.8"]}`, "z.io/A/www", "1000000", "1.2.3.4\n5.6.7.8",
			`{"id":"z.io/A/www","zone":"z.io","record":"www.z.io","ttl":1000000,"type":"A","data":["1.2.3.4","5.6.7.8"]}`},
		"alias": {`{"id":"z.io/A/@","zone":"z.io","record":"z.io","ttl":"-","type":"A","data":[]}`, "z.io/A/@", "-", "",
			`{"id":"z.io/A/@","zone":"z.io","record":"z.io","ttl":"-","type":"A","data":[]}`},
		"empty": {`{"id":"i","zone":"z.io","record":"z.io","ttl":null,"type":"A","data":null}`, "i", "", "",
			`{"id":"i","zone":"z.io","record":"z.io","ttl":null,"type":"A","data":null}`},
	} {
		t.Run(name, func(t *testing.T) {
			var records []admin.DnsRecord
			if err := json.Unmarshal([]byte("["+c.body+"]"), &records); err != nil {
				t.Fatal(err)
			}
			r := records[0]
			if r.Id != c.id || r.Zone != "z.io" || r.Type != "A" || r.TtlText() != c.ttl || r.DataText() != c.data {
				t.Errorf("got %+v", r)
			}
			if b, err := json.Marshal(r); err != nil || string(b) != c.json {
				t.Errorf("%s, %v, want %s", b, err, c.json)
			}
		})
	}
}
