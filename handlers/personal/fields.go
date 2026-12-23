package personal

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"
)

type Field struct {
	Name     string   `json:"name"`
	Label    string   `json:"label"`
	Kind     string   `json:"kind"`
	Max      int      `json:"max"`
	Required bool     `json:"required"`
	Options  []string `json:"options,omitempty"`
}
type Section struct {
	ID         int     `json:"id"`
	Name       string  `json:"name"`
	Permission string  `json:"permission"`
	Table      string  `json:"-"`
	Fields     []Field `json:"fields"`
	File       string  `json:"file,omitempty"`
}

func text(n, l string, max int) Field { return Field{n, l, "text", max, false, nil} }
func req(n, l string, max int) Field  { f := text(n, l, max); f.Required = true; return f }
func date(n, l string) Field          { return Field{n, l, "date", 10, false, nil} }
func requiredDate(n, l string) Field  { f := date(n, l); f.Required = true; return f }
func notes(n, l string) Field         { return Field{n, l, "textarea", 2000, false, nil} }
func selectField(n, l string, required bool, opts ...string) Field {
	return Field{n, l, "select", 100, required, opts}
}
func clock(n, l string) Field { return Field{n, l, "time", 5, false, nil} }

var publicFields = []Field{req("nombre", "Nombre(s)", 120), text("ap_paterno", "Apellido paterno", 100), text("ap_materno", "Apellido materno", 100), text("grado", "Grado", 100), text("puesto", "Puesto", 150), text("area", "Área interna", 150), selectField("turno", "Turno", false, "TURNO A", "TURNO B"), selectField("categoria", "Categoría", true, "OPERATIVO", "ADMINISTRATIVO", "OTRO"), selectField("estatus", "Estatus", true, "ACTIVO", "INACTIVO", "BAJA")}
var profileFields = []Field{text("numero_empleado", "Número de empleado", 50), text("numero_placa", "Número de placa", 50), date("fecha_nacimiento", "Fecha de nacimiento"), selectField("tipo_sangre", "Tipo de sangre", false, "A+", "A-", "B+", "B-", "AB+", "AB-", "O+", "O-", "DESCONOCIDO"), text("curp", "CURP", 18), text("rfc", "RFC", 13), text("numero_seguro_social", "NSS", 20), text("correo_electronico", "Correo electrónico", 150), text("cuip", "CUIP", 50), text("cup", "CUP", 50), text("adscripcion", "Adscripción (cargo o área interna)", 150), text("ultimo_grado_estudios", "Último grado de estudios", 150), selectField("alergias_estado", "Alergias", false, "SI", "NO", "DESCONOCIDO"), notes("alergias", "Descripción de alergias"), date("fecha_ingreso", "Fecha de ingreso a la institución"), date("fecha_ingreso_unidad", "Fecha de ingreso a la subdirección"), date("fecha_baja", "Fecha de baja")}
var sections = []Section{
	{1, "Asignaciones", "asignaciones", "personal_asignacions", []Field{text("comisionado_a", "Comisionado a", 150), text("ubicacion_interna", "Ubicación interna", 150), text("municipio_localidad_servicio", "Municipio / localidad de servicio", 150), notes("funciones", "Funciones"), requiredDate("fecha_asignacion", "Fecha de asignación"), date("fecha_fin", "Fecha de término"), text("folio", "Folio del oficio", 100), notes("observaciones", "Observaciones"), notes("actividades", "Actividades"), text("horario", "Horario", 150), text("tipo_contratacion", "Tipo de contratación", 100), text("dpc", "DPC", 100), text("oficina_pago", "Oficina de pago", 100)}, ""},
	{2, "Contactos", "contactos", "personal_contactos", []Field{req("telefono_personal", "Teléfono personal", 30), text("telefono_secundario", "Teléfono secundario", 30), text("correo_electronico", "Correo electrónico", 150), selectField("tipo", "Tipo", false, "CELULAR", "INSTITUCIONAL", "OTRO"), selectField("es_principal", "Principal", false, "SI", "NO"), notes("observaciones", "Observaciones")}, ""},
	{3, "Documentos", "documentos", "personal_documentos", []Field{req("tipo", "Tipo de documento", 150), text("numero", "Número / folio", 100), date("fecha_emision", "Fecha de emisión"), date("fecha_vencimiento", "Vencimiento"), text("oficio_comision_secretario", "Oficio de comisión", 100), date("fecha_oficio", "Fecha del oficio"), text("titular_firma_oficio", "Firma oficio", 150), text("oficio_asignacion", "Oficio de asignación", 100), date("fecha_asignacion", "Fecha de asignación"), text("titular_firma_asignacion", "Firma asignación", 150), notes("observaciones", "Observaciones")}, "document"},
	{4, "Domicilios", "domicilios", "personal_domicilios", []Field{req("calle", "Calle", 150), text("numero_ext", "Número exterior", 30), text("numero_int", "Número interior", 30), text("colonia", "Colonia", 150), text("municipio", "Municipio", 150), text("estado", "Estado", 100), text("cp", "Código postal", 10), notes("referencias", "Referencias"), selectField("es_actual", "Domicilio actual", false, "SI", "NO")}, ""},
	{5, "Emergencias", "emergencias", "personal_emergencias", []Field{req("nombre", "Nombre del contacto", 200), text("parentesco", "Parentesco", 100), req("telefono", "Teléfono", 30), text("telefono_2", "Teléfono alternativo", 30), notes("direccion", "Dirección"), notes("observaciones", "Observaciones")}, ""},
	{6, "Fotografías", "fotos", "personal_fotos", []Field{text("descripcion", "Descripción", 200)}, "image"},
	{7, "Incidencias", "incidencias", "personal_incidencias", []Field{selectField("tipo", "Tipo de incidencia", true, "VACACIONES", "DESCANSO", "INCAPACIDAD", "PERMISO", "COMISION", "FALTA", "OTRA"), requiredDate("fecha_inicio", "Fecha inicial"), date("fecha_fin", "Fecha final"), clock("hora_inicio", "Hora inicial"), clock("hora_fin", "Hora final"), text("folio", "Folio", 100), notes("motivo", "Motivo"), notes("observaciones", "Observaciones")}, ""},
	{8, "Licencias", "licencias", "personal_licencias", []Field{selectField("tipo", "Tipo", true, "CHOFER", "AUTOMOVILISTA", "MOTOCICLISTA", "OTRA"), req("numero", "Número", 80), date("vigencia", "Vigencia"), selectField("permanente", "Permanente", true, "SI", "NO"), notes("observaciones", "Observaciones")}, ""},
}

