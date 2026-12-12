package citizenattention

import (
	"encoding/json"
	"testing"
	"unicode/utf8"
)

func TestInteractiveMenuPayload(t *testing.T) {
	p := menuPayload()
	if p["type"] != "interactive" {
		t.Fatal("missing interactive message")
	}
	i := p["interactive"].(map[string]any)
	a := i["action"].(map[string]any)
	rows := a["sections"].([]map[string]any)[0]["rows"].([]map[string]string)
	if i["type"] != "list" || len(rows) != 5 || utf8.RuneCountInString(a["button"].(string)) > 20 || utf8.RuneCountInString(menu) > 1024 {
		t.Fatal("invalid list payload")
	}
	seen := map[string]bool{}
	for _, row := range rows {
		if seen[row["id"]] || utf8.RuneCountInString(row["title"]) > 24 || menuCategory(row["id"]) == "" {
			t.Fatal("invalid list row", row)
		}
		seen[row["id"]] = true
	}
}

func TestInteractiveSelection(t *testing.T) {
	var m incoming
	if err := json.Unmarshal([]byte(`{"type":"interactive","interactive":{"type":"list_reply","list_reply":{"id":"ac_general","title":"Untrusted title"}}}`), &m); err != nil {
		t.Fatal(err)
	}
	text, kind, selection := incomingContent(m)
	if text != "Atención ciudadana" || kind != "selection" || selection != "ac_general" {
		t.Fatal(text, kind, selection)
	}
	m.Interactive.ListReply.ID = "unknown"
	if _, kind, selection := incomingContent(m); kind != "unsupported" || selection != "" {
		t.Fatal("unknown ID accepted")
	}
}

func TestBotJourney(t *testing.T) {
	now := int64(100000)
	s := botState{Enabled: true, Status: "nueva"}
	if a := nextBot(s, "Hola", "text", "Hola", now, now); a.Kind != "menu" {
		t.Fatal(a)
	}
	s.LastMenu, s.LastInbound, s.LastOut = now, now, "menu"
	for _, o := range options {
		a := nextBot(s, o.Title, "selection", o.ID, now+1, now+1)
		if a.Category != o.Category || a.Text == "" || a.Kind == "" {
			t.Fatal(o.ID, a)
		}
		if b := nextBot(s, o.Number, "text", o.Number, now+1, now+1); b != a {
			t.Fatal("number fallback", b)
		}
		if (o.Category == "especializada" || o.Category == "personal") && a.Kind != "bot_receipt" {
			t.Fatal("sensitive/direct path must hand off immediately")
		}
	}
	s.LastOut = "bot_prompt"
	if a := nextBot(s, "Necesito información", "text", "Necesito información", now+2, now+2); a.Kind != "bot_confirm" || a.Submit {
		t.Fatal(a)
	}
	s.LastOut = "bot_confirm"
	if a := nextBot(s, "CONFIRMAR", "text", "CONFIRMAR", now+3, now+3); a.Kind != "bot_receipt" || !a.Submit {
		t.Fatal(a)
	}
	s.LastOut = "bot_receipt"
	s.Submitted = true
	if a := nextBot(s, "Gracias", "text", "Gracias", now+3, now+3); a.Kind != "" {
		t.Fatal("extra reply", a)
	}
	if a := nextBot(s, "MENU", "text", "MENU", now+11, now+11); a.Kind != "menu" {
		t.Fatal("menu restart", a)
	}
}

func TestBotGuards(t *testing.T) {
	now := int64(100000)
	s := botState{Enabled: true, Status: "nueva", LastInbound: now - 20, LastMenu: now - 20, LastOut: "menu"}
	for _, update := range []func(*botState){func(s *botState) { s.OptOut = true }, func(s *botState) { s.Enabled = false }, func(s *botState) { s.Assigned = 1 }, func(s *botState) { s.Status = "en_atencion" }} {
		v := s
		update(&v)
		if a := nextBot(v, "1", "text", "1", now, now); a.Kind != "" {
			t.Fatal(a)
		}
	}
	if a := nextBot(s, "1", "text", "1", now-86400, now); a.Kind != "" {
		t.Fatal(a)
	}
	if a := nextBot(s, "1", "text", "1", now-21, now); a.Kind != "" {
		t.Fatal(a)
	}
}

