package citizenattention

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
)

type institutionalPeriod struct {
	From, To time.Time
	All      bool
}

var monthNames = []string{"enero", "febrero", "marzo", "abril", "mayo", "junio", "julio", "agosto", "septiembre", "octubre", "noviembre", "diciembre"}
var datePattern = regexp.MustCompile(`\b(?:[0-9]{4}-[0-9]{2}-[0-9]{2}|[0-9]{1,2}/[0-9]{1,2}/[0-9]{4})\b`)
var monthPattern = regexp.MustCompile(`\b([0-9]{4})-([0-9]{2})\b`)
var quarterPattern = regexp.MustCompile(`^(?:trimestre|t)\s*([1-4])(?:\s+([0-9]{4}))?$`)
var naturalRange = regexp.MustCompile(`^(?:rango |del |desde )?([0-9]{1,2}) (?:al|a) ([0-9]{1,2}) (?:de )?([a-z]+)(?: (?:de )?([0-9]{4}))?$`)

func institutionalMonth(word string) int {
	for i, name := range monthNames {
		if word == name {
			return i + 1
		}
	}
	found := 0
	for i, name := range monthNames {
		if len(word) >= 5 && institutionalDistance(word, name) == 1 {
			if found != 0 {
				return 0
			}
			found = i + 1
		}
	}
	return found
}

var yearPattern = regexp.MustCompile(`\b[0-9]{4}\b`)