func sectionByID(id int64) (Section, bool) {
	for _, s := range sections {
		if int64(s.ID) == id {
			return s, true
		}
	}
	return Section{}, false
}
func contains(v string, options []string) bool {
	for _, o := range options {
		if v == o {
			return true
		}
	}
	return false
}
func cleanFields(fields []Field, input map[string]string) (map[string]string, bool) {
	out := map[string]string{}
	for _, f := range fields {
		v := strings.TrimSpace(input[f.Name])
		if !utf8.ValidString(v) || utf8.RuneCountInString(v) > f.Max || f.Required && v == "" {
			return nil, false
		}
		if v != "" {
			switch f.Kind {
			case "select":
				if !contains(v, f.Options) {
					return nil, false
				}
			case "date":
				d, e := time.Parse("2006-01-02", v)
				if e != nil || d.Year() < 1900 || d.Year() > 9998 {
					return nil, false
				}
			case "time":
				if _, e := time.Parse("15:04", v); e != nil {
					return nil, false
				}
			}
		}
		out[f.Name] = v
	}
	for k := range input {
		if _, ok := out[k]; !ok {
			return nil, false
		}
	}
	return out, true
}

var curpPattern = regexp.MustCompile(`^[A-Z0-9]{18}$`)

func validateProfile(m map[string]string) bool {
	m["curp"] = strings.ToUpper(m["curp"])
	m["numero_empleado"] = strings.ToUpper(m["numero_empleado"])
	m["rfc"] = strings.ToUpper(m["rfc"])
	return (m["curp"] == "" || curpPattern.MatchString(m["curp"])) && (m["fecha_baja"] == "" || m["fecha_ingreso"] == "" || m["fecha_baja"] >= m["fecha_ingreso"]) && (m["fecha_ingreso_unidad"] == "" || m["fecha_ingreso"] == "" || m["fecha_ingreso_unidad"] >= m["fecha_ingreso"])
}
func validateSection(s Section, m map[string]string) bool {
	switch s.ID {
	case 1:
		return m["fecha_asignacion"] != "" && (m["fecha_fin"] == "" || m["fecha_fin"] >= m["fecha_asignacion"])
	case 3:
		return m["fecha_vencimiento"] == "" || m["fecha_emision"] == "" || m["fecha_vencimiento"] >= m["fecha_emision"]
	case 7:
		return m["fecha_inicio"] != "" && (m["fecha_fin"] == "" || m["fecha_fin"] >= m["fecha_inicio"])
	case 8:
		return m["permanente"] == "SI" || m["vigencia"] != ""
	}
	return true
}
func recordKey() (string, error) {
	b := make([]byte, 16)
	_, e := rand.Read(b)
	return hex.EncodeToString(b), e
}
func digest(k []byte, domain, v string) any {
	if v == "" {
		return nil
	}
	h := hmac.New(sha256.New, k)
	h.Write([]byte("personal:" + domain + ":" + v))
	return hex.EncodeToString(h.Sum(nil))
}
