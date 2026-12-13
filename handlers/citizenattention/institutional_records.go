package citizenattention

import (
	"app/handlers/personal"
	"app/services"
	"context"
	"fmt"
	"go.laravel.com/db"
	"strconv"
	"strings"
	"time"
)

func recordValue(s string) string {
	s = strings.Join(strings.Fields(s), " ")
	s = strings.NewReplacer("*", "", "_", "", "~", "", "`", "").Replace(s)
	if s == "" {
		return "SIN REGISTRO"
	}
	r := []rune(s)
	if len(r) > 200 {
		return string(r[:197]) + "..."
	}
	return s
}

type inventoryCount struct{ Total, Active int64 }

func institutionalInventory(ctx context.Context, actor int64, command, term string) (string, error) {
	vehicle := command == "patrulla"
	table, label, active, heading := "armamentos", "matricula", "estatus='ACTIVO'", "ARMAMENTO"
	if vehicle {
		table, label, active, heading = "patrullas", "numero_economico", "activa=1", "PATRULLAS"
	}
	where := "1=1"
	if !vehicle {
		where = "deleted_at IS NULL"
	}
	if term == "" {
		n, e := db.SelectOne[inventoryCount](ctx, "SELECT COUNT(*) AS total,COALESCE(SUM("+active+"),0) AS active FROM "+table+" WHERE "+where)
		if e != nil {
			return "", e
		}
		rows, e := db.Select[struct{ Label string }](ctx, "SELECT "+label+" AS label FROM "+table+" WHERE "+where+" ORDER BY "+label+",id LIMIT 10")
		if e != nil {
			return "", e
		}
		var b strings.Builder
		fmt.Fprintf(&b, "*INVENTARIO DE %s*\nTotal: %d\nActivos: %d\nNo activos: %d", heading, n.Total, n.Active, n.Total-n.Active)
		if len(rows) > 0 {
			b.WriteString("\n\nPrimeros registros:")
			for _, r := range rows {
				fmt.Fprintf(&b, "\n• %s %s", strings.ToUpper(command), recordValue(r.Label))
			}
		}
		if n.Total > int64(len(rows)) {
			b.WriteString("\nEscribe el identificador exacto para consultar cualquier otro registro.")
		}
		return b.String(), nil
	}
	var b strings.Builder
	if vehicle && strings.HasSuffix(strings.ToUpper(term), " RESGUARDO") {
		ident := strings.TrimSpace(term[:len(term)-len(" RESGUARDO")])
		ok, e := services.HasPermission(ctx, actor, "patrullas.archivos")
		if e != nil {
			return "", e
		}
		if !ok {
			return "No tienes permiso para consultar archivos de patrullas.", nil
		}
		n, e := db.SelectOne[int](ctx, `SELECT COUNT(*) FROM patrullas WHERE (numero_economico=? OR placas=?) AND resguardo_pdf IS NOT NULL`, ident, ident)
		if e != nil {
			return "", e
		}
		if n != 1 {
			return "No encontré un documento de resguardo para ese identificador.", nil
		}
		return "*DOCUMENTO DE RESGUARDO VEHICULAR*\nPatrulla: " + recordValue(ident), nil
	}
	if vehicle {
		rows, e := db.Select[struct {
			ID                                                                                       int64
			NumeroEconomico, Tipo, Marca, Linea, Placas, Serie, Color, NoMotor, Turno, Observaciones string
			Modelo                                                                                   int
			Activa                                                                                   bool
			HasFoto, HasResguardo                                                                    bool
		}](ctx, `SELECT id,numero_economico,tipo,marca,linea,COALESCE(modelo,0) AS modelo,COALESCE(placas,'') AS placas,COALESCE(serie,'') AS serie,color,no_motor,turno,observaciones,activa,(foto IS NOT NULL) AS has_foto,(resguardo_pdf IS NOT NULL) AS has_resguardo FROM patrullas WHERE numero_economico=? OR placas=? LIMIT 2`, term, term)
		if e != nil {
			return "", e
		}
		if len(rows) == 0 {
			return "No encontré esa patrulla. Escribe el número económico o las placas exactas.", nil
		}
		if len(rows) > 1 {
			return "El identificador tiene varias coincidencias. Escribe el número económico exacto.", nil
		}
		r := rows[0]
		status := "INACTIVA"
		if r.Activa {
			status = "ACTIVA"
		}
		model := "SIN REGISTRO"
		if r.Modelo > 0 {
			model = strconv.Itoa(r.Modelo)
		}
		fmt.Fprintf(&b, "*FICHA DE PATRULLA*\n\nNúmero económico: %s\nEstatus: %s\nTipo: %s\nMarca / línea: %s / %s\nModelo: %s\nPlacas: %s\nSerie: %s\nColor: %s\nMotor: %s\nTurno: %s\nObservaciones: %s", recordValue(r.NumeroEconomico), status, recordValue(r.Tipo), recordValue(r.Marca), recordValue(r.Linea), model, recordValue(r.Placas), recordValue(r.Serie), recordValue(r.Color), recordValue(r.NoMotor), recordValue(r.Turno), recordValue(r.Observaciones))
		if e = appendInventoryResguardo(ctx, &b, actor, table, "patrulla_asignaciones", "patrulla_id", r.ID); e != nil {
			return "", e
		}
		ok, e := services.HasPermission(ctx, actor, "patrullas.archivos")
		if e != nil {
			return "", e
		}
		if ok {
			fmt.Fprintf(&b, "\nFotografía registrada: %s\nDocumento de resguardo registrado: %s", yesNo(r.HasFoto), yesNo(r.HasResguardo))
			if r.HasResguardo {
				fmt.Fprintf(&b, "\nPara recibir el PDF: PATRULLA %s RESGUARDO", recordValue(r.NumeroEconomico))
			}
		}
	} else {
		rows, e := db.Select[struct {
			ID                                                                     int64
			Tipo, Clase, Marca, Modelo, Matricula, Calibre, Estatus, Observaciones string
			CargadoresCantidad, CartuchosCantidad                                  int
		}](ctx, `SELECT id,tipo,clase,marca,modelo,matricula,calibre,estatus,observaciones,cargadores_cantidad,cartuchos_cantidad FROM armamentos WHERE deleted_at IS NULL AND matricula=? LIMIT 2`, term)
		if e != nil {
			return "", e
		}
		if len(rows) == 0 {
			return "No encontré armamento con esa matrícula. Verifica el identificador exacto.", nil
		}
		if len(rows) > 1 {
			return "Hay varias coincidencias. Verifica la matrícula.", nil
		}
		r := rows[0]
		fmt.Fprintf(&b, "*FICHA ADMINISTRATIVA DE ARMAMENTO*\n\nMatrícula: %s\nEstatus: %s\nTipo / clase: %s / %s\nMarca / modelo: %s / %s\nCalibre: %s\nCargadores: %d\nCartuchos: %d\nObservaciones: %s", recordValue(r.Matricula), recordValue(r.Estatus), recordValue(r.Tipo), recordValue(r.Clase), recordValue(r.Marca), recordValue(r.Modelo), recordValue(r.Calibre), r.CargadoresCantidad, r.CartuchosCantidad, recordValue(r.Observaciones))
		if e = appendInventoryResguardo(ctx, &b, actor, table, "armamento_asignaciones", "armamento_id", r.ID); e != nil {
			return "", e
		}
	}
	b.WriteString("\n\n*PARA CONOCIMIENTO DE LA SUPERIORIDAD.*")
	return b.String(), nil
}
func yesNo(v bool) string {
	if v {
		return "SÍ"
	}
	return "NO"
}
func appendInventoryResguardo(ctx context.Context, b *strings.Builder, actor int64, module, table, col string, id int64) error {
	ok, e := services.ResguardoAccess(ctx, actor, module, false)
	if e != nil || !ok {
		return e
	}
	rows, e := db.Select[struct{ Nombre, Fecha, Folio string }](ctx, "SELECT nombre_resguardante AS nombre,DATE_FORMAT(fecha_asignacion,'%Y-%m-%d') AS fecha,folio FROM "+table+" WHERE "+col+"=? AND fecha_devolucion IS NULL LIMIT 1", id)
	if e != nil {
		return e
	}
	if len(rows) == 0 {
		b.WriteString("\n\nResguardo: SIN ASIGNACIÓN VIGENTE")
	} else {
		r := rows[0]
		fmt.Fprintf(b, "\n\n*Resguardo vigente*\nResponsable: %s\nFecha: %s\nFolio: %s", recordValue(r.Nombre), recordValue(r.Fecha), recordValue(r.Folio))
	}
	return nil
}

