package citizenattention

import (
	"encoding/json"
	"strings"
	"testing"
	"unicode/utf8"
)

func TestInstitutionalNativeMenu(t *testing.T) {
	payload := institutionalMenuPayload(institutionalOptions)
	if payload["type"] != "interactive" {
		t.Fatal("not interactive")
	}
	interactive := payload["interactive"].(map[string]any)
	if interactive["type"] != "list" {
		t.Fatal("not list")
	}
	action := interactive["action"].(map[string]any)
	if utf8.RuneCountInString(action["button"].(string)) > 20 {
		t.Fatal("button too long")
	}
	sections := action["sections"].([]map[string]any)
	if len(sections) != 1 || utf8.RuneCountInString(sections[0]["title"].(string)) > 24 {
		t.Fatal("invalid section title")
	}
	if utf8.RuneCountInString(interactive["header"].(map[string]string)["text"]) > 60 || utf8.RuneCountInString(interactive["footer"].(map[string]string)["text"]) > 60 || utf8.RuneCountInString(interactive["body"].(map[string]string)["text"]) > 1024 {
		t.Fatal("invalid header, footer or body length")
	}
	rows := sections[0]["rows"].([]map[string]string)
	if len(rows) != len(institutionalOptions) || len(rows) > 10 {
		t.Fatal("invalid number of options")
	}
	seen := map[string]bool{}
	for i, row := range rows {
		if seen[row["id"]] || len(row["id"]) > 200 || utf8.RuneCountInString(row["title"]) > 24 || utf8.RuneCountInString(row["description"]) > 72 {
			t.Fatal(row)
		}
		seen[row["id"]] = true
		raw, _ := json.Marshal(map[string]any{"type": "interactive", "interactive": map[string]any{"type": "list_reply", "list_reply": map[string]string{"id": row["id"]}}})
		var m incoming
		if err := json.Unmarshal(raw, &m); err != nil {
			t.Fatal(err)
		}
		cmd, term := institutionalIncomingCommand(m)
		if cmd != institutionalOptions[i].Command || term != "" {
			t.Fatal(cmd, term)
		}
	}
	if _, err := json.Marshal(payload); err != nil {
		t.Fatal(err)
	}
}

func TestInstitutionalFilteredMenu(t *testing.T) {
	allowed := []institutionalOption{institutionalOptions[0], institutionalOptions[4]}
	raw, err := json.Marshal(institutionalMenuPayload(allowed))
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"inst_personal", "inst_vehicles", "inst_inventory", "inst_goals"} {
		if strings.Contains(string(raw), id) {
			t.Fatal("unexpected menu row", id)
		}
	}
	fallback := institutionalMenuText(allowed)
	if !strings.Contains(fallback, "1. Estadísticas") || !strings.Contains(fallback, "5. Agenda") || strings.Contains(fallback, "2. Personal") {
		t.Fatal(fallback)
	}
}

func TestInstitutionalIncomingVariants(t *testing.T) {
	for _, raw := range []string{`{"type":"interactive","interactive":{"type":"list_reply","list_reply":{"id":"ac_general"}}}`, `{"type":"interactive","interactive":{"type":"list_reply","list_reply":{"id":"inst_unknown"}}}`, `{"type":"image"}`, `{"type":"text","text":{"body":"MENU"}}`} {
		var m incoming
		if err := json.Unmarshal([]byte(raw), &m); err != nil {
			t.Fatal(err)
		}
		cmd, term := institutionalIncomingCommand(m)
		if cmd != "menu" || term != "" {
			t.Fatal(raw, cmd, term)
		}
	}
	var m incoming
	if err := json.Unmarshal([]byte(`{"type":"text","text":{"body":"EXPEDIENTE Mario"}}`), &m); err != nil {
		t.Fatal(err)
	}
	if cmd, term := institutionalIncomingCommand(m); cmd != "expediente" || term != "Mario" {
		t.Fatal(cmd, term)
	}
}

func TestInstitutionalAndPublicMenuIDsDoNotOverlap(t *testing.T) {
	for _, o := range institutionalOptions {
		if _, ok := selectedOption(o.ID); ok {
			t.Fatal(o.ID)
		}
	}
	public := menuPayload()["interactive"].(map[string]any)
	if public["type"] != "list" {
		t.Fatal("public list changed")
	}
}
