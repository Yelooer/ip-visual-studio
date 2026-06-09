package sqlite2mysql

import (
	"encoding/json"
	"strings"
)

func NormalizeUUID(raw string) string {
	return strings.ReplaceAll(strings.TrimSpace(raw), "-", "")
}

func NormalizeJSON(raw string, fallback string) string {
	candidate := strings.TrimSpace(raw)
	if candidate == "" {
		return fallback
	}
	if json.Valid([]byte(candidate)) {
		return candidate
	}
	return fallback
}
