package utils

import (
	"errors"
	"fmt"
)

// ScionStorage is where the scion repository of a new project is kept.
type ScionStorage struct {
	Type      string `json:"type"`
	Endpoint  string `json:"endpoint,omitempty"`
	Region    string `json:"region,omitempty"`
	Bucket    string `json:"bucket,omitempty"`
	Folder    string `json:"folder,omitempty"`
	PathStyle string `json:"path_style,omitempty"`
	AccessKey string `json:"access_key,omitempty"`
	SecretKey string `json:"secret_key,omitempty"`
}

// Asked is what to send to the API: nil when the storage is inherited, so that an older API works too.
func (s ScionStorage) Asked(repository_type string) (*ScionStorage, error) {
	kind := s.Type
	s.Type = ""
	bucket := s != ScionStorage{}
	s.Type = kind
	switch {
	case kind != "inherited" && kind != "disk" && kind != "s3":
		return nil, fmt.Errorf("the storage must be inherited, disk or s3, not %q", kind)
	case bucket && kind != "s3":
		return nil, errors.New("the --s3-* flags need --storage s3")
	case kind == "inherited":
		return nil, nil
	case repository_type != "scion":
		return nil, errors.New("only a scion repository has a storage to choose: add --repository-type scion")
	case kind == "s3" && (IsBlank(s.Bucket) || IsBlank(s.AccessKey) || IsBlank(s.SecretKey)):
		return nil, errors.New("--storage s3 needs --s3-bucket, --s3-access-key and --s3-secret-key")
	}
	return &s, nil
}