func TestClosedConversationRestartsBot(t *testing.T) {
	now := int64(100000)
	s := botState{Enabled: true, Status: "cerrada", Assigned: 7, LastInbound: now - 3, LastMenu: now - 3, LastOut: "bot_receipt"}
	if a := nextBot(s, "Hola", "text", "Hola", now, now); a.Kind != "menu" {
		t.Fatal(a)
	}
	s.OptOut = true
	if a := nextBot(s, "Hola", "text", "Hola", now, now); a.Kind != "" {
		t.Fatal(a)
	}
}
func TestMenuFailureAndRestart(t *testing.T) {
	now := int64(100000)
	s := botState{Enabled: true, Status: "nueva", LastInbound: now - 1, LastMenu: now - 1, LastOut: "failed"}
	if a := nextBot(s, "Hola", "text", "Hola", now, now); a.Kind != "menu" {
		t.Fatal(a)
	}
	s.LastOut = "menu"
	if a := nextBot(s, "MENU", "text", "MENU", now, now); a.Kind != "menu" {
		t.Fatal(a)
	}
	s.Assigned = 7
	if a := nextBot(s, "MENU", "text", "MENU", now, now); a.Kind != "" {
		t.Fatal(a)
	}
}

func TestContactConsent(t *testing.T) {
	now := int64(100000)
	for _, text := range []string{"Hola", "MENU", "Ayuda", "ALTO", "REACTIVAR"} {
		opt, restart := contactPreference(true, text, "text")
		if opt || !restart {
			t.Fatal("new inbound must resume attention", text)
		}
		s := botState{Enabled: true, Status: "nueva", LastInbound: now - 1, LastOut: "bot_receipt", OptOut: opt}
		if restart {
			s.LastOut = ""
		}
		if a := nextBot(s, text, "text", text, now, now); a.Kind != "menu" || a.Submit {
			t.Fatal(text, a)
		}
	}
	if opt, restart := contactPreference(false, "No me contacten.", "text"); !opt || restart {
		t.Fatal("explicit request to stop must be respected")
	}
	if opt, restart := contactPreference(true, "archivo", "unsupported"); !opt || restart {
		t.Fatal("unsupported content must not resume contact")
	}
	if opt, restart := contactPreference(true, "Atención ciudadana", "selection"); opt || !restart {
		t.Fatal("interactive contact must resume attention")
	}
	if opt, restart := contactPreference(false, "ALTO", "text"); opt || restart {
		t.Fatal("old keyword must no longer block replies")
	}
}

func TestIntakeRequiresConfirmation(t *testing.T) {
	now := int64(100000)
	s := botState{Enabled: true, Status: "nueva"}
	if a := nextBot(s, "Hola", "text", "Hola", now, now); a.Kind != "menu" || a.Submit {
		t.Fatal(a)
	}
	s.LastInbound = now
	s.LastMenu = now
	s.LastOut = "menu"
	if a := nextBot(s, "Hola", "text", "Hola", now+1, now+1); a.Kind != "menu" || a.Submit {
		t.Fatal(a)
	}
	if a := nextBot(s, "1", "text", "1", now+1, now+1); a.Kind != "bot_prompt" || a.Submit {
		t.Fatal(a)
	}
	s.LastOut = "bot_prompt"
	if a := nextBot(s, "CONFIRMAR", "text", "CONFIRMAR", now+2, now+2); a.Submit {
		t.Fatal(a)
	}
	if a := nextBot(s, "Solicito orientación", "text", "Solicito orientación", now+2, now+2); a.Kind != "bot_confirm" || a.Submit {
		t.Fatal(a)
	}
	s.LastOut = "bot_confirm"
	if a := nextBot(s, "Más detalles", "text", "Más detalles", now+3, now+3); a.Kind != "bot_confirm" || a.Submit {
		t.Fatal(a)
	}
	if a := nextBot(s, "MENU", "confirmation", "ac_back", now+3, now+3); a.Kind != "menu" || a.Submit {
		t.Fatal(a)
	}
	if a := nextBot(s, "CONFIRMAR", "confirmation", "ac_confirm", now+3, now+3); a.Kind != "bot_receipt" || !a.Submit {
		t.Fatal(a)
	}
	s.LastOut = "menu"
	for _, opt := range []string{"2", "5"} {
		if a := nextBot(s, opt, "text", opt, now+4, now+4); !a.Submit || a.Kind != "bot_receipt" {
			t.Fatal(a)
		}
	}
}
