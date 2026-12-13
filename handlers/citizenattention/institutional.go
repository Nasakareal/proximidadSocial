package citizenattention

import (
	"app/services"
	"context"
	"fmt"
	"log"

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
		if command != "expediente" && command != "patrulla" && command != "armamento" {
			term = ""
		}
		link := institutionalURL(o.Path, term)
		if link == "" {
			return "El acceso web institucional no está configurado. Contacta al administrador.", nil
		}
		if command == "estadisticas" {
			all, e := services.HasPermission(ctx, id, "actividades.ver_todas")
			if e != nil {
				return "", e
			}
			n, e := db.SelectOne[int](ctx, `SELECT COUNT(*) FROM activities WHERE deleted_at IS NULL AND status='realizada' AND is_test=0 AND (? OR user_id=?)`, all, id)
			if e != nil {
				return "", e
			}
			scope := "tus actividades"
			if all {
				scope = "actividades institucionales"
			}
			return fmt.Sprintf("Estadísticas de proximidad social\nTotal histórico de %s realizadas: %d\nConsulta gráficas y filtros por periodo en el sistema:\n%s\n\nEscribe MENU para volver.", scope, n, link), nil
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
	if e != nil || len(rows) == 0 {
		return false, e
	}
	u := rows[0]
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
			reply, e = institutionalReply(ctx, u.ID, command, term)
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
	var res result
	if command == "menu" {
		if len(allowed) == 0 {
			res = sendText(ctx, m.From, "Tu cuenta no tiene módulos de consulta habilitados. Contacta al administrador.")
		} else {
			res = sendMessage(ctx, m.From, institutionalMenuPayload(allowed))
			log.Printf("whatsapp: institutional interactive menu v2 state=%s HTTP=%d code=%d", res.State, res.HTTPStatus, res.ErrorCode)
			if res.State == "failed" && res.HTTPStatus == 400 && (res.ErrorCode == 100 || res.ErrorCode == 131009) {
				res = sendText(ctx, m.From, "No se pudo mostrar el menú interactivo. Escribe MENU para reintentar o contacta al administrador.")
			}
		}
	} else {
		res = sendText(ctx, m.From, reply)
	}
	_, e = db.Exec(ctx, `UPDATE whatsapp_institutional_events SET state=? WHERE message_id=?`, res.State, m.ID)
	return true, e
}
