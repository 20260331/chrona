package domain

import (
	"sort"
	"strings"
)

func NormalizeCapabilities(values []string) []string {
	seen := map[string]bool{}
	for _, value := range values {
		value = strings.TrimSpace(strings.ToLower(value))
		if value != "" {
			seen[value] = true
		}
	}
	out := make([]string, 0, len(seen))
	for value := range seen {
		out = append(out, value)
	}
	sort.Strings(out)
	return out
}

func Supports(worker, required []string) bool {
	have := map[string]bool{}
	for _, capability := range worker {
		have[capability] = true
	}
	for _, capability := range required {
		if !have[capability] {
			return false
		}
	}
	return true
}