func institutionalAgenda(ctx context.Context, actor int64, term string) (string, error) {
	zone, e := time.LoadLocation("America/Mexico_City")
	if e != nil {
		return "", e
	}
	now := time.Now().In(zone)
	if term == "" {
		term = "proximos 7 dias"
	}
	if institutionalNormalize(term) == "semana" || institutionalNormalize(term) == "semana actual" {
		term = "esta semana"
	}
	p, e := parseInstitutionalPeriodMode(term, now, true)
	if e != nil || p.All {
		return "Escribe AGENDA HOY, AGENDA SEMANA o AGENDA RANGO 01/12/2026 al 10/12/2026.", nil
	}
	all, e := services.HasPermission(ctx, actor, "actividades.ver_todas")
	if e != nil {
		return "", e
	}
	q := ` FROM activities a JOIN activity_types t ON t.id=a.activity_type_id WHERE a.deleted_at IS NULL AND a.is_test=0 AND (? OR a.user_id=?) AND (a.scheduled_at IS NOT NULL OR a.status<>'realizada') AND COALESCE(a.scheduled_at,a.activity_at)>=? AND COALESCE(a.scheduled_at,a.activity_at)<?`
	args := []any{all, actor, p.From.UTC().Format("2006-01-02 15:04:05"), p.To.AddDate(0, 0, 1).UTC().Format("2006-01-02 15:04:05")}
	n, e := db.SelectOne[int](ctx, "SELECT COUNT(*)"+q, args...)
	if e != nil {
		return "", e
	}
	rows, e := db.Select[struct{ Fecha, Tipo, Municipio, Lugar, Estatus string }](ctx, `SELECT DATE_FORMAT(COALESCE(a.scheduled_at,a.activity_at),'%Y-%m-%dT%H:%i:%sZ') AS fecha,t.name AS tipo,a.municipality AS municipio,COALESCE(a.place,'') AS lugar,a.status AS estatus`+q+` ORDER BY COALESCE(a.scheduled_at,a.activity_at),a.id LIMIT 15`, args...)
	if e != nil {
		return "", e
	}
	var b strings.Builder
	scope := "Mis actividades"
	if all {
		scope = "Actividades institucionales"
	}
	fmt.Fprintf(&b, "*AGENDA DE ACTIVIDADES*\n%s\nPeriodo: %s\nTotal: %d", scope, p.label(), n)
	for _, r := range rows {
		d, e := time.Parse(time.RFC3339, r.Fecha)
		if e != nil {
			return "", e
		}
		fmt.Fprintf(&b, "\n\n%s | %s\n%s · %s\nEstatus: %s", d.In(zone).Format("02/01/2006 15:04"), recordValue(r.Tipo), recordValue(r.Municipio), recordValue(r.Lugar), recordValue(r.Estatus))
	}
	if n > len(rows) {
		b.WriteString("\n\nSe muestran las primeras 15 actividades. Consulta un rango más corto.")
	}
	return b.String(), nil
}

