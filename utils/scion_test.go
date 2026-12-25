package utils

import "testing"

func TestScionStorageAsked(t *testing.T) {
	full := ScionStorage{Type: "s3", Bucket: "b", AccessKey: "a", SecretKey: "s"}
	for name, c := range map[string]struct {
		storage    ScionStorage
		repository string
		sent, ok   bool
	}{
		"inherited, git":          {ScionStorage{Type: "inherited"}, "git", false, true},
		"inherited, scion":        {ScionStorage{Type: "inherited"}, "scion", false, true},
		"disk":                    {ScionStorage{Type: "disk"}, "scion", true, true},
		"disk, git":               {ScionStorage{Type: "disk"}, "git", false, false},
		"bucket":                  {full, "scion", true, true},
		"bucket, git":             {full, "git", false, false},
		"bucket without its key":  {ScionStorage{Type: "s3", Bucket: "b"}, "scion", false, false},
		"bucket without its type": {ScionStorage{Type: "inherited", Bucket: "b"}, "scion", false, false},
		"unknown type of storage": {ScionStorage{Type: "tape"}, "scion", false, false},
	} {
		got, err := c.storage.Asked(c.repository)
		if (got != nil) != c.sent || (err == nil) != c.ok {
			t.Errorf("%s: got %v %v", name, got, err)
		}
	}
}
