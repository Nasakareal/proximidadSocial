package citizenattention

import "strings"

const menuIntro = "Guardia Civil Michoacán | Atención institucional\nSi existe peligro inmediato, llama al 911. Este chat no sustituye a emergencias.\nSi es seguro para ti escribir, elige una opción. No envíes documentos ni datos sensibles."
const menu = menuIntro + "\n1. Atención ciudadana\n2. Atención especializada\n3. Pláticas o talleres\n4. Seguimiento de solicitud\n5. Hablar con personal"

type option struct {
	ID, Number, Title, Category, Prompt string
}

var options = []option{
	{"ac_general", "1", "Atención ciudadana", "general", "Si es seguro continuar, escribe brevemente qué orientación o apoyo necesitas. No incluyas nombres, domicilios exactos ni otros datos sensibles."},
	{"ac_special", "2", "Atención especializada", "especializada", "Solicitaste atención especializada. Personal autorizado revisará tu solicitud. No necesitas explicar tu situación por este medio. Si existe peligro inmediato, llama al 911."},
	{"ac_workshops", "3", "Pláticas o talleres", "talleres", "Indica el municipio y el tipo de plática o taller que te interesa. No envíes datos personales por ahora."},
	{"ac_followup", "4", "Seguimiento de solicitud", "seguimiento", "Si es seguro hacerlo, indica el folio de tu solicitud, si lo tienes, o escribe qué seguimiento necesitas sin datos sensibles."},
	{"ac_staff", "5", "Hablar con personal", "personal", "Tu solicitud quedó registrada para revisión por personal autorizado. Este chat no garantiza atención inmediata. Si existe peligro inmediato, llama al 911."},
}

func menuPayload() map[string]any {
	rows := make([]map[string]string, 0, len(options))
	for _, o := range options {
		rows = append(rows, map[string]string{"id": o.ID, "title": o.Title})
	}
	return map[string]any{"type": "interactive", "interactive": map[string]any{
		"type": "list", "body": map[string]string{"text": menuIntro},
		"action": map[string]any{"button": "Ver opciones", "sections": []map[string]any{{"title": "Atención institucional", "rows": rows}}},
	}}
}

func selectedOption(text string) (option, bool) {
	text = strings.TrimSpace(text)
	for _, o := range options {
		if text == o.Number || text == o.ID || strings.EqualFold(text, o.Title) {
			return o, true
		}
	}
	return option{}, false
}

func menuCategory(text string) string {
	o, _ := selectedOption(text)
	return o.Category
}

func incomingContent(m incoming) (text, kind, selection string) {
	if m.Type == "text" {
		return m.Text.Body, "text", m.Text.Body
	}
	if m.Type == "interactive" {
		var id string
		switch m.Interactive.Type {
		case "list_reply":
			id = m.Interactive.ListReply.ID
		case "button_reply":
			id = m.Interactive.ButtonReply.ID
			if id == "ac_confirm" {
				return "CONFIRMAR", "confirmation", id
			}
			if id == "ac_back" {
				return "MENU", "confirmation", id
			}
		}
		for _, o := range options {
			if id == o.ID {
				return o.Title, "selection", o.ID
			}
		}
		return "Selección no reconocida.", "unsupported", ""
	}
	return "Mensaje no textual recibido. No se descargó el archivo.", "unsupported", ""
}

type botState struct {
	LastInbound, LastMenu      int64
	Assigned                   int64
	Status, LastOut            string
	OptOut, Enabled, Submitted bool
}

type botAction struct {
	Kind, Text, Category string
	Submit               bool
}

const receipt = "Recibimos tu mensaje. Tu solicitud está disponible para revisión por personal autorizado. No hay garantía de atención inmediata. Si existe peligro inmediato, llama al 911."

func contactPreference(previous bool, text, kind string) (optOut bool, restart bool) {
	if kind == "text" {
		command := strings.ToUpper(strings.Trim(strings.TrimSpace(text), " .!¡¿?"))
		switch command {
		case "NO ME CONTACTEN", "NO ME CONTACTES", "NO ME ESCRIBAN", "NO ME ESCRIBAS", "NO QUIERO RECIBIR MENSAJES", "DEJEN DE ENVIARME MENSAJES", "NO ME ENVIEN MENSAJES", "NO ME ENVÍEN MENSAJES":
			return true, false
		case "":
			return previous, false
		}
		return false, previous
	}
	if kind == "selection" || kind == "confirmation" {
		return false, previous
	}
	return previous, false
}

const confirmPrompt = "Recibimos la información. ¿Deseas registrar la solicitud para que personal autorizado la revise? Selecciona Confirmar o volver al menú. También puedes escribir CONFIRMAR o MENU."

func confirmationPayload() map[string]any {
	return map[string]any{"type": "interactive", "interactive": map[string]any{"type": "button", "body": map[string]string{"text": confirmPrompt}, "action": map[string]any{"buttons": []map[string]any{
		{"type": "reply", "reply": map[string]string{"id": "ac_confirm", "title": "Confirmar"}},
		{"type": "reply", "reply": map[string]string{"id": "ac_back", "title": "Volver al menú"}},
	}}}}
}

func nextBot(s botState, text, kind, selection string, ts, now int64) botAction {
	if s.Status == "cerrada" {
		s.Assigned = 0
		s.Submitted = false
	}
	command := strings.ToUpper(strings.TrimSpace(text))
	if s.OptOut || !s.Enabled || s.Assigned != 0 || s.Status == "en_atencion" || !canSend(ts, now) || ts < s.LastInbound {
		return botAction{}
	}
	explicit := (kind == "text" && (command == "MENU" || command == "MENÚ")) || (kind == "confirmation" && selection == "ac_back")
	if explicit || s.LastInbound == 0 || s.Status == "cerrada" || now-s.LastInbound >= 86400 || s.LastOut == "" || s.LastOut == "failed" {
		return botAction{Kind: "menu", Text: menu}
	}
	if s.LastOut == "menu" && s.LastMenu > 0 && now-s.LastMenu < 86400 {
		if o, ok := selectedOption(selection); ok && (kind == "text" || kind == "selection") {
			if o.Category == "especializada" || o.Category == "personal" {
				return botAction{Kind: "bot_receipt", Text: o.Prompt, Category: o.Category, Submit: true}
			}
			return botAction{Kind: "bot_prompt", Text: o.Prompt, Category: o.Category}
		}
		return botAction{Kind: "menu", Text: menu}
	}
	if s.LastOut == "bot_prompt" {
		if kind == "text" && command != "" && command != "CONFIRMAR" {
			return botAction{Kind: "bot_confirm", Text: confirmPrompt}
		}
		if kind == "selection" {
			return botAction{Kind: "menu", Text: menu}
		}
		return botAction{Kind: "bot_prompt", Text: "Escribe brevemente qué necesitas, sin incluir datos sensibles, o escribe MENU para volver al menú."}
	}
	if s.LastOut == "bot_confirm" {
		if (kind == "text" && command == "CONFIRMAR") || (kind == "confirmation" && selection == "ac_confirm") {
			return botAction{Kind: "bot_receipt", Text: receipt, Submit: true}
		}
		return botAction{Kind: "bot_confirm", Text: confirmPrompt}
	}
	if !s.Submitted && s.LastOut == "text" {
		return botAction{Kind: "menu", Text: menu}
	}
	return botAction{}
}
