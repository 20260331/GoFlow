package versioning

import (
	"bytes"
	"fmt"
	"strings"
)

func ValidateName(name string) error {
	name = strings.TrimSpace(name)
	if name == "" {
		return fmt.Errorf("%w: empty rule name", ErrRuleSetNotFound)
	}
	for _, char := range name {
		if !(char == '-' || char == '_' || char == '.' || char >= 'a' && char <= 'z' || char >= 'A' && char <= 'Z' || char >= '0' && char <= '9') {
			return fmt.Errorf("invalid rule name %q", name)
		}
	}
	return nil
}

func Changed(previous, current []byte) bool { return !bytes.Equal(previous, current) }

func Summarize(version RuleVersion) string {
	return fmt.Sprintf("%s v%d %s (%s)", version.RuleSetName, version.Version, version.Status, version.Checksum[:min(len(version.Checksum), 12)])
}

func min(left, right int) int {
	if left < right {
		return left
	}
	return right
}
