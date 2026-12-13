package citizenattention

import (
	"app/services"
	"context"
	"fmt"
	"go.laravel.com/db"
	"net/url"
	"strings"
	"time"
)

type institutionalTotals struct{ Activities, Attendees, Children, Students, Municipalities, AttendanceKnown, ChildrenKnown, StudentsKnown, Evidence, Located int64 }

func institutionalScope(id int64, all bool, p institutionalPeriod) (string, []any) {
	q := ` FROM activities a JOIN users u ON u.id=a.user_id JOIN activity_sectors s ON s.id=a.sector_id JOIN activity_types t ON t.id=a.activity_type_id WHERE a.deleted_at IS NULL AND a.status='realizada' AND a.is_test=0 AND (? OR a.user_id=?)`
	args := []any{all, id}
	if !p.All {
		q += ` AND a.activity_at >= ? AND a.activity_at < ?`
		args = append(args, p.From.UTC().Format("2006-01-02 15:04:05"), p.To.AddDate(0, 0, 1).UTC().Format("2006-01-02 15:04:05"))
	}
	return q, args
}

type institutionalGroup struct {
	Label string
	Total int64
}

func institutionalGroups(ctx context.Context, id int64, all bool, p institutionalPeriod, dimension string) ([]institutionalGroup, error) {
	col := "t.name"
	if dimension == "municipio" {
		col = "a.municipality"
	}
	scope, args := institutionalScope(id, all, p)
	return db.Select[institutionalGroup](ctx, `SELECT `+col+` AS label,COUNT(*) AS total`+scope+` AND NULLIF(TRIM(`+col+`),'') IS NOT NULL GROUP BY `+col+` ORDER BY total DESC,label ASC LIMIT 3`, args...)
}

func institutionalGroupLabel(s string) string {
	s = strings.Join(strings.Fields(s), " ")
	s = strings.NewReplacer("*", "", "_", "", "~", "", "`", "").Replace(s)
	r := []rune(s)
	if len(r) > 60 {
		return string(r[:57]) + "..."
	}
	return s
}

func institutionalTotalsFor(ctx context.Context, id int64, all bool, p institutionalPeriod) (institutionalTotals, error) {
	q := `SELECT COUNT(*) AS activities, COALESCE(SUM(a.attendees),0) AS attendees, COALESCE(SUM(a.children),0) AS children, COALESCE(SUM(a.students),0) AS students, COUNT(DISTINCT NULLIF(TRIM(a.municipality),'')) AS municipalities, COUNT(a.attendees) AS attendance_known, COUNT(a.children) AS children_known, COUNT(a.students) AS students_known, COALESCE(SUM(EXISTS(SELECT 1 FROM activity_photos f WHERE f.activity_id=a.id)),0) AS evidence, COALESCE(SUM(a.latitude IS NOT NULL AND a.longitude IS NOT NULL),0) AS located`
	scope, args := institutionalScope(id, all, p)
	q += scope
	return db.SelectOne[institutionalTotals](ctx, q, args...)
}
func institutionalStatsReply(ctx context.Context, id int64, term string) (string, error) {
	zone, e := time.LoadLocation("America/Mexico_City")
	if e != nil {
		return "", e
	}
	p, e := parseInstitutionalPeriod(term, time.Now().In(zone))
	if e != nil {
		return "No pude interpretar el periodo. Escribe MES NOVIEMBRE 2026, AÑO 2025 o RANGO 01/12/2026 al 10/12/2026. También puedes elegir una opción.", nil
	}
	all, e := services.HasPermission(ctx, id, "actividades.ver_todas")
	if e != nil {
		return "", e
	}
	n, e := institutionalTotalsFor(ctx, id, all, p)
	if e != nil {
		return "", e
	}
	scope := "Mis actividades"
	if all {
		scope = "Actividades institucionales"
	}
	var b strings.Builder
	fmt.Fprintf(&b, "*Estadísticas de proximidad social*\n%s\nPeriodo: %s\n\nActividades realizadas: %d\nAsistencias: %d (%d con dato)\nNiños: %d (%d con dato)\nAlumnos: %d (%d con dato)\nMunicipios atendidos: %d\nCon ubicación: %d\nCon evidencia: %d", scope, p.label(), n.Activities, n.Attendees, n.AttendanceKnown, n.Children, n.ChildrenKnown, n.Students, n.StudentsKnown, n.Municipalities, n.Located, n.Evidence)
	if n.Activities > 0 {
		fmt.Fprintf(&b, "\n\n*Calidad de registros*\nEvidencia: %.1f%% · Ubicación: %.1f%%\nAsistencias sin dato: %d", 100*float64(n.Evidence)/float64(n.Activities), 100*float64(n.Located)/float64(n.Activities), n.Activities-n.AttendanceKnown)
		for _, dim := range []string{"municipio", "tipo"} {
			rows, err := institutionalGroups(ctx, id, all, p, dim)
			if err != nil {
				return "", err
			}
			if len(rows) == 0 {
				continue
			}
			label := "Tipos de actividad"
			if dim == "municipio" {
				label = "Municipios"
			}
			fmt.Fprintf(&b, "\n\n*%s principales*", label)
			for _, r := range rows {
				fmt.Fprintf(&b, "\n• %s: %d", institutionalGroupLabel(r.Label), r.Total)
			}
		}
	} else {
		b.WriteString("\n\nNo hay actividades realizadas en el periodo y ámbito seleccionados.")
	}
	b.WriteString("\n\nLas asistencias son registros acumulados, no personas únicas; niños y alumnos pueden coincidir.")
	if !p.All {
		prev := p.previous()
		old, e := institutionalTotalsFor(ctx, id, all, prev)
		if e != nil {
			return "", e
		}
		fmt.Fprintf(&b, "\n\nPeriodo anterior (%s): %d actividades. Cambio: %+d", prev.label(), old.Activities, n.Activities-old.Activities)
		if old.Activities > 0 {
			fmt.Fprintf(&b, " (%+.1f%%)", 100*float64(n.Activities-old.Activities)/float64(old.Activities))
		} else {
			b.WriteString(" (sin base anterior para porcentaje)")
		}
		if old.AttendanceKnown > 0 && n.AttendanceKnown > 0 {
			fmt.Fprintf(&b, "\nAsistencias anteriores: %d; cambio: %+d", old.Attendees, n.Attendees-old.Attendees)
			if old.Attendees > 0 {
				fmt.Fprintf(&b, " (%+.1f%%)", 100*float64(n.Attendees-old.Attendees)/float64(old.Attendees))
			}
		}
	}
	link := institutionalURL("/activities/statistics", "")
	if link != "" && !p.All {
		u, e := url.Parse(link)
		if e == nil {
			q := url.Values{"from": {p.From.Format("2006-01-02")}, "to": {p.To.Format("2006-01-02")}}
			u.RawQuery = q.Encode()
			link = u.String()
		}
	}
	if link != "" {
		fmt.Fprintf(&b, "\n\nGráficas y detalle (requiere sesión):\n%s", link)
	}
	return b.String(), nil
}
