package armamentos

import "testing"

func TestFormValidation(t *testing.T) {
	f := Form{Tipo: "arma larga", Matricula: " 000a "}
	if e := f.validate(); e != nil || f.Matricula != "000A" || len(f.args()) != 9 {
		t.Fatal(f, e)
	}
	for _, v := range []Form{{Tipo: "ARMA CORTA"}, {Tipo: "INVALIDO", Matricula: "X"}, {Tipo: "ARMA CORTA", Matricula: "X", CartuchosCantidad: -1}} {
		if v.validate() == nil {
			t.Fatal(v)
		}
	}
}
