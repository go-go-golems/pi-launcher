package profile

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

// ParseProfile reads a local YAML profile file using strict field validation.
func ParseProfile(path string) (*Profile, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open profile %q: %w", path, err)
	}
	defer func() { _ = f.Close() }()

	decoder := yaml.NewDecoder(f)
	decoder.KnownFields(true)

	var p Profile
	if err := decoder.Decode(&p); err != nil {
		return nil, fmt.Errorf("parse profile %q: %w", path, err)
	}

	return &p, nil
}
