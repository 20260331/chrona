package domain

import (
	"fmt"
	"sort"
	"strings"
)

// LabelSet gives task labels a single, deterministic representation for API,
// persistence filters, and operational output.
type LabelSet map[string]string

func (l LabelSet) Validate() error {
	if len(l) > 32 {
		return fmt.Errorf("at most 32 labels are allowed")
	}
	for key, value := range l {
		if key == "" || len(key) > 63 || len(value) > 256 {
			return fmt.Errorf("invalid label %q", key)
		}
		for _, r := range key {
			if !(r == '-' || r == '_' || r == '.' || r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9') {
				return fmt.Errorf("invalid label key %q", key)
			}
		}
	}
	return nil
}

func (l LabelSet) Match(filter string) bool {
	key, value, ok := strings.Cut(filter, "=")
	if !ok {
		return false
	}
	return l[key] == value
}

func (l LabelSet) Sorted() []string {
	items := make([]string, 0, len(l))
	for key, value := range l {
		items = append(items, key+"="+value)
	}
	sort.Strings(items)
	return items
}

func MergeLabels(base, override map[string]string) map[string]string {
	out := make(map[string]string, len(base)+len(override))
	for key, value := range base {
		out[key] = value
	}
	for key, value := range override {
		out[key] = value
	}
	return out
}
