package personal

import (
	"bytes"
	"encoding/base64"
	"image"
	"image/png"
	"strings"
	"testing"
)

func TestFields(t *testing.T) {
	good := map[string]string{"nombre": "  Persona de prueba ", "categoria": "OPERATIVO", "estatus": "ACTIVO"}
	v, ok := cleanFields(publicFields, good)
	if !ok || v["nombre"] != "Persona de prueba" {
		t.Fatal("valid profile rejected")
	}
	good["unidad_id"] = "1"
	if _, ok = cleanFields(publicFields, good); ok {
		t.Fatal("unexpected organizational field accepted")
	}
	delete(good, "unidad_id")
	good["estatus"] = "INVALIDO"
	if _, ok = cleanFields(publicFields, good); ok {
		t.Fatal("invalid status accepted")
	}
}
func TestDatesAndLicenses(t *testing.T) {
	s, _ := sectionByID(7)
	if validateSection(s, map[string]string{"fecha_inicio": "2026-12-12", "fecha_fin": "2026-12-01"}) {
		t.Fatal("reverse dates")
	}
	s, _ = sectionByID(8)
	if validateSection(s, map[string]string{"permanente": "NO"}) {
		t.Fatal("expiry missing")
	}
	if !validateSection(s, map[string]string{"permanente": "SI"}) {
		t.Fatal("permanent license rejected")
	}
	if _, ok := cleanFields(profileFields, map[string]string{"fecha_nacimiento": "2026-02-30"}); ok {
		t.Fatal("invalid date accepted")
	}
}
func TestProfile(t *testing.T) {
	m := map[string]string{"curp": "abc", "fecha_ingreso": "2020-01-01"}
	if validateProfile(m) {
		t.Fatal("short CURP")
	}
	m["curp"] = ""
	m["fecha_baja"] = "2019-12-31"
	if validateProfile(m) {
		t.Fatal("invalid departure")
	}
	m["fecha_baja"] = "2026-12-01"
	if !validateProfile(m) {
		t.Fatal("valid profile rejected")
	}
}
func TestEncryption(t *testing.T) {
	k := bytes.Repeat([]byte{7}, 32)
	data := map[string]string{"secret": "confidential test"}
	p, e := seal(k, "record:1", data)
	if e != nil || strings.Contains(p, data["secret"]) {
		t.Fatal("encryption failed")
	}
	var out map[string]string
	if e = unseal(k, "record:1", p, &out); e != nil || out["secret"] != data["secret"] {
		t.Fatal("roundtrip failed")
	}
	if e = unseal(k, "record:2", p, &out); e == nil {
		t.Fatal("cross-record ciphertext accepted")
	}
	if e = unseal(bytes.Repeat([]byte{8}, 32), "record:1", p, &out); e == nil {
		t.Fatal("wrong key accepted")
	}
}
func TestHashes(t *testing.T) {
	k := bytes.Repeat([]byte{1}, 32)
	if digest(k, "employee", "") != nil {
		t.Fatal("empty must be null")
	}
	if digest(k, "employee", "123") != digest(k, "employee", "123") || digest(k, "employee", "123") == digest(k, "curp", "123") {
		t.Fatal("bad hash domain")
	}
}
func TestFile(t *testing.T) {
	var b bytes.Buffer
	if e := png.Encode(&b, image.NewRGBA(image.Rect(0, 0, 2, 2))); e != nil {
		t.Fatal(e)
	}
	s, _ := sectionByID(6)
	f := Attachment{Name: "prueba.png", Mime: "text/html", Data: base64.StdEncoding.EncodeToString(b.Bytes())}
	if n, e := validateFile(s, &f); e != nil || n != b.Len() || f.Mime != "image/png" {
		t.Fatal("image validation failed")
	}
	f.Name = "../prueba.png"
	if _, e := validateFile(s, &f); e == nil {
		t.Fatal("path accepted")
	}
	f.Name = "prueba.pdf"
	f.Data = base64.StdEncoding.EncodeToString([]byte("%PDF-1.7\n"))
	if _, e := validateFile(s, &f); e == nil {
		t.Fatal("PDF accepted as photo")
	}
	f.Name = "prueba.html"
	f.Data = base64.StdEncoding.EncodeToString([]byte("<html><script></script></html>"))
	s, _ = sectionByID(3)
	if _, e := validateFile(s, &f); e == nil {
		t.Fatal("HTML accepted")
	}
}
