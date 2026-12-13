package citizenattention

import (
	"app/services"
	"context"
	"log"
	"time"

	"go.laravel.com/db"
)

type institutionalUser struct {
	ID   int64
	Name string
}

func institutionalAllowed(ctx context.Context, id int64, o institutionalOption) (bool, error) {
	ok, e := services.HasAllPermissions(ctx, id, o.Permissions...)
	if e != nil || !ok {
		return ok, e
	}
	if o.Command == "estadisticas" || o.Command == "agenda" {
		return services.HasAnyPermission(ctx, id, "actividades.ver", "actividades.ver_todas")
	}
	return true, nil
}
func institutionalReply(ctx context.Context, id int64, command, term string) (string, error) {
	for _, o := range institutionalOptions {
		if o.Command != command {
			continue
		}
		ok, e := institutionalAllowed(ctx, id, o)
		if e != nil {
			return "", e
		}
		if !ok {
			return "Tu cuenta no tiene permiso para esta consulta. Escribe MENU.", nil
		}
		if command == "ayuda" {
			return "*Cómo consultar*\n\nESTADISTICAS HOY\nESTADISTICAS NOVIEMBRE 2026\nESTADISTICAS TRIMESTRE 3 2026\nRANGO 01/11/2026 al 30/11/2026\nDel 1 al 15 de noviembre 2026\n\nEXPEDIENTE Mario\nPATRULLA seguido del número económico\nAGENDA o METAS\n\nPuedes escribir con o sin acentos. Se admiten algunos errores de escritura. Los expedientes se abren en el sistema autenticado. Escribe MENU para volver.", nil
		}
		if command == "estadisticas" {
			switch institutionalNormalize(term) {
			case "":
				return "Elige un periodo para ver actividades, asistencias, cobertura, evidencia y comparación. También puedes escribir NOVIEMBRE 2026, TRIMESTRE 3 2026 o un rango de fechas.", nil
			case "mas periodos":
				return "Elige un periodo adicional para consultar las estadísticas.", nil
			case "trimestre manual":
				return "Escribe TRIMESTRE seguido del número (1 a 4) y año. Ejemplo: TRIMESTRE 3 2026.", nil
			case "mes", "mes manual":
				return "Escribe el mes y año, por ejemplo MES NOVIEMBRE 2026 o MES 2026-11.", nil
			case "rango":
				return "Escribe ambas fechas, por ejemplo RANGO 01/12/2026 al 10/12/2026. Se incluyen ambos días.", nil
			case "ano", "ano manual":
				return "Escribe AÑO seguido del año, por ejemplo AÑO 2025.", nil
			default:
				return institutionalStatsReply(ctx, id, term)
			}
		}
		if command != "expediente" && command != "patrulla" && command != "armamento" {
			term = ""
		}
		link := institutionalURL(o.Path, term)
		if link == "" {
			return "El acceso web institucional no está configurado. Contacta al administrador.", nil
		}

		prompt := ""
		if term == "" {
			switch command {
			case "expediente":
				prompt = "\nPara buscar por nombre, escribe EXPEDIENTE seguido del nombre."
			case "patrulla":
				prompt = "\nPara buscar por número económico, escribe PATRULLA seguido del número."
			}
		}
		return "*" + o.Label + "*" + prompt + "\n\nAbre el enlace e inicia sesión con tu cuenta institucional. Si hay varias coincidencias, selecciona el registro correcto. Si se solicita iniciar sesión, vuelve a abrir el enlace después.\n" + link + "\n\nEscribe MENU para volver a las opciones.", nil
	}
	return "Escribe MENU para consultar las opciones disponibles.", nil
}

const institutionalRoleEligibility = `EXISTS (SELECT 1 FROM role_user ru JOIN roles r ON r.id=ru.role_id WHERE ru.user_id=u.id AND r.is_active=1 AND r.name <> 'beta_tester') AND NOT EXISTS (SELECT 1 FROM role_user ru JOIN roles r ON r.id=ru.role_id WHERE ru.user_id=u.id AND r.name = 'beta_tester')`

