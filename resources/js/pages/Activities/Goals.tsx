import { Head, router, useForm } from '@inertiajs/react';
import { useState } from 'react';
import type { FormEvent, ReactNode } from 'react';
import AppLayout, { Icon } from '../../layouts/AppLayout';
import type { User } from '../../layouts/AppLayout';

type Metric = 'activities' | 'attendees' | 'children' | 'students' | 'municipalities';
type Form = { title: string; description: string; metric: Metric; target: number; start_date: string; end_date: string; municipality: string; sector_id: number; activity_type_id: number };
type Goal = Form & { id: number; actual: number; archived: boolean };
type Option = { id: number; name: string; is_active: boolean };
type Props = { user: User; goals: Goal[] | null; year: number; today: string; sectors: Option[] | null; types: Option[] | null; municipalities: string[]; canCreate: boolean; canEdit: boolean; canArchive: boolean; canViewSettings: boolean; canManageSettings: boolean; status?: string };
const metrics: Record<Metric, string> = { activities: 'Actividades realizadas', attendees: 'Asistencias registradas', children: 'Niños registrados', students: 'Alumnos registrados', municipalities: 'Municipios distintos atendidos' };
const field = 'w-full rounded-lg border border-slate-300 bg-white px-3 py-2.5 text-sm outline-none focus:border-[#79529b] focus:ring-2 focus:ring-[#79529b]/15';
const button = 'inline-flex items-center justify-center gap-2 rounded-lg border border-slate-200 bg-white px-3 py-2.5 text-sm font-semibold hover:bg-slate-50 disabled:opacity-50';
const primary = 'inline-flex items-center justify-center gap-2 rounded-lg bg-[#79529b] px-4 py-2.5 text-sm font-semibold text-white hover:bg-[#674387] disabled:opacity-50';
const num = (n: number) => n.toLocaleString('es-MX');
const blank = (year: number): Form => ({ title: '', description: '', metric: 'activities', target: 1, start_date: `${year}-01-01`, end_date: `${year}-12-31`, municipality: '', sector_id: 0, activity_type_id: 0 });
function progress(g: Goal) { return 100 * g.actual / g.target; }
function state(g: Goal, today: string) {
    if (g.archived) return 'Archivada';
    if (g.actual >= g.target) return 'Cumplida';
    if (today < g.start_date) return 'Futura';
    if (today > g.end_date) return 'Vencida';
    const duration = Date.parse(g.end_date) - Date.parse(g.start_date) + 86400000;
    const elapsed = Date.parse(today) - Date.parse(g.start_date) + 86400000;
    return progress(g) >= 100 * elapsed / duration ? 'En ritmo' : 'Con rezago';
}
const tones: Record<string,string> = { Archivada:'bg-slate-100 text-slate-600', Cumplida:'bg-emerald-100 text-emerald-800', Futura:'bg-blue-100 text-blue-800', Vencida:'bg-red-100 text-red-800', 'En ritmo':'bg-emerald-100 text-emerald-800', 'Con rezago':'bg-amber-100 text-amber-900' };
function Field({ label, children, error }: { label: string; children: ReactNode; error?: string }) { return <label className="block space-y-1"><span className="text-xs font-semibold text-slate-600">{label}</span>{children}{error && <span className="block text-xs text-red-700">{error}</span>}</label>; }
export default function Goals({ user, goals, year, today, sectors, types, municipalities, canCreate, canEdit, canArchive, canViewSettings, canManageSettings, status }: Props) {
    const rows = goals ?? [];
    const [filter, setFilter] = useState('');
    const [metric, setMetric] = useState('');
    const [city, setCity] = useState('');
    const [query, setQuery] = useState('');
    const [selectedYear, setSelectedYear] = useState(String(year));
    const [modal, setModal] = useState<'new' | Goal | null>(null);
    const [archive, setArchive] = useState<Goal | null>(null);
    const [busy, setBusy] = useState(false);
    const form = useForm<Form>(blank(year));
    const filtered = rows.filter(g => (!filter || state(g,today) === filter) && (!metric || g.metric === metric) && (!city || g.municipality === city) && (!query || `${g.title} ${g.description}`.toLocaleLowerCase('es-MX').includes(query.toLocaleLowerCase('es-MX'))));
    const active = filtered.filter(g=>!g.archived);
    const cards = [['Metas no archivadas', active.length], ['Cumplidas', active.filter(g=>state(g,today)==='Cumplida').length], ['Con rezago',active.filter(g=>state(g,today)==='Con rezago').length], ['Vencidas sin cumplir',active.filter(g=>state(g,today)==='Vencida').length]] as const;
    function open(g?: Goal) {
        if (g ? !canEdit || g.archived : !canCreate) return;
        form.clearErrors();
        form.setData(g ? {title:g.title,description:g.description,metric:g.metric,target:g.target,start_date:g.start_date,end_date:g.end_date,municipality:g.municipality,sector_id:g.sector_id,activity_type_id:g.activity_type_id} : blank(year));
        setModal(g ?? 'new');
    }
    function setPeriod(kind: string) {
        if (kind === 'year') { form.setData({...form.data,start_date:`${year}-01-01`,end_date:`${year}-12-31`}); return; }
        const month = Number(today.slice(5,7));
        const first = kind === 'quarter' ? Math.floor((month-1)/3)*3+1 : month;
        const last = kind === 'quarter' ? first+2 : first;
        const pad = (n:number)=>String(n).padStart(2,'0');
        const days = new Date(Date.UTC(year,last,0)).getUTCDate();
        form.setData({...form.data,start_date:`${year}-${pad(first)}-01`,end_date:`${year}-${pad(last)}-${days}`});
    }
    function save(e: FormEvent<HTMLFormElement>) {
        e.preventDefault(); if (!modal || form.processing) return;
        const options = { preserveScroll: true, onSuccess:()=>setModal(null) };
        if(modal==='new') form.post('/activities/goals',options); else form.put(`/activities/goals/${modal.id}`,options);
    }
    function archiveGoal() {
        if(!archive || !canArchive || busy) return;
        setBusy(true);router.delete(`/activities/goals/${archive.id}`,{preserveScroll:true,onSuccess:()=>setArchive(null),onFinish:()=>setBusy(false)});
    }
    const opts=(list:Option[]|null, selected:number)=>(list??[]).filter(o=>o.is_active||o.id===selected).map(o=><option key={o.id} value={o.id}>{o.name}{o.is_active?'':' (inactivo)'}</option>);
    return <AppLayout user={user} title="Metas y cumplimiento del POA" canViewSettings={canViewSettings} canManageSettings={canManageSettings}><Head title="Metas y cumplimiento del POA"/>
        <div className="mx-auto max-w-7xl space-y-5 px-4 py-6 sm:px-8">
            <section className="rounded-xl bg-[#152238] p-7 text-white sm:p-9"><div className="flex flex-wrap items-center justify-between gap-4"><div><p className="text-xs font-bold uppercase tracking-widest text-[#c4a9e0]">Planeación y evaluación institucional</p><h1 className="mt-2 text-3xl font-bold">Metas y cumplimiento del POA</h1><p className="mt-2 text-sm text-slate-300">Avance automático sobre las actividades realizadas · Corte: {today}</p></div>{canCreate&&<button type="button" className={primary} onClick={()=>open()}><Icon name="plus"/> Nueva meta</button>}</div></section>
            {status&&<p role="status" className="rounded-lg border border-emerald-200 bg-emerald-50 p-3 text-sm text-emerald-800">{status}</p>}
            <section className="rounded-xl border border-slate-200 bg-white p-5"><div className="grid gap-3 sm:grid-cols-2 xl:grid-cols-5"><form className="flex items-end gap-2" onSubmit={e=>{e.preventDefault();router.get('/activities/goals',{year:selectedYear},{preserveState:false});}}><Field label="Ejercicio"><input type="number" required min={1900} max={9998} value={selectedYear} onChange={e=>setSelectedYear(e.target.value)} className={field}/></Field><button className={button}>Ir</button></form><Field label="Buscar"><input className={field} value={query} onChange={e=>setQuery(e.target.value)} placeholder="Nombre de la meta"/></Field><Field label="Indicador"><select className={field} value={metric} onChange={e=>setMetric(e.target.value)}><option value="">Todos</option>{Object.entries(metrics).map(([k,v])=><option key={k} value={k}>{v}</option>)}</select></Field><Field label="Estado"><select className={field} value={filter} onChange={e=>setFilter(e.target.value)}><option value="">Todos</option>{Object.keys(tones).map(s=><option key={s}>{s}</option>)}</select></Field><Field label="Municipio de la meta"><select className={field} value={city} onChange={e=>setCity(e.target.value)}><option value="">Todos</option>{municipalities.map(m=><option key={m}>{m}</option>)}</select></Field></div><div className="mt-3 flex justify-between text-xs text-slate-500"><span>{filtered.length} metas encontradas</span><button type="button" onClick={()=>{setFilter('');setMetric('');setCity('');setQuery('');}} className="font-semibold text-[#79529b]">Limpiar filtros</button></div></section>
            <div className="grid grid-cols-2 gap-3 lg:grid-cols-4">{cards.map(([label,value])=><div key={label} className="rounded-xl border border-slate-200 bg-white p-5"><p className="text-xs font-semibold text-slate-500">{label}</p><p className="mt-2 text-3xl font-bold tabular-nums text-[#152238]">{num(value)}</p></div>)}</div>
            <section className="rounded-xl border border-slate-200 bg-white p-5"><h2 className="text-lg font-bold">Seguimiento por objetivo</h2><p className="mt-1 text-xs text-slate-500">Las metas pueden solaparse: no se suman sus resultados. Las asistencias no representan personas únicas. El ritmo de cumplimiento es una referencia lineal.</p><div className="mt-4 space-y-3">{filtered.map(g=>{const s=state(g,today);return <article key={g.id} className="rounded-lg border border-slate-200 p-4"><div className="flex flex-wrap items-start justify-between gap-3"><div className="min-w-0 flex-1"><h3 className="break-words font-bold text-[#152238]">{g.title}</h3><p className="mt-1 text-xs text-slate-600">{metrics[g.metric]} · {g.start_date} al {g.end_date}</p><p className="mt-1 text-xs text-slate-500">{g.municipality||'Todo el estado'} · {(sectors??[]).find(o=>o.id===g.sector_id)?.name||'Todos los sectores'} · {(types??[]).find(o=>o.id===g.activity_type_id)?.name||'Todos los tipos'}</p>{g.description&&<p className="mt-2 whitespace-pre-wrap break-words text-sm text-slate-600">{g.description}</p>}</div><span className={`rounded-full px-3 py-1 text-xs font-semibold ${tones[s]}`}>{s}</span></div><div className="mt-4 flex items-end justify-between gap-2"><div><strong className="text-2xl tabular-nums">{num(g.actual)}</strong><span className="text-sm text-slate-500"> / {num(g.target)}</span></div><strong className="text-lg tabular-nums text-[#79529b]">{progress(g).toFixed(1)}%</strong></div><div role="progressbar" aria-label={g.title} aria-valuenow={Math.min(100,progress(g))} aria-valuemin={0} aria-valuemax={100} className="mt-2 h-3 overflow-hidden rounded-full bg-slate-100"><div style={{width:`${Math.min(100,progress(g))}%`}} className={`h-full rounded-full ${s==='Cumplida'?'bg-emerald-600':s==='Vencida'?'bg-red-600':s==='Con rezago'?'bg-amber-500':'bg-[#79529b]'}`}/></div><div className="mt-3 flex flex-wrap items-center justify-between gap-2"><span className="text-xs text-slate-500">{g.actual>=g.target?`Excedente: ${num(g.actual-g.target)}`:`Pendientes: ${num(g.target-g.actual)}`}</span>{!g.archived&&<div className="flex gap-2">{canEdit&&<button type="button" className={button} onClick={()=>open(g)}>Editar</button>}{canArchive&&<button type="button" className={button} onClick={()=>setArchive(g)}>Archivar</button>}</div>}</div></article>;})}{!filtered.length&&<p className="py-10 text-center text-sm text-slate-500">No hay metas para los filtros seleccionados.</p>}</div></section>
        </div>
        {modal&&<div className="fixed inset-0 z-50 flex items-center justify-center bg-black/50 p-4"><section role="dialog" aria-modal="true" aria-label="Configurar meta" className="max-h-[90vh] w-full max-w-2xl overflow-y-auto rounded-xl bg-white p-5 shadow-xl"><h2 className="text-xl font-bold">{modal==='new'?'Nueva meta':'Editar meta'}</h2><form onSubmit={save} className="mt-4 space-y-4"><fieldset className="space-y-4" disabled={form.processing}><Field label="Nombre de la meta" error={form.errors.title}><input className={field} required maxLength={180} value={form.data.title} onChange={e=>form.setData('title',e.target.value)}/></Field><Field label="Descripción" error={form.errors.description}><textarea className={field} rows={3} maxLength={1000} value={form.data.description} onChange={e=>form.setData('description',e.target.value)}/></Field><div className="grid gap-3 sm:grid-cols-2"><Field label="Indicador" error={form.errors.metric}><select className={field} value={form.data.metric} onChange={e=>form.setData('metric',e.target.value as Metric)}>{Object.entries(metrics).map(([k,v])=><option key={k} value={k}>{v}</option>)}</select></Field><Field label="Cantidad objetivo" error={form.errors.target}><input type="number" min={1} max={1000000000} required className={field} value={form.data.target||''} onChange={e=>form.setData('target',Number(e.target.value))}/></Field></div><div className="flex flex-wrap gap-2">{[['month','Mes de referencia'],['quarter','Trimestre de referencia'],['year','Año seleccionado']].map(([k,v])=><button key={k} type="button" className={button} onClick={()=>setPeriod(k)}>{v}</button>)}</div><div className="grid gap-3 sm:grid-cols-2"><Field label="Desde" error={form.errors.start_date}><input type="date" required className={field} value={form.data.start_date} onChange={e=>form.setData('start_date',e.target.value)}/></Field><Field label="Hasta (inclusive)" error={form.errors.end_date}><input type="date" required min={form.data.start_date} className={field} value={form.data.end_date} onChange={e=>form.setData('end_date',e.target.value)}/></Field></div><div className="grid gap-3 sm:grid-cols-3"><Field label="Municipio" error={form.errors.municipality}><select className={field} value={form.data.municipality} onChange={e=>form.setData('municipality',e.target.value)}><option value="">Todo el estado</option>{municipalities.map(m=><option key={m}>{m}</option>)}</select></Field><Field label="Sector" error={form.errors.sector_id}><select className={field} value={form.data.sector_id} onChange={e=>form.setData('sector_id',Number(e.target.value))}><option value={0}>Todos</option>{opts(sectors,form.data.sector_id)}</select></Field><Field label="Tipo de actividad" error={form.errors.activity_type_id}><select className={field} value={form.data.activity_type_id} onChange={e=>form.setData('activity_type_id',Number(e.target.value))}><option value={0}>Todos</option>{opts(types,form.data.activity_type_id)}</select></Field></div></fieldset>{Object.values(form.errors).length>0&&<p role="alert" className="text-sm text-red-700">{Object.values(form.errors).join(' · ')}</p>}<div className="flex justify-end gap-2"><button type="button" disabled={form.processing} className={button} onClick={()=>setModal(null)}>Cerrar</button><button disabled={form.processing} className={primary}>{form.processing?'Guardando…':'Guardar meta'}</button></div></form></section></div>}
        {archive&&<div className="fixed inset-0 z-50 flex items-center justify-center bg-black/50 p-4"><section role="dialog" aria-modal="true" aria-label="Archivar meta" className="w-full max-w-md rounded-xl bg-white p-5"><h2 className="text-xl font-bold">Archivar meta</h2><p className="mt-2 text-sm">¿Archivar {archive.title}? Se conservará en el historial y seguirá mostrando el cálculo actualizado de resultados.</p><div className="mt-4 flex justify-end gap-2"><button disabled={busy} className={button} onClick={()=>setArchive(null)}>Cancelar</button><button disabled={busy} className={primary} onClick={archiveGoal}>Archivar</button></div></section></div>}
    </AppLayout>;
}