func looksLikePeriod(s string) bool {
	if datePattern.MatchString(s) || monthPattern.MatchString(s) || quarterPattern.MatchString(s) || naturalRange.MatchString(s) || yearPattern.FindString(s) == s && len(s) == 4 {
		return true
	}
	for _, word := range strings.Fields(s) {
		for _, v := range monthNames {
			if word == v || (len(word) >= 5 && institutionalDistance(word, v) == 1) {
				return true
			}
		}
	}
	switch s {
	case "hoy", "ayer", "esta semana", "trimestre actual", "trimestre anterior", "ultimos 7 dias", "ultimos 30 dias", "este mes", "mes pasado", "mes anterior", "este ano", "historico", "todo", "rango", "mes", "ano", "mes actual", "ano actual", "7 dias", "30 dias":
		return true
	}
	return strings.HasPrefix(s, "mes ") || strings.HasPrefix(s, "ano ") || strings.HasPrefix(s, "rango ") || strings.HasPrefix(s, "del ") || strings.HasPrefix(s, "desde ")
}
func parseInstitutionalPeriod(raw string, now time.Time) (institutionalPeriod, error) {
	return parseInstitutionalPeriodMode(raw, now, false)
}
func parseInstitutionalPeriodMode(raw string, now time.Time, future bool) (institutionalPeriod, error) {
	s := institutionalNormalize(raw)
	loc := now.Location()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, loc)
	p := institutionalPeriod{}
	bad := fmt.Errorf("periodo no valido")
	first := time.Date(today.Year(), today.Month(), 1, 0, 0, 0, 0, loc)
	switch s {
	case "hoy":
		p.From, p.To = today, today
	case "manana":
		if !future {
			return p, bad
		}
		p.From = today.AddDate(0, 0, 1)
		p.To = p.From
	case "ayer":
		p.From = today.AddDate(0, 0, -1)
		p.To = p.From
	case "esta semana":
		p.From = today.AddDate(0, 0, -(int(today.Weekday())+6)%7)
		p.To = today
		if future {
			p.To = p.From.AddDate(0, 0, 6)
		}
	case "proximos 7 dias":
		if !future {
			return p, bad
		}
		p.From = today
		p.To = today.AddDate(0, 0, 6)
	case "proxima semana":
		if !future {
			return p, bad
		}
		p.From = today.AddDate(0, 0, 7-(int(today.Weekday())+6)%7)
		p.To = p.From.AddDate(0, 0, 6)
	case "ultimos 7 dias", "7 dias":
		p.From, p.To = today.AddDate(0, 0, -6), today
	case "ultimos 30 dias", "30 dias":
		p.From, p.To = today.AddDate(0, 0, -29), today
	case "este mes", "mes actual":
		p.From, p.To = first, today
	case "mes pasado", "mes anterior":
		p.From, p.To = first.AddDate(0, -1, 0), first.AddDate(0, 0, -1)
	case "trimestre actual", "trimestre anterior":
		start := time.Date(today.Year(), time.Month((int(today.Month())-1)/3*3+1), 1, 0, 0, 0, 0, loc)
		p.From, p.To = start, today
		if s == "trimestre anterior" {
			p.From, p.To = start.AddDate(0, -3, 0), start.AddDate(0, 0, -1)
		}
	case "este ano", "ano actual":
		p.From, p.To = time.Date(today.Year(), 1, 1, 0, 0, 0, 0, loc), today
	case "historico", "todo", "todas":
		p.All = true
		return p, nil
	default:
		dates := datePattern.FindAllString(s, -1)
		if len(dates) > 0 {
			if len(dates) > 2 {
				return p, bad
			}
			for i, v := range dates {
				layout := "2006-01-02"
				if strings.Contains(v, "/") {
					layout = "2/1/2006"
				}
				t, e := time.ParseInLocation(layout, v, loc)
				if e != nil {
					return p, bad
				}
				if i == 0 {
					p.From = t
					p.To = t
				} else {
					p.To = t
				}
			}
			if len(dates) == 1 && (strings.Contains(s, "rango") || strings.Contains(s, "desde") || strings.Contains(s, " al ")) {
				return p, bad
			}
		} else if m := naturalRange.FindStringSubmatch(s); len(m) > 0 {
			year := today.Year()
			if m[4] != "" {
				year, _ = strconv.Atoi(m[4])
			}
			month := institutionalMonth(m[3])
			a, _ := strconv.Atoi(m[1])
			b, _ := strconv.Atoi(m[2])
			if month == 0 {
				return p, bad
			}
			p.From = time.Date(year, time.Month(month), a, 0, 0, 0, 0, loc)
			p.To = time.Date(year, time.Month(month), b, 0, 0, 0, 0, loc)
			if p.From.Day() != a || p.To.Day() != b || int(p.From.Month()) != month || int(p.To.Month()) != month {
				return p, bad
			}
		} else if m := quarterPattern.FindStringSubmatch(s); len(m) > 0 {
			year := today.Year()
			if m[2] != "" {
				year, _ = strconv.Atoi(m[2])
			}
			q, _ := strconv.Atoi(m[1])
			p.From = time.Date(year, time.Month((q-1)*3+1), 1, 0, 0, 0, 0, loc)
			p.To = p.From.AddDate(0, 3, -1)
		} else if m := monthPattern.FindStringSubmatch(s); len(m) > 0 {
			y, _ := strconv.Atoi(m[1])
			n, _ := strconv.Atoi(m[2])
			if n < 1 || n > 12 {
				return p, bad
			}
			p.From = time.Date(y, time.Month(n), 1, 0, 0, 0, 0, loc)
			p.To = p.From.AddDate(0, 1, -1)
		} else {
			year := today.Year()
			ys := yearPattern.FindAllString(s, -1)
			if len(ys) > 1 {
				return p, bad
			}
			if len(ys) == 1 {
				year, _ = strconv.Atoi(ys[0])
			}
			month := 0
			for _, word := range strings.Fields(s) {
				if m := institutionalMonth(word); m > 0 {
					if month != 0 && month != m {
						return p, bad
					}
					month = m
				}
			}
			if month > 0 {
				p.From = time.Date(year, time.Month(month), 1, 0, 0, 0, 0, loc)
				p.To = p.From.AddDate(0, 1, -1)
			} else if len(ys) == 1 && (strings.HasPrefix(s, "ano ") || s == ys[0]) {
				p.From = time.Date(year, 1, 1, 0, 0, 0, 0, loc)
				p.To = p.From.AddDate(1, 0, -1)
			} else {
				return p, bad
			}
		}
	}
	if p.From.IsZero() || p.From.Year() < 1900 || p.From.After(p.To) || (!future && p.From.After(today)) || p.To.Year() > 9998 {
		return p, bad
	}
	if !future && p.To.After(today) {
		p.To = today
	}
	return p, nil
}
func (p institutionalPeriod) label() string {
	if p.All {
		return "Histórico completo"
	}
	return p.From.Format("02/01/2006") + " a " + p.To.Format("02/01/2006")
}
func (p institutionalPeriod) previous() institutionalPeriod {
	days := 0
	for d := p.From; !d.After(p.To); d = d.AddDate(0, 0, 1) {
		days++
	}
	return institutionalPeriod{From: p.From.AddDate(0, 0, -days), To: p.From.AddDate(0, 0, -1)}
}
