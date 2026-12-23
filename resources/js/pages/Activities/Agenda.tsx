import { Head, Link, useForm } from '@inertiajs/react';
import { useEffect, useRef, useState } from 'react';
import type { FormEvent, ReactNode } from 'react';
import AppLayout, { Icon } from '../../layouts/AppLayout';
import type { User } from '../../layouts/AppLayout';
import { calendarDays, localDateTime, pending, shiftDay, shiftMonth, statusLabels } from '../../lib/activityAgenda';
import type { AgendaStatus } from '../../lib/activityAgenda';

type Option = { id: number; name: string; is_active: boolean };
type Activity = {
    id: number;
    scheduled_at: string;
    activity_at: string;
    status: AgendaStatus;
    municipality: string;
    place: string;
    street: string | null;
    street_number: string | null;
    neighborhood: string | null;
    liaison: string | null;
    description: string;
    agenda_note: string | null;
    sector_id: number;
    sector_name: string;
    activity_type_id: number;
    activity_type_name: string;
    can_edit: boolean;
    can_complete: boolean;
};
type Props = {
    user: User;
    activities: Activity[];
    sectors: Option[] | null;
    types: Option[] | null;
    municipalities: string[];
    today: string;
    nowLocal: string;
    canCancelAgenda?: boolean;
    canCreateActivities?: boolean;
    canViewSettings?: boolean;
    canManageSettings?: boolean;
    status?: string;
};
type View = 'month' | 'week' | 'day';
type Form = {
    sector_id: number;
    activity_type_id: number;
    scheduled_at: string;
    status: AgendaStatus;
    municipality: string;
    place: string;
    street: string;
    street_number: string;
    neighborhood: string;
    liaison: string;
    description: string;
    agenda_note: string;
};
const field =
    'w-full rounded-lg border border-slate-300 bg-white px-3 py-2.5 text-sm text-[#152238] outline-none focus:border-[#79529b] focus:ring-2 focus:ring-[#79529b]/15';
const button =
    'inline-flex items-center justify-center gap-2 rounded-lg border border-slate-200 bg-white px-3 py-2 text-sm font-semibold text-slate-700 hover:bg-slate-50 disabled:opacity-50';
const primary =
    'inline-flex items-center justify-center gap-2 rounded-lg bg-[#79529b] px-4 py-2.5 text-sm font-semibold text-white hover:bg-[#68438a] disabled:opacity-50';
const colors: Record<AgendaStatus, string> = {
    programada: 'bg-sky-50 text-sky-900 border-sky-200',
    pospuesta: 'bg-amber-50 text-amber-900 border-amber-200',
    cancelada: 'bg-red-50 text-red-900 border-red-200',
    realizada: 'bg-emerald-50 text-emerald-900 border-emerald-200',
};
const blank = (day: string, nowLocal: string): Form => ({
    sector_id: 0,
    activity_type_id: 0,
    scheduled_at: day === nowLocal.slice(0, 10) ? nowLocal : `${day}T09:00`,
    status: 'programada',
    municipality: '',
    place: '',
    street: '',
    street_number: '',
    neighborhood: '',
    liaison: '',
    description: '',
    agenda_note: '',
});
const fmtDay = (day: string, options: Intl.DateTimeFormatOptions) =>
    new Intl.DateTimeFormat('es-MX', { ...options, timeZone: 'UTC' }).format(new Date(`${day}T12:00:00Z`));
const normalize = (s: string) =>
    s
        .normalize('NFD')
        .replace(/[\u0300-\u036f]/g, '')
        .toLowerCase();
