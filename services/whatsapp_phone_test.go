package services

import "testing"

func TestNormalizeWhatsappPhone(t *testing.T) {
	for _, v := range []string{"4430000000", "+52 443-000-0000", "5214430000000"} {
		s, ok := NormalizeWhatsappPhone(v)
		if !ok || s != "524430000000" {
			t.Fatal(v, s, ok)
		}
	}
	for _, v := range []string{"", "123", "+1 212 555 0000", "4430000000abc", "++524430000000"} {
		if _, ok := NormalizeWhatsappPhone(v); ok {
			t.Fatal(v)
		}
	}
}