func receiveInstitutional(ctx context.Context, m incoming, ts, now int64) (bool, error) {
	exists, e := db.SelectOne[int](ctx, `SELECT COUNT(*) FROM whatsapp_institutional_events WHERE message_id=?`, m.ID)
	if e != nil || exists > 0 {
		return exists > 0, e
	}
	phone, ok := services.NormalizeWhatsappPhone(m.From)
	if !ok {
		return false, nil
	}
	rows, e := db.Select[institutionalUser](ctx, `SELECT u.id,u.name FROM user_whatsapp_authorizations a JOIN users u ON u.id=a.user_id WHERE a.phone=? AND `+institutionalRoleEligibility, phone)
	if e != nil || len(rows) != 1 {
		return false, e
	}
	u := rows[0]
	beta, e := services.IsBetaTester(ctx, u.ID)
	if e != nil || beta {
		return false, e
	}
	ok, e = services.HasPermission(ctx, u.ID, "whatsapp.consultar")
	if e != nil || !ok {
		return false, e
	}
	if !canSend(ts, now) || !autoMenu() {
		return true, nil
	}
	text, kind, _ := incomingContent(m)
	if kind == "text" {
		opt, _ := contactPreference(false, text, kind)
		if opt {
			return true, nil
		}
	}
	command, term := institutionalIncomingCommand(m)
	var claimed bool
	var reply string
	var allowed []institutionalOption
	var statsMenu, statsViewAll bool
	e = db.Transaction(ctx, func(ctx context.Context) error {
		count, e := db.SelectOne[int](ctx, `SELECT COUNT(*) FROM citizen_messages WHERE external_id=?`, m.ID)
		if e != nil || count > 0 {
			return e
		}
		n, e := db.SelectOne[int](ctx, `SELECT COUNT(*) FROM user_whatsapp_authorizations a JOIN users u ON u.id=a.user_id WHERE a.user_id=? AND a.phone=? AND `+institutionalRoleEligibility, u.ID, phone)
		if e != nil || n != 1 {
			return e
		}
		ok, e := services.HasPermission(ctx, u.ID, "whatsapp.consultar")
		if e != nil || !ok {
			return e
		}
		result, e := db.Exec(ctx, `INSERT IGNORE INTO whatsapp_institutional_events(message_id,user_id,command) VALUES (?,?,?)`, m.ID, u.ID, command)
		if e != nil {
			return e
		}
		affected, e := result.RowsAffected()
		if e != nil || affected != 1 {
			return e
		}
		claimed = true
		if command == "menu" {
			allowed = make([]institutionalOption, 0, len(institutionalOptions))
			for _, o := range institutionalOptions {
				allowedOption, err := institutionalAllowed(ctx, u.ID, o)
				if err != nil {
					return err
				}
				if allowedOption {
					allowed = append(allowed, o)
				}
			}

		} else {
			if command == "estadisticas" {
				statsViewAll, e = services.HasPermission(ctx, u.ID, "actividades.ver_todas")
				if e != nil {
					return e
				}
			}
			reply, e = institutionalReply(ctx, u.ID, command, term)
			if command == "estadisticas" && e == nil {
				statsMenu, e = institutionalAllowed(ctx, u.ID, institutionalOptions[0])
			}
			if e != nil {
				return e
			}
		}
		_, e = db.Exec(ctx, `INSERT INTO audit_logs(user_id,actor_name,event,module,entity_type,description,created_at) VALUES (?,?,'whatsapp.consulta','whatsapp','User',?,NOW())`, u.ID, u.Name, "Solicitud institucional: "+command)
		return e
	})
	if e != nil {
		return true, e
	}
	if !claimed {
		return true, nil
	}
	n, e := db.SelectOne[int](ctx, `SELECT COUNT(*) FROM user_whatsapp_authorizations a JOIN users u ON u.id=a.user_id WHERE a.user_id=? AND a.phone=? AND `+institutionalRoleEligibility, u.ID, phone)
	if e != nil {
		return true, e
	}
	ok, e = services.HasPermission(ctx, u.ID, "whatsapp.consultar")
	if e != nil {
		return true, e
	}
	if n != 1 || !ok {
		return true, nil
	}
	beta, e = services.IsBetaTester(ctx, u.ID)
	if e != nil || beta {
		return true, e
	}
	if command != "menu" {
		for _, o := range institutionalOptions {
			if o.Command == command {
				permitted, err := institutionalAllowed(ctx, u.ID, o)
				if err != nil {
					return true, err
				}
				if !permitted {
					reply = "Tu cuenta no tiene permiso para esta consulta. Escribe MENU."
					statsMenu = false
				}
				break
			}
		}
	}
	if statsMenu {
		viewAll, err := services.HasPermission(ctx, u.ID, "actividades.ver_todas")
		if err != nil {
			return true, err
		}
		if statsViewAll != viewAll {
			reply = "Tus permisos cambiaron durante la consulta. Selecciona de nuevo el periodo."
		}
	}
	var res result
	if command == "menu" {
		current := allowed[:0]
		for _, o := range allowed {
			permitted, err := institutionalAllowed(ctx, u.ID, o)
			if err != nil {
				return true, err
			}
			if permitted {
				current = append(current, o)
			}
		}
		allowed = current
		if len(allowed) == 0 {
			res = sendText(ctx, m.From, "Tu cuenta no tiene módulos de consulta habilitados. Contacta al administrador.")
		} else {
			res = sendMessage(ctx, m.From, institutionalMenuPayload(allowed))
			log.Printf("whatsapp: institutional interactive menu v3 state=%s HTTP=%d code=%d", res.State, res.HTTPStatus, res.ErrorCode)
			if res.State == "failed" && res.HTTPStatus == 400 && (res.ErrorCode == 100 || res.ErrorCode == 131009) {
				res = sendText(ctx, m.From, "No se pudo mostrar el menú interactivo. Escribe MENU para reintentar o contacta al administrador.")
			}
		}
	} else if statsMenu {
		body := reply
		if len([]rune(reply)) > 1024 {
			res = sendText(ctx, m.From, reply)
			if res.State != "accepted" {
				_, e = db.Exec(ctx, `UPDATE whatsapp_institutional_events SET state=? WHERE message_id=?`, res.State, m.ID)
				return true, e
			}
			body = "Informe enviado. Elige otro periodo o vuelve al menú."
		}
		payload := institutionalPeriodMenu(body)
		if institutionalNormalize(term) == "mas periodos" {
			payload = institutionalExtraPeriodMenu(body)
		}
		if kind := institutionalNormalize(term); kind == "mes" || kind == "ano" {
			zone, err := time.LoadLocation("America/Mexico_City")
			if err != nil {
				return true, err
			}
			payload = institutionalCalendarMenu(body, kind, time.Now().In(zone))
		}
		res = sendMessage(ctx, m.From, payload)
		log.Printf("whatsapp: institutional periods v3 state=%s HTTP=%d code=%d", res.State, res.HTTPStatus, res.ErrorCode)
		if res.State == "failed" && res.HTTPStatus == 400 && (res.ErrorCode == 100 || res.ErrorCode == 131009) {
			res = sendText(ctx, m.From, "No se pudo mostrar la lista de periodos. Escribe ESTADISTICAS seguido del periodo o MENU para reintentar.")
		}
	} else {
		res = sendText(ctx, m.From, reply)
	}
	_, e = db.Exec(ctx, `UPDATE whatsapp_institutional_events SET state=? WHERE message_id=?`, res.State, m.ID)
	return true, e
}
