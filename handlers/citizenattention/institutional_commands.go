package citizenattention

import (
	"net/url"
	"os"
	"strings"
	"unicode"
)

func institutionalCommand(text string) (string, string) {
	fields := strings.Fields(text)
	if len(fields) == 0 {
		return "menu", ""
	}
	command := strings.ToLower(fields[0])
	switch command {
	case "1", "estadísticas", "estadisticas":
		command = "estadisticas"
	case "2", "personal", "expediente":
		command = "expediente"
	case "3", "patrullas", "patrulla":
		command = "patrulla"
	case "4", "armamentos", "armamento":
		command = "armamento"
	case "5", "agenda":
		command = "agenda"
	case "6", "metas", "poa":
		command = "metas"
	default:
		command = "menu"
	}
	term := strings.Join(fields[1:], " ")
	if len([]rune(term)) > 100 || strings.IndexFunc(term, unicode.IsControl) >= 0 {
		term = ""
	}
	return command, term
}
func institutionalURL(path, term string) string {
	u, e := url.Parse(strings.TrimSpace(os.Getenv("WHATSAPP_INSTITUTIONAL_URL")))
	if e != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" || (u.Path != "" && u.Path != "/") {
		return ""
	}
	u.Path = path
	u.RawPath = ""
	if term != "" {
		u.Fragment = "search=" + url.QueryEscape(term)
	}
	return u.String()
}
