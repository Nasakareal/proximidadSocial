import Resguardos from '../../../components/Resguardos';
import { Head, Link } from '@inertiajs/react';
import { useEffect, useState } from 'react';
import type { FormEvent } from 'react';
import AppLayout, { Icon } from '../../../layouts/AppLayout';
import type { User } from '../../../layouts/AppLayout';

type Form = { tipo: string; clase: string; marca: string; modelo: string; matricula: string; calibre: string; cargadores_cantidad: number; cartuchos_cantidad: number; observaciones: string; revision: number };
type Row = Form & { id: number; estatus: string };
type Props = { user: User; canViewSettings: boolean; grants: Record<string, boolean> };
const base = '/settings/armamentos';
const panel = 'rounded-xl border border-slate-200 bg-white p-4 shadow-sm sm:p-6';
const field = 'w-full rounded-lg border border-slate-300 bg-white px-3 py-2.5 text-sm focus:border-[#79529b] focus:outline-none';
const button = 'rounded-lg border border-slate-300 bg-white px-3 py-2 text-sm font-semibold disabled:opacity-50';
const primary = 'rounded-lg bg-[#79529b] px-4 py-2.5 text-sm font-semibold text-white disabled:opacity-50';
const empty: Form = { tipo:'', clase:'', marca:'', modelo:'', matricula:'', calibre:'', cargadores_cantidad:0, cartuchos_cantidad:0, observaciones:'', revision:0 };
const statuses = ['ACTIVO','INACTIVO','BAJA'];
const fields: { name: Exclude<keyof Form,'revision'>; label: string; max: number; required?: boolean }[] = [
 {name:'tipo',label:'Tipo',max:50,required:true}, {name:'clase',label:'Clase',max:80}, {name:'marca',label:'Marca',max:80}, {name:'modelo',label:'Modelo',max:80}, {name:'matricula',label:'Matrícula',max:80,required:true}, {name:'calibre',label:'Calibre',max:50}, {name:'cargadores_cantidad',label:'Cantidad de cargadores',max:2147483647}, {name:'cartuchos_cantidad',label:'Cantidad de cartuchos',max:2147483647}, {name:'observaciones',label:'Observaciones',max:4000}
];
async function request<T>(path: string, method = 'GET', data?: unknown, signal?: AbortSignal): Promise<T> {
    const headers: Record<string, string> = { Accept: 'application/json' };
    if (method !== 'GET') {
        const cookie = document.cookie.split('; ').find(v => v.startsWith('XSRF-TOKEN='));
        if (cookie) headers['X-XSRF-TOKEN'] = decodeURIComponent(cookie.slice('XSRF-TOKEN='.length));
    }
    if (data !== undefined) headers['Content-Type'] = 'application/json';
    const res = await fetch(path, { method, headers, credentials: 'same-origin', cache: 'no-store', signal, body: data === undefined ? undefined : JSON.stringify(data) });
    if (!res.ok) { const info = await res.json().catch(() => null); throw new Error(info?.message ?? `Error HTTP ${res.status}.`); }
    if (!res.headers.get('content-type')?.includes('application/json')) throw new Error('Sesión no disponible. Recarga la página.');
    return res.json() as Promise<T>;
}