function Field({ label, error, children }: { label: string; error?: string; children: ReactNode }) {
    return (
        <label className="block space-y-1">
            <span className="text-xs font-semibold text-slate-600">{label}</span>
            {children}
            {error && <span className="block text-xs text-red-700">{error}</span>}
        </label>
    );
}
export default function Agenda({
    user,
    activities = [],
    sectors,
    types,
    municipalities = [],
    today,
    nowLocal,
    canCancelAgenda,
    canCreateActivities,
    canViewSettings,
    canManageSettings,
    status,
}: Props) {
    const [day, setDay] = useState(today);
    const [view, setView] = useState<View>('month');
    const [query, setQuery] = useState('');
    const [municipality, setMunicipality] = useState('');
    const [sector, setSector] = useState('');
    const [type, setType] = useState('');
    const [state, setState] = useState('');
    const [modal, setModal] = useState<{ mode: 'create' } | { mode: 'view' | 'edit'; row: Activity } | null>(null);
    const dialog = useRef<HTMLDialogElement>(null);
    const form = useForm<Form>(blank(today, nowLocal));
    const selected = modal && 'row' in modal ? modal.row : null;
    const edit = modal?.mode === 'edit';
    const days = calendarDays(day, view);
    const matching = activities
        .map((a) => ({ ...a, local: localDateTime(a.scheduled_at || a.activity_at) }))
        .filter(
            (a) =>
                a.local &&
                (!municipality || a.municipality === municipality) &&
                (!sector || String(a.sector_id) === sector) &&
                (!type || String(a.activity_type_id) === type) &&
                (!state || a.status === state) &&
                normalize(`${a.id} ${a.activity_type_name} ${a.description} ${a.place}`).includes(
                    normalize(query.trim()),
                ),
        )
        .sort((a, b) => a.local.localeCompare(b.local) || a.id - b.id);
    const period = matching.filter((a) =>
        view === 'month' ? a.local.slice(0, 7) === day.slice(0, 7) : days.includes(a.local.slice(0, 10)),
    );
    const selectedDay = matching.filter((a) => a.local.slice(0, 10) === day);
    const overdue = matching.filter((a) => pending(a.status) && a.local < nowLocal);
    const upcoming = matching.filter((a) => pending(a.status) && a.local >= nowLocal).slice(0, 8);
    const counts = Object.keys(statusLabels).map((k) => ({
        status: k as AgendaStatus,
        total: period.filter((a) => a.status === k).length,
    }));
    useEffect(() => {
        if (modal && !dialog.current?.open) dialog.current?.showModal();
        else if (!modal && dialog.current?.open) dialog.current.close();
    }, [modal]);
    function move(n: number) {
        setDay((d) => (view === 'month' ? shiftMonth(d, n) : shiftDay(d, n * (view === 'week' ? 7 : 1))));
    }
    function create(d = day) {
        if (!canCreateActivities || form.processing) return;
        form.clearErrors();
        form.setData(blank(d < today ? today : d, nowLocal));
        setModal({ mode: 'create' });
    }
    function show(a: Activity) {
        if (form.processing) return;
        form.clearErrors();
        setModal({ mode: 'view', row: a });
    }
    function editActivity(a: Activity) {
        if (!a.can_edit || a.status === 'realizada') return;
        form.clearErrors();
        form.setData({
            sector_id: a.sector_id,
            activity_type_id: a.activity_type_id,
            scheduled_at: localDateTime(a.scheduled_at || a.activity_at),
            status: a.status,
            municipality: a.municipality,
            place: a.place,
            street: a.street ?? '',
            street_number: a.street_number ?? '',
            neighborhood: a.neighborhood ?? '',
            liaison: a.liaison ?? '',
            description: a.description,
            agenda_note: a.agenda_note ?? '',
        });
        setModal({ mode: 'edit', row: a });
    }
    function close() {
        if (!form.processing) {
            setModal(null);
            form.clearErrors();
        }
    }
    function save(e: FormEvent<HTMLFormElement>) {
        e.preventDefault();
        if (form.processing) return;
        const options = {
            preserveScroll: true,
            onSuccess: () => {
                setDay(form.data.scheduled_at.slice(0, 10));
                setModal(null);
                form.reset();
            },
        };
        if (edit && selected?.can_edit) form.put(`/activities/agenda/${selected.id}`, options);
        else if (modal?.mode === 'create' && canCreateActivities) form.post('/activities/agenda', options);
    }
    function reset() {
        setQuery('');
        setMunicipality('');
        setSector('');
        setType('');
        setState('');
    }
    function card(a: Activity & { local: string }) {
        return (
            <button
                key={a.id}
                type="button"
                onClick={() => show(a)}
                className="flex w-full items-start gap-3 rounded-lg border border-slate-200 bg-white p-3 text-left hover:border-[#79529b] min-w-0"
            >
                <span className="mt-1 text-sm font-bold text-[#79529b] tabular-nums">{a.local.slice(11, 16)}</span>
                <span className="min-w-0 flex-1">
                    <strong className="block break-words text-sm text-[#152238]">{a.activity_type_name}</strong>
                    <span className="block text-xs text-slate-500 mt-1">
                        {a.local.slice(0, 10)} · {a.municipality} · {a.place}
                    </span>
                    <span className="block text-xs text-slate-500 mt-1">Folio {a.id}</span>
                </span>
                <span className={`rounded-full border px-2 py-1 text-[10px] font-semibold ${colors[a.status]}`}>
                    {statusLabels[a.status]}
                </span>
            </button>
        );
    }
    const optionList = (opts: Option[] | null, current: number) =>
        (opts ?? [])
            .filter((o) => o.is_active || o.id === current)
            .map((o) => (
                <option key={o.id} value={o.id}>
                    {o.name}
                    {!o.is_active ? ' (inactivo)' : ''}
                </option>
            ));
    return (
        <AppLayout
            user={user}
            title="Agenda de actividades"
            canViewSettings={canViewSettings}
            canManageSettings={canManageSettings}
        >
            <Head title="Agenda institucional" />
            <div className="mx-auto max-w-[1440px] space-y-5 px-4 py-8 sm:px-6 lg:px-10">
                <section className="rounded-xl bg-[#152238] p-7 text-white sm:p-10">
                    <div className="flex flex-wrap items-center justify-between gap-4">
                        <div>
                            <p className="text-xs font-semibold uppercase tracking-widest text-[#c4a9e0]">
                                Planeación institucional
                            </p>
                            <h1 className="mt-2 text-3xl font-bold">Agenda de actividades</h1>
                            <p className="mt-2 text-sm text-slate-300">
                                Programa, reprograma y registra la realización. Las citas pendientes no forman parte del
                                POA de ejecución.
                            </p>
                        </div>
                        {canCreateActivities && (
                            <button className={primary} onClick={() => create()}>
                                <Icon name="plus" /> Programar actividad
                            </button>
                        )}
                    </div>
                </section>
                {status && (
                    <p role="status" className="rounded-lg bg-emerald-50 p-3 text-sm text-emerald-800">
                        {status}
                    </p>
                )}
                <div className="grid grid-cols-2 gap-3 lg:grid-cols-5">
                    {counts.map((c) => (
                        <button
                            key={c.status}
                            onClick={() => setState(state === c.status ? '' : c.status)}
                            className={`rounded-xl border p-4 text-left ${colors[c.status]}`}
                        >
                            <span className="text-xs font-semibold">{statusLabels[c.status]} · periodo</span>
                            <strong className="block text-2xl tabular-nums">{c.total}</strong>
                        </button>
                    ))}
                    <button
                        className="rounded-xl border border-red-200 bg-white p-4 text-left text-red-800"
                        onClick={() => {
                            if (overdue.length) {
                                setDay(overdue[0].local.slice(0, 10));
                                setView('day');
                            }
                        }}
                    >
                        <span className="text-xs font-semibold">Pendientes vencidas</span>
                        <strong className="block text-2xl">{overdue.length}</strong>
                    </button>
                </div>
                <section className="rounded-xl border border-slate-200 bg-white p-5">
                    <div className="flex flex-wrap items-center justify-between gap-2">
                        <h2 className="font-bold">Filtros de agenda</h2>
                        <button className={button} onClick={reset}>
                            Limpiar filtros
                        </button>
                    </div>
                    <div className="mt-3 grid gap-3 sm:grid-cols-2 lg:grid-cols-4">
                        <Field label="Buscar">
                            <input
                                className={field}
                                type="search"
                                value={query}
                                onChange={(e) => setQuery(e.target.value)}
                                placeholder="Folio, actividad o lugar"
                            />
                        </Field>
                        <Field label="Municipio">
                            <select
                                className={field}
                                value={municipality}
                                onChange={(e) => setMunicipality(e.target.value)}
                            >
                                <option value="">Todos</option>
                                {[...municipalities]
                                    .sort((a, b) => a.localeCompare(b, 'es'))
                                    .map((m) => (
                                        <option key={m}>{m}</option>
                                    ))}
                            </select>
                        </Field>
                        <Field label="Sector">
                            <select className={field} value={sector} onChange={(e) => setSector(e.target.value)}>
                                <option value="">Todos</option>
                                {(sectors ?? []).map((o) => (
                                    <option key={o.id} value={o.id}>
                                        {o.name}
                                    </option>
                                ))}
                            </select>
                        </Field>
                        <Field label="Tipo">
                            <select className={field} value={type} onChange={(e) => setType(e.target.value)}>
                                <option value="">Todos</option>
                                {(types ?? []).map((o) => (
                                    <option key={o.id} value={o.id}>
                                        {o.name}
                                    </option>
                                ))}
                            </select>
                        </Field>
                        <Field label="Estado">
                            <select className={field} value={state} onChange={(e) => setState(e.target.value)}>
                                <option value="">Todos</option>
                                {Object.entries(statusLabels).map(([k, v]) => (
                                    <option key={k} value={k}>
                                        {v}
                                    </option>
                                ))}
                            </select>
                        </Field>
                    </div>
                </section>
                <section className="overflow-hidden rounded-xl border border-slate-200 bg-white">
                    <div className="flex flex-wrap items-center justify-between gap-3 border-b border-slate-200 p-4">
                        <div className="flex flex-wrap items-center gap-2">
                            <button className={button} onClick={() => move(-1)} aria-label="Periodo anterior">
                                ‹
                            </button>
                            <button className={button} onClick={() => setDay(today)}>
                                Hoy
                            </button>
                            <button className={button} onClick={() => move(1)} aria-label="Periodo siguiente">
                                ›
                            </button>
                            <h2 className="font-bold capitalize">
                                {fmtDay(
                                    day,
                                    view === 'month'
                                        ? { month: 'long', year: 'numeric' }
                                        : { day: 'numeric', month: 'long', year: 'numeric' },
                                )}
                            </h2>
                        </div>
                        <div className="flex flex-wrap gap-2">
                            <input
                                aria-label="Ir a fecha"
                                type="date"
                                min="1900-01-01"
                                max="9998-12-31"
                                className={field + ' !w-auto'}
                                value={day}
                                onChange={(e) => {
                                    if (e.target.value) setDay(e.target.value);
                                }}
                            />
                            {(['month', 'week', 'day'] as const).map((v, i) => (
                                <button key={v} className={view === v ? primary : button} onClick={() => setView(v)}>
                                    {['Mes', 'Semana', 'Día'][i]}
                                </button>
                            ))}
                        </div>
                    </div>
                    {view === 'day' ? (
                        <div className="space-y-2 p-4">
                            {selectedDay.length ? (
                                selectedDay.map(card)
                            ) : (
                                <p className="p-8 text-center text-sm text-slate-500">Sin actividades en esta fecha.</p>
                            )}
                        </div>
                    ) : (
                        <div className="overflow-x-auto">
                            <div className="min-w-[700px]">
                                <div className="grid grid-cols-7 bg-slate-50">
                                    {['Lunes', 'Martes', 'Miércoles', 'Jueves', 'Viernes', 'Sábado', 'Domingo'].map(
                                        (d) => (
                                            <div
                                                key={d}
                                                className="p-2 text-center text-xs font-semibold text-slate-500"
                                            >
                                                {d}
                                            </div>
                                        ),
                                    )}
                                </div>
                                <div className="grid grid-cols-7">
                                    {days.map((d) => {
                                        const items = matching.filter((a) => a.local.slice(0, 10) === d);
                                        return (
                                            <div
                                                key={d}
                                                className={`min-h-[110px] min-w-0 border-b border-r border-slate-200 p-1.5 ${d === day ? 'bg-[#79529b]/10' : view === 'month' && d.slice(0, 7) !== day.slice(0, 7) ? 'bg-slate-50' : 'bg-white'}`}
                                            >
                                                <div className="flex items-center justify-between gap-1">
                                                    <button
                                                        className={`rounded-full px-2 py-1 text-xs font-semibold ${d === today ? 'bg-[#79529b] text-white' : 'text-slate-700 hover:bg-slate-200'}`}
                                                        onClick={() => setDay(d)}
                                                    >
                                                        {Number(d.slice(8))}
                                                    </button>
                                                    {canCreateActivities && d >= today && (
                                                        <button
                                                            className="rounded px-2 text-slate-500 hover:bg-slate-200"
                                                            aria-label={`Programar el ${d}`}
                                                            onClick={() => create(d)}
                                                        >
                                                            +
                                                        </button>
                                                    )}
                                                </div>
                                                <div className="mt-1 space-y-1">
                                                    {items.slice(0, view === 'week' ? 20 : 3).map((a) => (
                                                        <button
                                                            key={a.id}
                                                            onClick={() => show(a)}
                                                            title={`${a.local.slice(11, 16)} ${a.activity_type_name} · ${a.municipality}`}
                                                            className={`block w-full truncate rounded border px-1.5 py-1 text-left text-[11px] ${colors[a.status]}`}
                                                        >
                                                            <strong>{a.local.slice(11, 16)}</strong>{' '}
                                                            {a.activity_type_name}
                                                        </button>
                                                    ))}
                                                    {items.length > (view === 'week' ? 20 : 3) && (
                                                        <button
                                                            className="text-xs font-semibold text-[#79529b]"
                                                            onClick={() => {
                                                                setDay(d);
                                                                setView('day');
                                                            }}
                                                        >
                                                            +{items.length - (view === 'week' ? 20 : 3)} más
                                                        </button>
                                                    )}
                                                </div>
                                            </div>
                                        );
                                    })}
                                </div>
                            </div>
                        </div>
                    )}
                </section>
                <div className="grid gap-4 lg:grid-cols-2">
                    <section className="rounded-xl border bg-white p-4">
                        <h2 className="font-bold capitalize">
                            {fmtDay(day, { weekday: 'long', day: 'numeric', month: 'long' })}
                        </h2>
                        <div className="mt-3 space-y-2">
                            {selectedDay.length ? (
                                selectedDay.map(card)
                            ) : (
                                <p className="text-sm text-slate-500">No hay actividades para el día seleccionado.</p>
                            )}
                        </div>
                    </section>
                    <section className="rounded-xl border bg-white p-4">
                        <h2 className="font-bold">Próximas actividades pendientes</h2>
                        <div className="mt-3 space-y-2">
                            {upcoming.length ? (
                                upcoming.map(card)
                            ) : (
                                <p className="text-sm text-slate-500">No hay citas pendientes próximas.</p>
                            )}
                        </div>
                    </section>
                    {overdue.length > 0 && (
                        <section className="rounded-xl border border-red-200 bg-white p-4 lg:col-span-2">
                            <h2 className="font-bold text-red-800">
                                Actividades pendientes vencidas ({overdue.length})
                            </h2>
                            <p className="mt-1 text-xs text-slate-500">
                                Registra su realización, reprograma o cancela; no se consideran realizadas
                                automáticamente.
                            </p>
                            <div className="mt-3 grid gap-2 md:grid-cols-2">{overdue.slice(0, 20).map(card)}</div>
                            {overdue.length > 20 && (
                                <p className="mt-2 text-xs text-slate-500">
                                    Se muestran las primeras 20. Usa los filtros y el calendario para consultar las
                                    demás.
                                </p>
                            )}
                        </section>
                    )}
                </div>
            </div>
            <dialog
                ref={dialog}
                onCancel={(e) => {
                    e.preventDefault();
                    close();
                }}
                className="m-auto max-h-[90dvh] w-[calc(100%_-_2rem)] max-w-2xl overflow-y-auto rounded-xl bg-white p-0 shadow-2xl backdrop:bg-slate-950/60"
            >
                <header className="sticky top-0 z-10 flex justify-between gap-3 border-b bg-white p-5">
                    <h2 className="text-lg font-bold">
                        {modal?.mode === 'create'
                            ? 'Programar actividad'
                            : edit
                              ? 'Editar agenda'
                              : 'Detalle de actividad agendada'}
                    </h2>
                    <button className={button} disabled={form.processing} onClick={close} aria-label="Cerrar">
                        <Icon name="close" />
                    </button>
                </header>
                {modal?.mode === 'view' && selected ? (
                    <div className="space-y-4 p-5">
                        <span
                            className={`rounded-full border px-3 py-1 text-xs font-semibold ${colors[selected.status]}`}
                        >
                            {statusLabels[selected.status]}
                        </span>
                        <h3 className="text-xl font-bold">{selected.activity_type_name}</h3>
                        <p className="text-sm text-slate-600">
                            {localDateTime(selected.scheduled_at || selected.activity_at).replace('T', ' ')} ·{' '}
                            {selected.municipality} · {selected.place}
                        </p>
                        <p className="text-sm text-slate-600">
                            {selected.sector_name} · Folio {selected.id}
                        </p>
                        <p className="whitespace-pre-wrap break-words text-sm">{selected.description}</p>
                        {selected.liaison && <p className="text-sm">Enlace: {selected.liaison}</p>}
                        {selected.agenda_note && (
                            <p className="rounded-lg bg-slate-50 p-3 text-sm">
                                Observaciones de agenda: {selected.agenda_note}
                            </p>
                        )}
                        {selected.status === 'realizada' && (
                            <p className="text-sm text-emerald-800">
                                Realizada el {localDateTime(selected.activity_at).replace('T', ' ')}. Sus resultados ya
                                forman parte del registro de ejecución.
                            </p>
                        )}
                        <div className="flex flex-wrap justify-end gap-2">
                            {selected.can_edit && selected.status !== 'realizada' && (
                                <button className={button} onClick={() => editActivity(selected)}>
                                    Editar / reprogramar / cancelar
                                </button>
                            )}
                            {selected.can_complete && pending(selected.status) && (
                                <Link href={`/activities?complete_activity=${selected.id}`} className={primary}>
                                    Registrar realización
                                </Link>
                            )}
                            {selected.status === 'realizada' && (
                                <Link href="/activities" className={button}>
                                    Ver listado de realizadas
                                </Link>
                            )}
                            <button className={button} onClick={close}>
                                Cerrar
                            </button>
                        </div>
                    </div>
                ) : (
                    modal && (
                        <form onSubmit={save} className="space-y-4 p-5">
                            <fieldset disabled={form.processing} className="space-y-4">
                                <div className="grid gap-3 sm:grid-cols-2">
                                    <Field label="Fecha y hora programadas *" error={form.errors.scheduled_at}>
                                        <input
                                            required
                                            className={field}
                                            type="datetime-local"
                                            value={form.data.scheduled_at}
                                            onChange={(e) => form.setData('scheduled_at', e.target.value)}
                                        />
                                    </Field>
                                    {edit && (
                                        <Field label="Estado" error={form.errors.status}>
                                            <select
                                                className={field}
                                                value={form.data.status}
                                                onChange={(e) => form.setData('status', e.target.value as AgendaStatus)}
                                            >
                                                {(['programada', 'pospuesta', 'cancelada'] as const)
                                                    .filter(
                                                        (k) =>
                                                            canCancelAgenda ||
                                                            (selected?.status === 'cancelada'
                                                                ? k === 'cancelada'
                                                                : k !== 'cancelada'),
                                                    )
                                                    .map((k) => (
                                                        <option key={k} value={k}>
                                                            {statusLabels[k]}
                                                        </option>
                                                    ))}
                                            </select>
                                        </Field>
                                    )}
                                    <Field label="Sector *" error={form.errors.sector_id}>
                                        <select
                                            required
                                            className={field}
                                            value={form.data.sector_id || ''}
                                            onChange={(e) => form.setData('sector_id', Number(e.target.value))}
                                        >
                                            <option value="">Seleccionar</option>
                                            {optionList(sectors, selected?.sector_id ?? 0)}
                                        </select>
                                    </Field>
                                    <Field label="Tipo de actividad *" error={form.errors.activity_type_id}>
                                        <select
                                            required
                                            className={field}
                                            value={form.data.activity_type_id || ''}
                                            onChange={(e) => form.setData('activity_type_id', Number(e.target.value))}
                                        >
                                            <option value="">Seleccionar</option>
                                            {optionList(types, selected?.activity_type_id ?? 0)}
                                        </select>
                                    </Field>
                                    <Field label="Municipio *" error={form.errors.municipality}>
                                        <select
                                            required
                                            className={field}
                                            value={form.data.municipality}
                                            onChange={(e) => form.setData('municipality', e.target.value)}
                                        >
                                            <option value="">Seleccionar</option>
                                            {municipalities.map((m) => (
                                                <option key={m}>{m}</option>
                                            ))}
                                        </select>
                                    </Field>
                                    <Field label="Lugar / institución *" error={form.errors.place}>
                                        <input
                                            required
                                            maxLength={500}
                                            className={field}
                                            value={form.data.place}
                                            onChange={(e) => form.setData('place', e.target.value)}
                                        />
                                    </Field>
                                    {(['street', 'street_number', 'neighborhood', 'liaison'] as const).map((k, i) => (
                                        <Field
                                            key={k}
                                            label={
                                                [
                                                    'Calle',
                                                    'Número exterior',
                                                    'Colonia o localidad',
                                                    'Enlace de vinculación',
                                                ][i]
                                            }
                                            error={form.errors[k]}
                                        >
                                            <input
                                                maxLength={[180, 40, 180, 255][i]}
                                                className={field}
                                                value={form.data[k]}
                                                onChange={(e) => form.setData(k, e.target.value)}
                                            />
                                        </Field>
                                    ))}
                                </div>
                                <Field label="Descripción de la actividad prevista *" error={form.errors.description}>
                                    <textarea
                                        required
                                        rows={4}
                                        maxLength={10000}
                                        className={field}
                                        value={form.data.description}
                                        onChange={(e) => form.setData('description', e.target.value)}
                                    />
                                </Field>
                                <Field
                                    label={
                                        form.data.status === 'cancelada' || form.data.status === 'pospuesta'
                                            ? 'Motivo del cambio de estado *'
                                            : 'Observaciones de agenda'
                                    }
                                    error={form.errors.agenda_note}
                                >
                                    <textarea
                                        required={form.data.status === 'cancelada' || form.data.status === 'pospuesta'}
                                        rows={3}
                                        maxLength={500}
                                        className={field}
                                        value={form.data.agenda_note}
                                        onChange={(e) => form.setData('agenda_note', e.target.value)}
                                    />
                                </Field>
                                <p className="text-xs text-slate-500">
                                    Horario del centro de México. No se solicitan asistentes, ubicación GPS ni
                                    evidencias hasta registrar la realización.
                                </p>
                            </fieldset>
                            {Object.values(form.errors).length > 0 && (
                                <div role="alert" className="rounded bg-red-50 p-3 text-sm text-red-800">
                                    {Object.values(form.errors).map((v, i) => (
                                        <p key={i}>{v}</p>
                                    ))}
                                </div>
                            )}
                            <div className="flex justify-end gap-2">
                                <button type="button" className={button} disabled={form.processing} onClick={close}>
                                    Cerrar
                                </button>
                                <button type="submit" className={primary} disabled={form.processing}>
                                    {form.processing ? 'Guardando…' : 'Guardar agenda'}
                                </button>
                            </div>
                        </form>
                    )
                )}
            </dialog>
        </AppLayout>
    );
}
