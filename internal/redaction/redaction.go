package redaction

import "strings"

type Policy struct{ SensitiveKeys map[string]struct{} }

func New(keys ...string) Policy {
	result := Policy{SensitiveKeys: make(map[string]struct{}, len(keys))}
	for _, key := range keys {
		result.SensitiveKeys[strings.ToLower(key)] = struct{}{}
	}
	return result
}

func (p Policy) Map(input map[string]any) map[string]any {
	result := make(map[string]any, len(input))
	for key, value := range input {
		if _, sensitive := p.SensitiveKeys[strings.ToLower(key)]; sensitive {
			result[key] = "[REDACTED]"
		} else {
			result[key] = value
		}
	}
	return result
}
