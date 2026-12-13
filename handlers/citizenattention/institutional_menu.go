package citizenattention

import (
	"strings"
	"time"
)

type institutionalOption struct {
	Command, Label, Path           string
	Permissions                    []string
	ID, Number, Title, Description string
}

var institutionalOptions = []institutionalOption{
	{"estadisticas", "Estadísticas de proximidad social", "/activities/statistics", []string{"actividades.estadisticas_ver"}, "inst_stats", "1", "Estadísticas", "Consulta por mes, fechas e indicadores"},
	{"expediente", "Expedientes de personal", "/settings/personal", []string{"configuracion.ver", "personal.ver", "personal.datos_sensibles"}, "inst_personal", "2", "Personal", "Expediente y documentos por WhatsApp"},
	{"patrulla", "Inventario vehicular", "/settings/patrullas", []string{"configuracion.ver", "patrullas.ver"}, "inst_vehicles", "3", "Patrullas", "Consulta del inventario vehicular"},
	{"armamento", "Inventario de armamento", "/settings/armamentos", []string{"configuracion.ver", "armamentos.ver"}, "inst_inventory", "4", "Armamento", "Ficha e inventario administrativo"},
	{"agenda", "Agenda de actividades", "/activities/agenda", []string{"agenda.ver"}, "inst_agenda", "5", "Agenda", "Actividades programadas"},
	{"metas", "Metas POA", "/activities/goals", []string{"metas_poa.ver"}, "inst_goals", "6", "Metas POA", "Consulta de avances y metas"},
	{"ayuda", "Ayuda", "", []string{"whatsapp.consultar"}, "inst_help", "7", "Ayuda y ejemplos", "Comandos, periodos y cómo buscar"},
}

const institutionalIntro = "Selecciona la información que deseas consultar. Las consultas respetan los permisos de tu cuenta; solo los teléfonos autorizados pueden recibir información institucional."

func institutionalMenuPayload(allowed []institutionalOption) map[string]any {
	rows := make([]map[string]string, 0, len(allowed))
	for _, o := range allowed {
		rows = append(rows, map[string]string{"id": o.ID, "title": o.Title, "description": o.Description})
	}
	return map[string]any{"type": "interactive", "interactive": map[string]any{
		"type":   "list",
		"header": map[string]string{"type": "text", "text": "Proximidad Social | Institucional"},
		"body":   map[string]string{"text": institutionalIntro},
		"footer": map[string]string{"text": "Guardia Civil Michoacán"},
		"action": map[string]any{"button": "Ver consultas", "sections": []map[string]any{{"title": "Consultas", "rows": rows}}},
	}}
}

func institutionalMenuText(allowed []institutionalOption) string {
	var b strings.Builder
	b.WriteString("*Proximidad Social | Menú institucional*\n\n" + institutionalIntro + "\n")
	for _, o := range allowed {
		b.WriteString("\n" + o.Number + ". " + o.Title)
	}
	b.WriteString("\n\nEscribe el número o MENU para volver.")
	return b.String()
}

func institutionalIncomingCommand(m incoming) (string, string) {
	if m.Type == "text" {
		return institutionalCommand(m.Text.Body)
	}
	if m.Type == "interactive" && m.Interactive.Type == "list_reply" {
		if id := m.Interactive.ListReply.ID; strings.HasPrefix(id, "inst_pick_month_") {
			v := strings.TrimPrefix(id, "inst_pick_month_")
			if _, e := time.Parse("2006-01", v); e == nil {
				return "estadisticas", "mes " + v
			}
		} else if strings.HasPrefix(id, "inst_pick_year_") {
			v := strings.TrimPrefix(id, "inst_pick_year_")
			if _, e := time.Parse("2006", v); e == nil {
				return "estadisticas", "ano " + v
			}
		}
		for _, p := range append(append([]institutionalPeriodOption{}, institutionalPeriods...), institutionalExtraPeriods...) {
			if m.Interactive.ListReply.ID == p.ID {
				return "estadisticas", p.Term
			}
		}
		if m.Interactive.ListReply.ID == "inst_pick_manual_month" {
			return "estadisticas", "mes manual"
		}
		if m.Interactive.ListReply.ID == "inst_pick_manual_year" {
			return "estadisticas", "ano manual"
		}
		if m.Interactive.ListReply.ID == "inst_pick_back" {
			return "estadisticas", ""
		}
		if m.Interactive.ListReply.ID == "inst_period_back" {
			return "menu", ""
		}
		for _, o := range institutionalOptions {
			if m.Interactive.ListReply.ID == o.ID {
				return o.Command, ""
			}
		}
	}
	return "menu", ""
}