func institutionalGoals(ctx context.Context, term string) (string, error) {
	zone, e := time.LoadLocation("America/Mexico_City")
	if e != nil {
		return "", e
	}
	year := time.Now().In(zone).Year()
	if term != "" {
		v := strings.TrimSpace(strings.TrimPrefix(institutionalNormalize(term), "ano "))
		year, e = strconv.Atoi(v)
		if e != nil || year < 1900 || year > 9998 {
			return "Escribe METAS o METAS 2026.", nil
		}
	}
	rows, e := db.Select[struct {
		Title, Metric, StartDate, EndDate, Municipality string
		Target, Actual                                  int64
	}](ctx, `SELECT g.title,g.metric,g.target,DATE_FORMAT(g.start_date,'%Y-%m-%d') AS start_date,DATE_FORMAT(g.end_date,'%Y-%m-%d') AS end_date,g.municipality,(SELECT CASE g.metric WHEN 'activities' THEN COUNT(*) WHEN 'attendees' THEN COALESCE(SUM(a.attendees),0) WHEN 'children' THEN COALESCE(SUM(a.children),0) WHEN 'students' THEN COALESCE(SUM(a.students),0) WHEN 'municipalities' THEN COUNT(DISTINCT a.municipality) ELSE 0 END FROM activities a WHERE a.deleted_at IS NULL AND a.is_test=0 AND a.status='realizada' AND a.activity_at>=g.start_utc AND a.activity_at<g.end_utc AND a.activity_at<=UTC_TIMESTAMP(6) AND (g.municipality='' OR a.municipality=g.municipality) AND (g.sector_id IS NULL OR a.sector_id=g.sector_id) AND (g.activity_type_id IS NULL OR a.activity_type_id=g.activity_type_id)) AS actual FROM poa_goals g WHERE g.archived_at IS NULL AND g.start_date<=? AND g.end_date>=? ORDER BY g.end_date,g.id DESC LIMIT 26`, fmt.Sprintf("%04d-12-31", year), fmt.Sprintf("%04d-01-01", year))
	if e != nil {
		return "", e
	}
	metrics := map[string]string{"activities": "Actividades", "attendees": "Asistencias", "children": "Niños", "students": "Alumnos", "municipalities": "Municipios"}
	var b strings.Builder
	fmt.Fprintf(&b, "*METAS POA %d*", year)
	if len(rows) == 0 {
		b.WriteString("\nNo hay metas sin archivar para ese año.")
	}
	for i, r := range rows {
		if i == 25 {
			b.WriteString("\n\nSe muestran las primeras 25 metas.")
			break
		}
		pct := 0.0
		if r.Target > 0 {
			pct = 100 * float64(r.Actual) / float64(r.Target)
		}
		fmt.Fprintf(&b, "\n\n*%s*\n%s: %d / %d (%.1f%%)\nPeriodo: %s a %s", recordValue(r.Title), metrics[r.Metric], r.Actual, r.Target, pct, r.StartDate, r.EndDate)
		if r.Municipality != "" {
			b.WriteString("\nMunicipio: " + recordValue(r.Municipality))
		}
	}
	return b.String(), nil
}

