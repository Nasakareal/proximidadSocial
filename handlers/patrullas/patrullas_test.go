package patrullas

import (
	"encoding/base64"
	"strings"
	"testing"
)

func TestFormValidation(t *testing.T) {
	f := Form{NumeroEconomico: " 0031 ", Tipo: "sedan", Placas: "abc123", Modelo: 2026}
	if err := f.validate(); err != nil {
		t.Fatal(err)
	}
	if f.NumeroEconomico != "0031" || f.Tipo != "SEDAN" || f.Placas != "ABC123" {
		t.Fatal(f)
	}
	if len(f.args()) != 12 {
		t.Fatal("incorrect query arguments")
	}
	for _, v := range []Form{{NumeroEconomico: "1", Tipo: "OTRO"}, {Tipo: "SEDAN"}, {NumeroEconomico: "1", Tipo: "SEDAN", Modelo: 1000}, {NumeroEconomico: strings.Repeat("a", 33), Tipo: "SEDAN"}} {
		if v.validate() == nil {
			t.Fatal("accepted invalid form")
		}
	}
}
func TestAttachmentValidation(t *testing.T) {
	pdf := base64.StdEncoding.EncodeToString([]byte("%PDF-1.7\n"))
	f := Attachment{Kind: "resguardo", Name: "resguardo.pdf", Data: pdf}
	if err := f.validate(); err != nil || f.Mime != "application/pdf" {
		t.Fatal(err, f.Mime)
	}
	for _, v := range []Attachment{{Kind: "foto", Name: "a.pdf", Data: pdf}, {Kind: "resguardo", Name: "../a.pdf", Data: pdf}, {Kind: "galeria", Name: "a.png", Data: "bad"}, {Kind: "resguardo", Name: "a.pdf", Data: strings.Repeat("a", base64.StdEncoding.EncodedLen(maxFile)+1)}} {
		if v.validate() == nil {
			t.Fatal("accepted invalid attachment")
		}
	}
}
