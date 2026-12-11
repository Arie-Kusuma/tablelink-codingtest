package shared

import "strings"

func CensorString(s string) string {
	if len(s) <= 8 {
		return s
	}
	maxCensor := len(s) * 40 / 100
	if maxCensor > 8 {
		maxCensor = 8
	}
	if maxCensor <= 0 {
		return s
	}
	censoredPart := s[:len(s)-maxCensor] + strings.Repeat("*", maxCensor)
	return censoredPart
}
