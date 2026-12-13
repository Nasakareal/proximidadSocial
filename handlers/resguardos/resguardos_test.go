package resguardos

import (
	"encoding/base64"
	"strings"
	"testing"
)

func TestSpecAndScope(t *testing.T) {
	for _, kind := range []int64{1, 2} {
		s, ok := specOf(kind)
		if !ok || s.table == "" {
			t.Fatal(kind)
		}
		if (target{s, 1, 1}).where() != "a."+s.col || (target{s, 2, 1}).where() != "a.personal_id" {
			t.Fatal(kind)
		}
	}
	if _, ok := specOf(3); ok {
		t.Fatal("unsupported kind")
	}
}
func TestFormValidation(t *testing.T) {
	valid := Form{TargetID: 1, Fecha: "2026-12-12", Folio: "F-1"}
	if err := valid.validate(); err != nil {
		t.Fatal(err)
	}
	for _, f := range []Form{{TargetID: 0, Fecha: valid.Fecha}, {TargetID: 1, Fecha: "2026-02-30"}, {TargetID: 1, Fecha: valid.Fecha, Folio: strings.Repeat("x", 121)}, {TargetID: 1, Fecha: valid.Fecha, Name: "test.pdf"}, {TargetID: 1, Fecha: valid.Fecha, Name: "x.pdf", PDF: base64.StdEncoding.EncodeToString([]byte("not pdf"))}, {TargetID: 1, Fecha: valid.Fecha, Name: "../x.pdf", PDF: base64.StdEncoding.EncodeToString([]byte("%PDF-1.4\n"))}} {
		if f.validate() == nil {
			t.Fatalf("invalid form accepted: %+v", f)
		}
	}
	valid.Name = "resguardo.pdf"
	valid.PDF = base64.StdEncoding.EncodeToString([]byte("%PDF-1.4\n"))
	if e := valid.validate(); e != nil {
		t.Fatal(e)
	}
}