func institutionalVehicleAttachment(ctx context.Context, actor int64, term string) (personal.Attachment, bool, error) {
	var f personal.Attachment
	if term == "" {
		return f, false, nil
	}
	ok, e := services.HasAllPermissions(ctx, actor, "configuracion.ver", "patrullas.ver", "patrullas.archivos")
	if e != nil || !ok {
		return f, false, e
	}
	pdf := strings.HasSuffix(strings.ToUpper(term), " RESGUARDO")
	if pdf {
		term = strings.TrimSpace(term[:len(term)-len(" RESGUARDO")])
	}
	q := `SELECT 'patrulla' AS name,foto_mime AS mime,foto AS data FROM patrullas WHERE (numero_economico=? OR placas=?) AND foto IS NOT NULL LIMIT 2`
	if pdf {
		q = `SELECT COALESCE(resguardo_archivo,'resguardo.pdf') AS name,'application/pdf' AS mime,resguardo_pdf AS data FROM patrullas WHERE (numero_economico=? OR placas=?) AND resguardo_pdf IS NOT NULL LIMIT 2`
	}
	n, e := db.SelectOne[int](ctx, `SELECT COUNT(*) FROM patrullas WHERE numero_economico=? OR placas=?`, term, term)
	if e != nil || n != 1 {
		return f, false, e
	}
	rows, e := db.Select[personal.Attachment](ctx, q, term, term)
	if e != nil || len(rows) != 1 {
		return f, false, e
	}
	return rows[0], true, nil
}
