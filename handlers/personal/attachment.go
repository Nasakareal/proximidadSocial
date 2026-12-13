package personal

import (
	"bytes"
	"encoding/base64"
	"errors"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"net/http"
	"path/filepath"
	"strings"
	"unicode/utf8"
)

var invalid = errors.New("invalid")

const maxFile = 2 << 20

type Attachment struct {
	Name string `json:"name"`
	Mime string `json:"mime"`
	Data string `json:"data"`
}

func validateFile(s Section, f *Attachment) (int, error) {
	if f == nil {
		return 0, nil
	}
	if s.File == "" || len(f.Data) > base64.StdEncoding.EncodedLen(maxFile) || !utf8.ValidString(f.Name) || len(f.Name) > 240 || f.Name == "" || strings.ContainsAny(f.Name, "/\\\r\n\x00") || filepath.Base(f.Name) != f.Name {
		return 0, invalid
	}
	b, e := base64.StdEncoding.DecodeString(f.Data)
	if e != nil || len(b) < 1 || len(b) > maxFile {
		return 0, invalid
	}
	mime := http.DetectContentType(b)
	if mime == "image/jpeg" || mime == "image/png" {
		cfg, _, e := image.DecodeConfig(bytes.NewReader(b))
		if e != nil || cfg.Width < 1 || cfg.Height < 1 || cfg.Width > 5000 || cfg.Height > 5000 {
			return 0, invalid
		}
	} else if mime != "application/pdf" || s.File != "document" || !bytes.HasPrefix(b, []byte("%PDF-")) {
		return 0, invalid
	}
	f.Mime = mime
	return len(b), nil
}