export default function Index({user,canViewSettings,grants:g}: Props) {
 const [rows,setRows]=useState<Row[]>([]), [count,setCount]=useState(0), [page,setPage]=useState(1), [version,setVersion]=useState(0);
 const [search,setSearch]=useState(''), [estatus,setEstatus]=useState(''), [filters,setFilters]=useState({search:'',estatus:''});
 const [detail,setDetail]=useState<Row|null>(null), [form,setForm]=useState<Form>(empty), [creating,setCreating]=useState(false), [editing,setEditing]=useState(false), [nextStatus,setNextStatus]=useState('ACTIVO');
 const [busy,setBusy]=useState(false), [loading,setLoading]=useState(false), [error,setError]=useState(''), [notice,setNotice]=useState('');
 const pages=Math.max(1,Math.ceil(count/25));
    useEffect(() => {
        const hash = window.location.hash.slice(1);
        if (!hash.startsWith('search=')) return;
        let term = '';
        try { term = new URLSearchParams(decodeURIComponent(hash)).get('search')?.trim().slice(0,100) ?? ''; } catch { return; }
        if (term) { setSearch(term); setFilters(d => ({...d,search:term})); setPage(1); }
        window.history.replaceState(window.history.state, '', window.location.pathname + window.location.search);
    }, []);
 useEffect(()=>{const c=new AbortController();setLoading(true);const q=new URLSearchParams({...filters,page:String(page)});request<{rows:Row[]|null;count:number}>(`${base}/list?${q}`,'GET',undefined,c.signal).then(v=>{if(c.signal.aborted)return;setRows(v.rows??[]);setCount(v.count);if(page>Math.max(1,Math.ceil(v.count/25)))setPage(Math.max(1,Math.ceil(v.count/25)));}).catch(e=>{if(!c.signal.aborted)setError((e as Error).message);}).finally(()=>{if(!c.signal.aborted)setLoading(false);});return()=>c.abort();},[filters,page,version]);
 async function action(fn:()=>Promise<void>){if(busy)return;setBusy(true);setError('');setNotice('');try{await fn();}catch(e){setError((e as Error).message);}finally{setBusy(false);}}
 async function load(id:number){const r=await request<Row>(`${base}/${id}`);setDetail(r);setForm(r);setNextStatus(r.estatus);setCreating(false);setEditing(false);}
 function close(){setDetail(null);setCreating(false);setEditing(false);}
 function create(){close();setForm({...empty});setCreating(true);setEditing(true);setError('');setNotice('');}
 function save(e:FormEvent){e.preventDefault();void action(async()=>{const out=await request<{id:number}>(creating?base:`${base}/${detail!.id}`,creating?'POST':'PUT',form);setVersion(v=>v+1);await load(out.id);setNotice('Ficha guardada.');});}
 function status(){if(!detail||nextStatus===detail.estatus||!window.confirm('¿Confirmar el cambio de estatus?'))return;const r=detail;void action(async()=>{await request(`${base}/${r.id}/status`,'PUT',{estatus:nextStatus,revision:r.revision});setVersion(v=>v+1);await load(r.id);setNotice('Estatus actualizado.');});}
 return <AppLayout user={user} title="Armamento" canViewSettings={canViewSettings}><Head title="Armamento"/><main className="mx-auto max-w-[1600px] space-y-5 p-4 sm:p-6">
 <header className="rounded-2xl bg-[#152238] p-6 text-white"><Link href="/settings" className="text-xs font-semibold uppercase tracking-widest text-[#c4a9e0]">Configuración / Recursos institucionales</Link><div className="mt-3 flex flex-wrap items-center justify-between gap-3"><div><h1 className="text-2xl font-bold">Armamento</h1><p className="mt-1 text-sm text-slate-300">Inventario administrativo institucional.</p></div>{g.crear&&<button className={primary} disabled={busy} onClick={create}><span className="flex items-center gap-2"><Icon name="plus"/>Nuevo registro</span></button>}</div></header>
 {error&&<p role="alert" className="rounded-lg bg-red-50 p-4 text-sm text-red-800">{error}</p>}{notice&&<p role="status" className="rounded-lg bg-emerald-50 p-4 text-sm text-emerald-800">{notice}</p>}
 {(creating||detail)&&<section className={`${panel} space-y-5`}><div className="flex flex-wrap items-center justify-between gap-2"><h2 className="text-xl font-bold">{creating?'Alta de armamento':`Ficha · ${detail!.matricula}`}</h2><button className={button} disabled={busy} onClick={close}>Cerrar ficha</button></div>
 {editing?<form onSubmit={save} className="space-y-4"><div className="grid gap-4 md:grid-cols-2 xl:grid-cols-3">{fields.map(f=><label key={f.name} className={`space-y-1 text-sm font-semibold ${f.name==='observaciones'?'md:col-span-2':''}`}>{f.label}{f.required?' *':''}{f.name==='tipo'?<select className={field} required value={form.tipo} onChange={e=>setForm({...form,tipo:e.target.value})}><option value="">Selecciona un tipo</option>{['ARMA CORTA','ARMA LARGA','OTRO'].map(t=><option key={t}>{t}</option>)}</select>:f.name==='observaciones'?<textarea className={field} maxLength={f.max} rows={3} value={form.observaciones} onChange={e=>setForm({...form,observaciones:e.target.value})}/>:f.name==='cargadores_cantidad'||f.name==='cartuchos_cantidad'?<input className={field} type="number" min={0} max={f.max} step={1} required value={form[f.name]} onChange={e=>setForm({...form,[f.name]:Number(e.target.value)})}/>:<input className={field} maxLength={f.max} required={f.required} value={form[f.name]} onChange={e=>setForm({...form,[f.name]:e.target.value})}/>}</label>)}</div><div className="flex gap-2"><button className={primary} disabled={busy}>Guardar ficha</button><button type="button" className={button} disabled={busy} onClick={()=>creating?close():setEditing(false)}>Cancelar</button></div></form>:detail&&<><div className="flex flex-wrap items-center gap-2"><span className="rounded-full bg-slate-100 px-3 py-1 text-sm font-semibold">{detail.estatus}</span>{g.editar&&<button className={primary} disabled={busy} onClick={()=>{setForm(detail);setEditing(true);}}>Editar ficha</button>}{g.estatus&&<><select aria-label="Nuevo estatus" className={button} value={nextStatus} onChange={e=>setNextStatus(e.target.value)}>{statuses.map(s=><option key={s}>{s}</option>)}</select><button className={button} disabled={busy||nextStatus===detail.estatus} onClick={status}>Cambiar estatus</button></>}</div><dl className="grid gap-3 md:grid-cols-2 xl:grid-cols-3">{fields.map(f=><div key={f.name} className="rounded-lg bg-slate-50 p-3"><dt className="text-xs font-semibold text-slate-500">{f.label}</dt><dd className="mt-1 whitespace-pre-wrap break-words text-sm">{detail[f.name]===''?'Sin registrar':detail[f.name]}</dd></div>)}</dl>{g.resguardos&&<Resguardos kind={2} scope={1} id={detail.id} inactive={detail.estatus!=='ACTIVO'}/>}</>}
 </section>}
 <section className={`${panel} space-y-4`}><div className="flex flex-wrap items-center justify-between gap-2"><div><h2 className="text-lg font-bold">Inventario</h2><p className="text-sm text-slate-500">{count} coincidencias</p></div><button className={button} onClick={()=>setVersion(v=>v+1)}>Actualizar</button></div><form className="grid gap-3 md:grid-cols-3" onSubmit={e=>{e.preventDefault();setPage(1);setFilters({search,estatus});}}><label className="space-y-1 text-sm font-semibold">Buscar<input className={field} maxLength={100} placeholder="Matrícula, marca o modelo" value={search} onChange={e=>setSearch(e.target.value)}/></label><label className="space-y-1 text-sm font-semibold">Estatus<select className={field} value={estatus} onChange={e=>setEstatus(e.target.value)}><option value="">Todos</option>{statuses.map(s=><option key={s}>{s}</option>)}</select></label><div className="flex items-end gap-2"><button className={primary}>Filtrar</button><button type="button" className={button} onClick={()=>{setSearch('');setEstatus('');setPage(1);setFilters({search:'',estatus:''});}}>Limpiar</button></div></form><div className="overflow-x-auto"><table className="w-full text-left text-sm"><thead className="bg-slate-100 text-slate-600"><tr>{['Matrícula','Tipo','Marca y modelo','Estatus',''].map((s,i)=><th key={i} className="px-3 py-3">{s}</th>)}</tr></thead><tbody>{!loading&&rows.map(r=><tr key={r.id} className="border-b border-slate-100"><td className="px-3 py-4 font-bold">{r.matricula}</td><td className="px-3 py-4">{r.tipo}</td><td className="px-3 py-4">{[r.marca,r.modelo].filter(Boolean).join(' ')||'—'}</td><td className="px-3 py-4">{r.estatus}</td><td className="px-3 py-4"><button className={button} disabled={busy} onClick={()=>void action(async()=>{close();await load(r.id);})}>Ver ficha</button></td></tr>)}</tbody></table>{loading?<p className="p-4 text-sm text-slate-500">Cargando…</p>:rows.length===0&&<p className="p-5 text-center text-sm text-slate-500">No hay registros.</p>}</div><div className="flex flex-wrap items-center justify-between gap-2"><span className="text-sm text-slate-500">Página {page} de {pages}</span><div className="flex gap-2"><button className={button} disabled={page<=1} onClick={()=>setPage(p=>p-1)}>Anterior</button><button className={button} disabled={page>=pages} onClick={()=>setPage(p=>p+1)}>Siguiente</button></div></div></section>
 </main></AppLayout>;
}
