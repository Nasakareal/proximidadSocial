package personal

import (
	"app/services"
	"context"
	"fmt"
	"go.laravel.com/db"
	"strconv"
	"strings"
	"time"
)

type WhatsAppReport struct {
	Text                          string
	PersonID, SectionID, RecordID int64
}

func waValue(v string) string {
	v = strings.Join(strings.Fields(v), " ")
	v = strings.NewReplacer("*", "", "_", "", "~", "", "`", "").Replace(v)
	if v == "" {
		return "SIN REGISTRO"
	}
	r := []rune(v)
	if len(r) > 200 {
		return string(r[:197]) + "..."
	}
	return v
}

func WhatsAppExpediente(ctx context.Context, actor int64, term string) (WhatsAppReport, error) {
	out := WhatsAppReport{}
	ok, e := access(ctx, actor, "datos_sensibles")
	if e != nil {
		return out, e
	}
	if !ok {
		out.Text = "No tienes permiso para consultar expedientes privados."
		return out, nil
	}
	fields := strings.Fields(term)
	if len(fields) == 0 {
		out.Text = "*Expediente de personal*\nEscribe EXPEDIENTE seguido del nombre o apellidos. Ejemplo: EXPEDIENTE Mario Bautista."
		return out, nil
	}
	w := "deleted_at IS NULL"
	args := []any{}
	byID := strings.EqualFold(fields[0], "ID")
	var fileID int64
	if byID {
		if len(fields) != 2 && len(fields) != 4 {
			out.Text = "Usa EXPEDIENTE ID 123 o EXPEDIENTE ID 123 ARCHIVO 456."
			return out, nil
		}
		id, err := strconv.ParseInt(fields[1], 10, 64)
		if err != nil || id < 1 {
			out.Text = "Identificador inválido."
			return out, nil
		}
		if len(fields) == 4 {
			fileID, err = strconv.ParseInt(fields[3], 10, 64)
			if err != nil || fileID < 1 || !strings.EqualFold(fields[2], "ARCHIVO") {
				out.Text = "Usa EXPEDIENTE ID 123 ARCHIVO 456."
				return out, nil
			}
		}
		w += " AND id=?"
		args = append(args, id)
	} else {
		if len(fields) > 8 {
			out.Text = "Escribe hasta ocho palabras del nombre."
			return out, nil
		}
		for _, v := range fields {
			w += " AND LOCATE(?,CONCAT_WS(' ',nombre,ap_paterno,ap_materno))>0"
			args = append(args, v)
		}
	}
	rows, e := db.Select[Row](ctx, "SELECT "+columns+" FROM personals WHERE "+w+" ORDER BY ap_paterno,ap_materno,nombre,id LIMIT 11", args...)
	if e != nil {
		return out, e
	}
	approximate := false
	if len(rows) == 0 && !byID && len([]rune(term)) >= 4 {
		candidates, err := db.Select[Row](ctx, "SELECT "+columns+" FROM personals WHERE deleted_at IS NULL ORDER BY id LIMIT 2001")
		if err != nil {
			return out, err
		}
		if len(candidates) <= 2000 {
			for _, r := range candidates {
				if approximateName(term, r.Nombre+" "+r.ApPaterno+" "+r.ApMaterno) {
					rows = append(rows, r)
					if len(rows) == 11 {
						break
					}
				}
			}
			approximate = len(rows) > 0
		}
	}
	if len(rows) == 0 {
		out.Text = "No encontré personal con esos datos. Verifica el nombre o los apellidos."
		return out, nil
	}
	if len(rows) > 1 || approximate {
		var b strings.Builder
		b.WriteString("*Coincidencias de personal*\nSelecciona el expediente escribiendo el comando indicado:")
		for i, r := range rows {
			if i == 10 {
				b.WriteString("\nHay más coincidencias; escribe un nombre más completo.")
				break
			}
			fmt.Fprintf(&b, "\n\n%s · %s\nEXPEDIENTE ID %d", waValue(r.ApPaterno+" "+r.ApMaterno+" "+r.Nombre), waValue(r.Puesto), r.ID)
		}
		out.Text = b.String()
		return out, nil
	}
	r := rows[0]
	out.PersonID = r.ID
	if fileID > 0 {
		ok, e = access(ctx, actor, "datos_sensibles", "documentos", "archivos")
		if e != nil {
			return out, e
		}
		if !ok {
			out.Text = "No tienes permiso para descargar documentos."
			return out, nil
		}
		n, e := db.SelectOne[int](ctx, `SELECT COUNT(*) FROM personal_documentos WHERE id=? AND personal_id=? AND deleted_at IS NULL AND attachment IS NOT NULL`, fileID, r.ID)
		if e != nil {
			return out, e
		}
		if n != 1 {
			out.Text = "Documento no disponible en este expediente."
			return out, nil
		}
		out.Text = "*Documento de expediente*\n" + waValue(r.ApPaterno+" "+r.ApMaterno+" "+r.Nombre)
		out.SectionID = 3
		out.RecordID = fileID
		return out, nil
	}
	k, e := key()
	if e != nil {
		return out, e
	}
	stored, e := find(ctx, r.ID, false)
	if e != nil {
		return out, e
	}
	if stored.Archived || stored.Revision != r.Revision {
		return out, conflict
	}
	var p map[string]string
	if e = unseal(k, "profile:"+stored.RecordKey, stored.Payload, &p); e != nil {
		return out, e
	}
	var b strings.Builder
	fmt.Fprintf(&b, "*GUARDIA CIVIL MICHOACÁN*\n*PROXIMIDAD SOCIAL Y VIOLENCIA DE GÉNERO CONTRA LA MUJER*\n\n*EXPEDIENTE DE PERSONAL*\n\nNombre: %s\nEstatus: %s\nGrado / puesto: %s / %s\nCategoría: %s\nÁrea: %s\nTurno: %s", waValue(r.ApPaterno+" "+r.ApMaterno+" "+r.Nombre), waValue(r.Estatus), waValue(r.Grado), waValue(r.Puesto), waValue(r.Categoria), waValue(r.Area), waValue(r.Turno))
	for _, f := range [][2]string{{"numero_empleado", "Número de empleado"}, {"numero_placa", "Número de placa"}, {"cup", "CUP"}, {"cuip", "CUIP"}, {"adscripcion", "Adscripción"}, {"fecha_ingreso_unidad", "Ingreso a la subdirección"}} {
		fmt.Fprintf(&b, "\n%s: %s", f[1], waValue(p[f[0]]))
	}
	for _, m := range []struct{ module, table, col, label, title string }{{"patrullas", "patrulla_asignaciones", "patrulla_id", "numero_economico", "Patrullas en resguardo"}, {"armamentos", "armamento_asignaciones", "armamento_id", "matricula", "Armamento en resguardo"}} {
		allowed, err := services.ResguardoAccess(ctx, actor, m.module, false)
		if err != nil {
			return out, err
		}
		if !allowed {
			continue
		}
		rr, err := db.Select[struct{ Label string }](ctx, "SELECT b."+m.label+" AS label FROM "+m.table+" a JOIN "+m.module+" b ON b.id=a."+m.col+" WHERE a.personal_id=? AND a.fecha_devolucion IS NULL ORDER BY a.id LIMIT 11", r.ID)
		if err != nil {
			return out, err
		}
		fmt.Fprintf(&b, "\n\n*%s*", m.title)
		if len(rr) == 0 {
			b.WriteString(": SIN RESGUARDO VIGENTE")
		}
		for i, x := range rr {
			if i == 10 {
				b.WriteString("\n• Más registros disponibles en el sistema")
				break
			}
			b.WriteString("\n• " + waValue(x.Label))
		}
	}
	for _, sid := range []int64{1, 7, 3} {
		s, _ := sectionByID(sid)
		allowed, err := access(ctx, actor, "datos_sensibles", s.Permission)
		if err != nil {
			return out, err
		}
		if !allowed {
			continue
		}
		rr, err := db.Select[RecordRow](ctx, "SELECT id,record_key,payload FROM "+s.Table+" WHERE personal_id=? AND deleted_at IS NULL ORDER BY id DESC LIMIT 26", r.ID)
		if err != nil {
			return out, err
		}
		fmt.Fprintf(&b, "\n\n*%s*", s.Name)
		shown := 0
		fileAllowed := false
		if sid == 3 {
			fileAllowed, err = access(ctx, actor, "datos_sensibles", "documentos", "archivos")
			if err != nil {
				return out, err
			}
		}
		zone, err := time.LoadLocation("America/Mexico_City")
		if err != nil {
			return out, err
		}
		today := time.Now().In(zone).Format("2006-01-02")
		for i, x := range rr {
			if i == 25 {
				b.WriteString("\n• Consulta limitada a los 25 registros más recientes.")
				break
			}
			var d RecordData
			if err = unseal(k, aad(s, r.ID, x.RecordKey), x.Payload, &d); err != nil {
				return out, err
			}
			f := d.Fields
			switch sid {
			case 1:
				if f["fecha_asignacion"] > today || (f["fecha_fin"] != "" && f["fecha_fin"] < today) {
					continue
				}
				fmt.Fprintf(&b, "\n• %s | %s | desde %s", waValue(f["comisionado_a"]), waValue(f["ubicacion_interna"]), waValue(f["fecha_asignacion"]))
			case 7:
				if f["fecha_inicio"] > today || (f["fecha_fin"] != "" && f["fecha_fin"] < today) {
					continue
				}
				fmt.Fprintf(&b, "\n• %s | %s a %s", waValue(f["tipo"]), waValue(f["fecha_inicio"]), waValue(f["fecha_fin"]))
			case 3:
				fmt.Fprintf(&b, "\n• %s | Folio: %s | Fecha: %s", waValue(f["tipo"]), waValue(f["numero"]), waValue(f["fecha_emision"]))
				if fileAllowed && d.FileName != "" {
					fmt.Fprintf(&b, "\nArchivo: %s\nEXPEDIENTE ID %d ARCHIVO %d", waValue(d.FileName), r.ID, x.ID)
				}
			}
			shown++
		}
		if shown == 0 {
			b.WriteString("\nSin coincidencias entre los registros consultados.")
		}
	}
	ok, e = access(ctx, actor, "datos_sensibles", "fotos", "archivos")
	if e != nil {
		return out, e
	}
	if ok {
		rr, e := db.Select[struct{ ID int64 }](ctx, `SELECT id FROM personal_fotos WHERE personal_id=? AND deleted_at IS NULL AND attachment IS NOT NULL ORDER BY id DESC LIMIT 1`, r.ID)
		if e != nil {
			return out, e
		}
		if len(rr) > 0 {
			out.SectionID = 6
			out.RecordID = rr[0].ID
		} else {
			b.WriteString("\n\nFotografía: SIN REGISTRO")
		}
	}
	b.WriteString("\n\n*PARA CONOCIMIENTO DE LA SUPERIORIDAD.*")
	out.Text = b.String()
	return out, nil
}

func WhatsAppAttachment(ctx context.Context, actor, id, sid, rid int64) (Attachment, error) {
	var f Attachment
	s, ok := sectionByID(sid)
	if !ok || (sid != 3 && sid != 6) {
		return f, denied
	}
	ok, e := access(ctx, actor, "datos_sensibles", s.Permission, "archivos")
	if e != nil {
		return f, e
	}
	if !ok {
		return f, denied
	}
	x, e := db.SelectOne[struct{ RecordKey, Attachment string }](ctx, "SELECT a.record_key,a.attachment FROM "+s.Table+" a JOIN personals p ON p.id=a.personal_id WHERE a.id=? AND a.personal_id=? AND a.deleted_at IS NULL AND p.deleted_at IS NULL AND a.attachment IS NOT NULL", rid, id)
	if e != nil {
		return f, e
	}
	k, e := key()
	if e != nil {
		return f, e
	}
	if e = unseal(k, aad(s, id, x.RecordKey)+":file", x.Attachment, &f); e != nil {
		return f, e
	}
	_, e = validateFile(s, &f)
	return f, e
}
