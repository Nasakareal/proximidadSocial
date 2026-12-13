package services

import (
	"strings"
)

func NormalizeWhatsappPhone(raw string) (string, bool) {
	if len(raw) > 64 {
		return "", false
	}
	s := strings.TrimSpace(raw)
	s = strings.TrimPrefix(s, "+")
	var b strings.Builder
	for _, r := range s {
		switch {
		case r >= '0' && r <= '9':
			b.WriteRune(r)
		case r == ' ' || r == '-' || r == '(' || r == ')':
		default:
			return "", false
		}
	}
	s = b.String()
	if len(s) == 10 {
		s = "52" + s
	}
	if len(s) == 13 && strings.HasPrefix(s, "521") {
		s = "52" + s[3:]
	}
	if len(s) != 12 || !strings.HasPrefix(s, "52") {
		return "", false
	}
	return s, true
}
