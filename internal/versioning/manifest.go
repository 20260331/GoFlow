package versioning

import (
	"encoding/json"
	"fmt"
)

type Manifest struct {
	Name        string `json:"name"`
	Version     int    `json:"version"`
	Checksum    string `json:"checksum"`
	ChainCount  int    `json:"chain_count"`
	PublishedAt string `json:"published_at,omitempty"`
}

func NewManifest(version RuleVersion, chainCount int) Manifest {
	published := ""
	if version.PublishedAt != nil {
		published = version.PublishedAt.UTC().Format("2006-01-02T15:04:05Z07:00")
	}
	return Manifest{Name: version.RuleSetName, Version: version.Version, Checksum: version.Checksum, ChainCount: chainCount, PublishedAt: published}
}

func (m Manifest) Marshal() ([]byte, error) {
	if m.Name == "" || m.Version <= 0 || m.Checksum == "" {
		return nil, fmt.Errorf("invalid rule manifest")
	}
	return json.MarshalIndent(m, "", "  ")
}

func ParseManifest(data []byte) (Manifest, error) {
	var manifest Manifest
	if err := json.Unmarshal(data, &manifest); err != nil {
		return manifest, err
	}
	if manifest.Name == "" || manifest.Version <= 0 {
		return manifest, fmt.Errorf("invalid rule manifest")
	}
	return manifest, nil
}
