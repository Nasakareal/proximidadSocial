export type StatRow = {
    day: string; hour: number; sector: string; activity_type: string; municipality: string; status: string;
    owner: string; own: boolean; legacy: boolean; located: boolean; evidence: boolean;
    attendees: number | null; children: number | null; students: number | null;
};
export type Filters = { from: string; to: string; municipality: string; sector: string; activity_type: string; status: string; owner: string; source: string; location: string; evidence: string; own: string; weekday: string; hour: string };
export const emptyFilters: Filters = { from: '', to: '', municipality: '', sector: '', activity_type: '', status: '', owner: '', source: '', location: '', evidence: '', own: '', weekday: '', hour: '' };
export type Metric = 'count' | 'completed' | 'attendees' | 'children' | 'students';
export type Summary = { count: number; completed: number; planned: number; cancelled: number; postponed: number; attendees: number; children: number; students: number; attendanceKnown: number; childrenKnown: number; studentsKnown: number; located: number; evidence: number; municipalities: number };
export type Bucket = { label: string; count: number; completed: number; attendees: number; children: number; students: number };
export const statusLabels: Record<string, string> = { realizada: 'Realizada', programada: 'Programada', cancelada: 'Cancelada', pospuesta: 'Pospuesta' };
export const metricLabels: Record<Metric, string> = { count: 'Actividades registradas', completed: 'Actividades realizadas', attendees: 'Asistencias registradas', children: 'Niños registrados', students: 'Alumnos registrados' };
export const weekdays = ['Lunes', 'Martes', 'Miércoles', 'Jueves', 'Viernes', 'Sábado', 'Domingo'];
export const weekdayIndex = (day: string) => (new Date(day + 'T00:00:00Z').getUTCDay() + 6) % 7;
export function shiftDay(day: string, amount: number) { const d = new Date(day + 'T00:00:00Z'); d.setUTCDate(d.getUTCDate() + amount); return d.toISOString().slice(0, 10); }
export function previousPeriod(from: string, to: string): [string, string] | null {
    if (!from || !to || from > to) return null;
    const length = Math.round((Date.parse(to) - Date.parse(from)) / 86400000) + 1;
    return [shiftDay(from, -length), shiftDay(from, -1)];
}
export function filterRows(rows: StatRow[], f: Filters) {
    if (f.from && f.to && f.from > f.to) return [];
    return rows.filter(r => (!f.from || r.day >= f.from) && (!f.to || r.day <= f.to)
        && (!f.municipality || r.municipality === f.municipality) && (!f.sector || r.sector === f.sector)
        && (!f.activity_type || r.activity_type === f.activity_type) && (!f.status || r.status === f.status)
        && (!f.owner || r.owner === f.owner) && (!f.source || r.legacy === (f.source === 'legacy'))
        && (!f.location || r.located === (f.location === 'yes')) && (!f.evidence || r.evidence === (f.evidence === 'yes'))
        && (!f.own || r.own === (f.own === 'yes')) && (!f.weekday || weekdayIndex(r.day) === Number(f.weekday))
        && (!f.hour || r.hour === Number(f.hour)));
}
export function summarize(rows: StatRow[]): Summary {
    const result: Summary = { count: 0, completed: 0, planned: 0, cancelled: 0, postponed: 0, attendees: 0, children: 0, students: 0, attendanceKnown: 0, childrenKnown: 0, studentsKnown: 0, located: 0, evidence: 0, municipalities: 0 };
    const cities = new Set<string>();
    for (const r of rows) {
        result.count++;
        if (r.located) result.located++;
        if (r.evidence) result.evidence++;
        if (r.status === 'programada') result.planned++;
        if (r.status === 'cancelada') result.cancelled++;
        if (r.status === 'pospuesta') result.postponed++;
        if (r.status !== 'realizada') continue;
        result.completed++; if (r.municipality) cities.add(r.municipality);
        if (r.attendees != null) { result.attendees += r.attendees; result.attendanceKnown++; }
        if (r.children != null) { result.children += r.children; result.childrenKnown++; }
        if (r.students != null) { result.students += r.students; result.studentsKnown++; }
    }
    result.municipalities = cities.size;
    return result;
}
export function groupRows(rows: StatRow[], key: (r: StatRow) => string): Bucket[] {
    const map = new Map<string, Bucket>();
    for (const r of rows) {
        const label = key(r) || 'Sin registro';
        let b = map.get(label);
        if (!b) { b = { label, count: 0, completed: 0, attendees: 0, children: 0, students: 0 }; map.set(label, b); }
        b.count++;
        if (r.status === 'realizada') { b.completed++; b.attendees += r.attendees ?? 0; b.children += r.children ?? 0; b.students += r.students ?? 0; }
    }
    return [...map.values()];
}
export type Granularity = 'day' | 'week' | 'month' | 'year';
export function periodKey(day: string, granularity: Granularity) {
    if (granularity === 'year') return day.slice(0, 4);
    if (granularity === 'month') return day.slice(0, 7);
    if (granularity === 'week') return shiftDay(day, -weekdayIndex(day));
    return day;
}
export function timeline(rows: StatRow[], f: Filters, granularity: Granularity) {
    let earliest = '', latest = '';
    for (const r of rows) { if (!earliest || r.day < earliest) earliest = r.day; if (r.day > latest) latest = r.day; }
    const start = f.from || earliest, end = f.to || latest;
    if (!start || !end || start > end) return [];
    const grouped = new Map(groupRows(rows, r => periodKey(r.day, granularity)).map(b => [b.label, b]));
    const result: Bucket[] = [];
    let cursor = periodKey(start, granularity), last = periodKey(end, granularity);
    while (cursor <= last) {
        result.push(grouped.get(cursor) ?? { label: cursor, count: 0, completed: 0, attendees: 0, children: 0, students: 0 });
        if (cursor === last) break;
        if (granularity === 'day' || granularity === 'week') cursor = shiftDay(cursor, granularity === 'day' ? 1 : 7);
        else if (granularity === 'year') cursor = String(Number(cursor) + 1).padStart(4, '0');
        else { const d = new Date(cursor + '-01T00:00:00Z'); d.setUTCMonth(d.getUTCMonth() + 1); cursor = d.toISOString().slice(0, 7); }
    }
    return result;
}
export function heatmap(rows: StatRow[], metric: Metric) {
    const matrix = Array.from({ length: 7 }, () => Array<number>(24).fill(0));
    for (const r of rows) {
        const value = metric === 'count' ? 1 : r.status !== 'realizada' ? 0 : metric === 'completed' ? 1 : r[metric] ?? 0;
        matrix[weekdayIndex(r.day)][r.hour] += value;
    }
    return matrix;
}
