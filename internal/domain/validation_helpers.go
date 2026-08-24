package domain

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

func RequireString(field, value string, max int) error {
	value = strings.TrimSpace(value)
	if value == "" {
		return fmt.Errorf("%s is required", field)
	}
	if utf8.RuneCountInString(value) > max {
		return fmt.Errorf("%s exceeds %d characters", field, max)
	}
	return nil
}
func OptionalString(field, value string, max int) error {
	if utf8.RuneCountInString(value) > max {
		return fmt.Errorf("%s exceeds %d characters", field, max)
	}
	return nil
}
func RequireOneOf(field, value string, allowed ...string) error {
	for _, candidate := range allowed {
		if value == candidate {
			return nil
		}
	}
	return fmt.Errorf("%s has unsupported value %q", field, value)
}
func RequirePositive(field string, value int, min, max int) error {
	if value < min || value > max {
		return fmt.Errorf("%s must be between %d and %d", field, min, max)
	}
	return nil
}
func RequireNoControl(field, value string) error {
	for _, r := range value {
		if r < ' ' && r != '\n' && r != '\t' {
			return fmt.Errorf("%s contains a control character", field)
		}
	}
	return nil
}
func SafeName(value string) string {
	value = strings.TrimSpace(strings.ToLower(value))
	var builder strings.Builder
	for _, r := range value {
		if r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || r == '-' || r == '_' {
			builder.WriteRune(r)
		} else if r == ' ' || r == '.' || r == '/' {
			builder.WriteByte('-')
		}
	}
	return strings.Trim(builder.String(), "-")
}
