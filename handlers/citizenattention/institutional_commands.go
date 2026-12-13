package citizenattention

import (
	"net/url"
	"os"
	"strings"
	"unicode"
)

func institutionalCommand(text string) (string, string) {
	fields := strings.Fields(text)
	if len(fields) == 0 || len([]rune(text)) > 300 || strings.IndexFunc(text, func(r rune) bool { return unicode.IsControl(r) && !unicode.IsSpace(r) }) >= 0 {
		return "menu", ""
	}
	normalized := institutionalNormalize(text)
	if normalized == "menu" || normalized == "hola" || normalized == "inicio" || normalized == "volver" {
		return "menu", ""
	}
	for len(fields) > 1 {
		switch institutionalNormalize(fields[0]) {
		case "quiero", "dame", "consulta", "consultar", "busca", "buscar", "ver", "las", "los", "el", "la", "por", "favor", "necesito", "muestra", "muestrame", "quisiera", "puedes", "podrias", "me", "pasame":
			fields = fields[1:]
		default:
			goto ready
		}
	}
ready:
	first := institutionalNormalize(fields[0])
	command := institutionalResolve(first)
	term := strings.Join(fields[1:], " ")
	if command == "estadisticas" {
		term = strings.TrimSpace(term)
		for _, prefix := range []string{"del ", "de ", "para "} {
			if strings.HasPrefix(institutionalNormalize(term), prefix) && !naturalRange.MatchString(institutionalNormalize(term)) {
				term = strings.TrimSpace(term[len(prefix):])
				break
			}
		}
		return command, term
	}
	if command == "menu" {
		if looksLikePeriod(normalized) {
			return "estadisticas", text
		}
		return "menu", ""
	}
	if len([]rune(term)) > 100 || strings.IndexFunc(term, unicode.IsControl) >= 0 {
		term = ""
	}
	return command, term
}

func institutionalNormalize(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	s = strings.NewReplacer("á", "a", "é", "e", "í", "i", "ó", "o", "ú", "u", "ü", "u", "ñ", "n", "¿", "", "?", "", "!", "", "¡", "").Replace(s)
	return strings.Join(strings.Fields(s), " ")
}

var institutionalAliases = map[string][]string{
	"estadisticas": {"1", "estadisticas", "estadistica", "stats", "indicadores", "reporte", "reportes", "actividades"},
	"expediente":   {"2", "personal", "expediente", "expedientes", "kardex", "cardex"},
	"patrulla":     {"3", "patrullas", "patrulla", "vehiculo", "vehiculos"},
	"armamento":    {"4", "armamentos", "armamento"},
	"agenda":       {"5", "agenda"}, "metas": {"6", "metas", "poa"}, "menu": {"menu", "inicio", "volver"}, "ayuda": {"ayuda", "comandos", "ejemplos", "7"},
}

func institutionalDistance(a, b string) int {
	x, y := []rune(a), []rune(b)
	d := make([][]int, len(x)+1)
	for i := range d {
		d[i] = make([]int, len(y)+1)
		d[i][0] = i
	}
	for j := range d[0] {
		d[0][j] = j
	}
	for i := 1; i <= len(x); i++ {
		for j := 1; j <= len(y); j++ {
			cost := 1
			if x[i-1] == y[j-1] {
				cost = 0
			}
			d[i][j] = min(d[i-1][j]+1, d[i][j-1]+1, d[i-1][j-1]+cost)
			if i > 1 && j > 1 && x[i-1] == y[j-2] && x[i-2] == y[j-1] {
				d[i][j] = min(d[i][j], d[i-2][j-2]+1)
			}
		}
	}
	return d[len(x)][len(y)]
}
func institutionalResolve(word string) string {
	for command, aliases := range institutionalAliases {
		for _, alias := range aliases {
			if word == alias {
				return command
			}
		}
	}
	if len([]rune(word)) < 4 || len([]rune(word)) > 30 {
		return "menu"
	}
	best, selected, tie := 3, "menu", false
	for command, aliases := range institutionalAliases {
		for _, alias := range aliases {
			if len(alias) < 4 {
				continue
			}
			dist := institutionalDistance(word, alias)
			limit := 1
			if len(alias) >= 8 {
				limit = 2
			}
			if dist > limit {
				continue
			}
			if dist < best {
				best, selected, tie = dist, command, false
			} else if dist == best && command != selected {
				tie = true
			}
		}
	}
	if tie {
		return "menu"
	}
	return selected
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
