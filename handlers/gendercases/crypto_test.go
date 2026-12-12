package gendercases

import (
	"bytes"
	"encoding/base64"
	"strings"
	"testing"
)

func TestRoundTrip(t *testing.T) {
	k := bytes.Repeat([]byte{7}, 32)
	v := map[string]string{"name": "Datos ficticios ñáé", "contact": "5550000000"}
	a, e := seal(k, "VG-TEST", v)
	if e != nil {
		t.Fatal(e)
	}
	b, e := seal(k, "VG-TEST", v)
	if e != nil || a == b {
		t.Fatal("nonce reuse or error")
	}
	if strings.Contains(a, v["name"]) || strings.Contains(a, v["contact"]) {
		t.Fatal("plaintext leaked")
	}
	var out map[string]string
	if e = unseal(k, "VG-TEST", a, &out); e != nil || out["name"] != v["name"] || out["contact"] != v["contact"] {
		t.Fatal("roundtrip failed")
	}
}
func TestRejectTamper(t *testing.T) {
	k := bytes.Repeat([]byte{7}, 32)
	a, e := seal(k, "VG-TEST", "test")
	if e != nil {
		t.Fatal(e)
	}
	var out string
	for _, tc := range []struct {
		k      []byte
		aad, s string
	}{{k, "VG-OTHER", a}, {bytes.Repeat([]byte{8}, 32), "VG-TEST", a}, {k, "VG-TEST", "v1:AA=="}, {k, "VG-TEST", "plain"}} {
		if unseal(tc.k, tc.aad, tc.s, &out) == nil {
			t.Fatal("accepted invalid ciphertext")
		}
	}
	raw, _ := base64.StdEncoding.DecodeString(a[3:])
	raw[len(raw)-1] ^= 1
	if unseal(k, "VG-TEST", "v1:"+base64.StdEncoding.EncodeToString(raw), &out) == nil {
		t.Fatal("accepted modified bytes")
	}
}
func TestKeyConfiguration(t *testing.T) {
	t.Setenv("GENDER_CASES_KEY", "")
	if _, e := key(); e == nil {
		t.Fatal("empty key accepted")
	}
	t.Setenv("GENDER_CASES_KEY", base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{3}, 31)))
	if _, e := key(); e == nil {
		t.Fatal("short key accepted")
	}
	t.Setenv("GENDER_CASES_KEY", base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{3}, 32)))
	if k, e := key(); e != nil || len(k) != 32 {
		t.Fatal("valid key rejected")
	}
}
