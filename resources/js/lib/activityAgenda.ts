export type AgendaStatus = 'programada' | 'pospuesta' | 'cancelada' | 'realizada';
export const statusLabels: Record<AgendaStatus, string> = { programada: 'Programada', pospuesta: 'Pospuesta', cancelada: 'Cancelada', realizada: 'Realizada' };
const local = new Intl.DateTimeFormat('en-CA', { timeZone: 'America/Mexico_City', year: 'numeric', month: '2-digit', day: '2-digit', hour: '2-digit', minute: '2-digit', hourCycle: 'h23' });
export function localDateTime(value: string) {
    const date = new Date(value);
    if (!Number.isFinite(date.getTime())) return '';
    const p = Object.fromEntries(local.formatToParts(date).map(v => [v.type, v.value]));
    return `${p.year}-${p.month}-${p.day}T${p.hour}:${p.minute}`;
}
export function shiftDay(day: string, count: number) {
    const d = new Date(`${day}T12:00:00Z`);
    d.setUTCDate(d.getUTCDate() + count);
    return d.toISOString().slice(0, 10);
}
export function monthStart(day: string) { return `${day.slice(0, 7)}-01`; }
export function shiftMonth(day: string, count: number) {
    const d = new Date(`${monthStart(day)}T12:00:00Z`);
    d.setUTCMonth(d.getUTCMonth() + count);
    return d.toISOString().slice(0, 10);
}
export function weekStart(day: string) { return shiftDay(day, -((new Date(`${day}T12:00:00Z`).getUTCDay() + 6) % 7)); }
export function calendarDays(day: string, view: 'month' | 'week' | 'day') {
    if (view === 'day') return [day];
    const first = view === 'month' ? weekStart(monthStart(day)) : weekStart(day);
    return Array.from({ length: view === 'month' ? 42 : 7 }, (_, i) => shiftDay(first, i));
}
export function pending(status: AgendaStatus) { return status === 'programada' || status === 'pospuesta'; }
