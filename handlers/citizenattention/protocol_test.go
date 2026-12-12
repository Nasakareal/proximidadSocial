package citizenattention

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"testing"
)

func TestSignature(t *testing.T) {
	b := []byte(`{"entry":[]}`)
	mac := hmac.New(sha256.New, []byte("test-secret"))
	mac.Write(b)
	s := "sha256=" + hex.EncodeToString(mac.Sum(nil))
	if !signatureOK("test-secret", s, b) || signatureOK("wrong", s, b) || signatureOK("test-secret", s, []byte("changed")) || signatureOK("", s, b) {
		t.Fatal("invalid signature verification")
	}
}
func TestWindow(t *testing.T) {
	now := int64(100000)
	if !canSend(now-86399, now) || canSend(now-86400, now) || canSend(now+1, now) || canSend(0, now) {
		t.Fatal("window boundary")
	}
}
func TestMenu(t *testing.T) {
	if menuCategory(" 2 ") != "especializada" || menuCategory("5") != "personal" || menuCategory("21") != "" {
		t.Fatal("menu classification")
	}
}
func TestStaff(t *testing.T) {
	t.Setenv("WHATSAPP_STAFF_NUMBERS", " +5214431234567, 5214431234568 ")
	if !staffNumber("5214431234567") || !staffNumber("5214431234568") || staffNumber("5214431234569") {
		t.Fatal("staff matching")
	}
}
func TestEncryption(t *testing.T) {
	t.Setenv("WHATSAPP_INBOX_KEY", base64.StdEncoding.EncodeToString(make([]byte, 32)))
	k, e := key()
	if e != nil {
		t.Fatal(e)
	}
	h := contactHash(k, "5214430000000")
	s, e := seal(k, h+":phone", "5214430000000")
	if e != nil {
		t.Fatal(e)
	}
	var phone string
	if unseal(k, h+":phone", s, &phone) != nil || phone != "5214430000000" || unseal(k, h+":message", s, &phone) == nil {
		t.Fatal("encryption context")
	}
}
func TestIncoming(t *testing.T) {
	m := incoming{ID: "wamid.test=", From: "5214430000000", Timestamp: "100000", Type: "text"}
	if _, ok := m.valid(100000); !ok {
		t.Fatal("valid payload rejected")
	}
	m.From = "wrong"
	if _, ok := m.valid(100000); ok {
		t.Fatal("invalid phone accepted")
	}
}
