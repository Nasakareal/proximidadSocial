package citizenattention

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"os"
	"strings"
)

func key() ([]byte, error) {
	b, e := base64.StdEncoding.DecodeString(strings.TrimSpace(os.Getenv("WHATSAPP_INBOX_KEY")))
	if e != nil || len(b) != 32 {
		return nil, errors.New("confidential storage unavailable")
	}
	return b, nil
}
func seal(k []byte, aad string, data any) (string, error) {
	b, e := json.Marshal(data)
	if e != nil {
		return "", e
	}
	block, e := aes.NewCipher(k)
	if e != nil {
		return "", e
	}
	g, e := cipher.NewGCM(block)
	if e != nil {
		return "", e
	}
	n := make([]byte, g.NonceSize())
	if _, e = io.ReadFull(rand.Reader, n); e != nil {
		return "", e
	}
	return "v1:" + base64.StdEncoding.EncodeToString(g.Seal(n, n, b, []byte(aad))), nil
}
func unseal(k []byte, aad, s string, out any) error {
	if !strings.HasPrefix(s, "v1:") {
		return errors.New("invalid ciphertext")
	}
	b, e := base64.StdEncoding.DecodeString(s[3:])
	if e != nil {
		return e
	}
	block, e := aes.NewCipher(k)
	if e != nil {
		return e
	}
	g, e := cipher.NewGCM(block)
	if e != nil {
		return e
	}
	if len(b) < g.NonceSize()+g.Overhead() {
		return errors.New("invalid ciphertext")
	}
	p, e := g.Open(nil, b[:g.NonceSize()], b[g.NonceSize():], []byte(aad))
	if e != nil {
		return e
	}
	return json.Unmarshal(p, out)
}