type institutionalPeriodOption struct{ ID, Title, Description, Term string }

var institutionalPeriods = []institutionalPeriodOption{
	{"inst_period_today", "Hoy", "Actividades del día", "hoy"},
	{"inst_period_week", "Últimos 7 días", "Incluye el día de hoy", "ultimos 7 dias"},
	{"inst_period_month", "Este mes", "Desde el primer día hasta hoy", "este mes"},
	{"inst_period_previous", "Mes anterior", "Mes calendario completo", "mes anterior"},
	{"inst_period_year", "Este año", "Desde el 1 de enero hasta hoy", "este ano"},
	{"inst_period_pickmonth", "Elegir mes y año", "Ejemplo: MES NOVIEMBRE 2026", "mes"},
	{"inst_period_pickyear", "Elegir año", "Ejemplo: AÑO 2025", "ano"},
	{"inst_period_range", "Rango personalizado", "Escribe la fecha inicial y final", "rango"},
	{"inst_period_more", "Más periodos", "Trimestres, ayer, 30 días e histórico", "mas periodos"},
}

func institutionalPeriodMenu(body string) map[string]any {
	rows := make([]map[string]string, 0, 10)
	for _, p := range institutionalPeriods {
		rows = append(rows, map[string]string{"id": p.ID, "title": p.Title, "description": p.Description})
	}
	rows = append(rows, map[string]string{"id": "inst_period_back", "title": "Volver al menú"})
	if len([]rune(body)) > 1024 {
		body = string([]rune(body)[:1021]) + "..."
	}
	return map[string]any{"type": "interactive", "interactive": map[string]any{"type": "list", "header": map[string]string{"type": "text", "text": "Estadísticas por periodo"}, "body": map[string]string{"text": body}, "footer": map[string]string{"text": "Proximidad Social"}, "action": map[string]any{"button": "Elegir periodo", "sections": []map[string]any{{"title": "Periodos", "rows": rows}}}}}
}

func institutionalCalendarMenu(body, kind string, now time.Time) map[string]any {
	p := institutionalPeriodMenu(body)
	interactive := p["interactive"].(map[string]any)
	action := interactive["action"].(map[string]any)
	rows := make([]map[string]string, 0, 10)
	for i := 0; i < 8; i++ {
		if kind == "mes" {
			d := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location()).AddDate(0, -i, 0)
			label := monthNames[int(d.Month())-1] + " " + d.Format("2006")
			rows = append(rows, map[string]string{"id": "inst_pick_month_" + d.Format("2006-01"), "title": label})
		} else {
			d := now.AddDate(-i, 0, 0)
			rows = append(rows, map[string]string{"id": "inst_pick_year_" + d.Format("2006"), "title": d.Format("2006")})
		}
	}
	manual := "inst_pick_manual_month"
	button := "Elegir mes"
	if kind == "ano" {
		manual = "inst_pick_manual_year"
		button = "Elegir año"
	}
	rows = append(rows, map[string]string{"id": manual, "title": "Otro periodo"}, map[string]string{"id": "inst_pick_back", "title": "Volver a periodos"})
	action["button"] = button
	action["sections"] = []map[string]any{{"title": "Seleccionar", "rows": rows}}
	return p
}

var institutionalExtraPeriods = []institutionalPeriodOption{
	{"inst_period_yesterday", "Ayer", "Día anterior completo", "ayer"},
	{"inst_period_thisweek", "Esta semana", "Desde el lunes hasta hoy", "esta semana"},
	{"inst_period_30days", "Últimos 30 días", "Incluye el día de hoy", "ultimos 30 dias"},
	{"inst_period_quarter", "Trimestre actual", "Desde el inicio del trimestre", "trimestre actual"},
	{"inst_period_lastquarter", "Trimestre anterior", "Trimestre calendario completo", "trimestre anterior"},
	{"inst_period_pickquarter", "Elegir trimestre", "Ejemplo: TRIMESTRE 3 2026", "trimestre manual"},
	{"inst_period_all", "Histórico", "Todos los registros autorizados", "historico"},
	{"inst_period_more_back", "Volver a periodos", "Opciones principales", ""},
}

func institutionalExtraPeriodMenu(body string) map[string]any {
	p := institutionalPeriodMenu(body)
	rows := make([]map[string]string, 0, len(institutionalExtraPeriods))
	for _, o := range institutionalExtraPeriods {
		rows = append(rows, map[string]string{"id": o.ID, "title": o.Title, "description": o.Description})
	}
	p["interactive"].(map[string]any)["action"].(map[string]any)["sections"] = []map[string]any{{"title": "Más periodos", "rows": rows}}
	return p
}
