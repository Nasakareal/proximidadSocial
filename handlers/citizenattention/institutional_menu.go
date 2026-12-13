package citizenattention

import "strings"

type institutionalOption struct {
	Command, Label, Path           string
	Permissions                    []string
	ID, Number, Title, Description string
}

var institutionalOptions = []institutionalOption{
	{"estadisticas", "Estadísticas de proximidad social", "/activities/statistics", []string{"actividades.estadisticas_ver"}, "inst_stats", "1", "Estadísticas", "Indicadores y actividades realizadas"},
	{"expediente", "Expedientes de personal", "/settings/personal", []string{"configuracion.ver", "personal.ver"}, "inst_personal", "2", "Personal", "Consulta de expedientes en el sistema"},
	{"patrulla", "Inventario vehicular", "/settings/patrullas", []string{"configuracion.ver", "patrullas.ver"}, "inst_vehicles", "3", "Patrullas", "Consulta del inventario vehicular"},
	{"armamento", "Inventario de armamento", "/settings/armamentos", []string{"configuracion.ver", "armamentos.ver"}, "inst_inventory", "4", "Armamento", "Acceso al inventario administrativo"},
	{"agenda", "Agenda de actividades", "/activities/agenda", []string{"agenda.ver"}, "inst_agenda", "5", "Agenda", "Actividades programadas"},
	{"metas", "Metas POA", "/activities/goals", []string{"metas_poa.ver"}, "inst_goals", "6", "Metas POA", "Consulta de avances y metas"},
}

const institutionalIntro = "Selecciona la información que deseas consultar. Las consultas respetan los permisos de tu cuenta; los datos privados requieren iniciar sesión en el sistema."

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
		"action": map[string]any{"button": "Ver consultas", "sections": []map[string]any{{"title": "Consultas institucionales", "rows": rows}}},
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
		for _, o := range institutionalOptions {
			if m.Interactive.ListReply.ID == o.ID {
				return o.Command, ""
			}
		}
	}
	return "menu", ""
}
