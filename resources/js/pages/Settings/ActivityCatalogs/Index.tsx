import { Head, Link, useForm } from '@inertiajs/react';
import { useEffect, useState } from 'react';
import type { FormEvent } from 'react';
import AppLayout, { Icon } from '../../../layouts/AppLayout';
import type { User } from '../../../layouts/AppLayout';

interface CatalogRow {
    id: number;
    name: string;
    is_active: boolean;
    assigned_count: number;
}

type Kind = 'sectors' | 'types';
type Mode = 'view' | 'create' | 'edit' | 'delete';
interface Modal {
    mode: Mode;
    kind: Kind;
    target: CatalogRow | null;
}
interface Props {
    user: User;
    sectors: CatalogRow[];
    types: CatalogRow[];
    canViewSettings?: boolean;
    canManageSettings?: boolean;
    canCreate?: boolean;
    canEdit?: boolean;
    canDelete?: boolean;
    status?: string;
}

const baseUrl = '/settings/activity-catalogs';
const names = { sectors: 'Sectores', types: 'Tipos de actividad' };
const singular = { sectors: 'sector', types: 'tipo de actividad' };

function normalize(value: string) {
    return value.normalize('NFD').replace(/[\u0300-\u036f]/g, '').toLowerCase();
}

export default function Index({ user, sectors = [], types = [], canViewSettings = false, canManageSettings = false, canCreate = false, canEdit = false, canDelete = false, status }: Props) {
    const [kind, setKind] = useState<Kind>('sectors');
    const [search, setSearch] = useState('');
    const [filter, setFilter] = useState('all');
    const [page, setPage] = useState(1);
    const [menu, setMenu] = useState<number | null>(null);
    const [modal, setModal] = useState<Modal | null>(null);
    const form = useForm({ name: '', is_active: true });
    const records = kind === 'sectors' ? sectors : types;
    const filtered = records.filter(row => normalize(row.name).includes(normalize(search.trim())) && (filter === 'all' || (filter === 'active' ? row.is_active : !row.is_active)));
    const totalPages = Math.max(1, Math.ceil(filtered.length / 12));
    const currentPage = Math.min(page, totalPages);
    const visible = filtered.slice((currentPage - 1) * 12, currentPage * 12);

    useEffect(() => {
        function outside(event: MouseEvent) {
            if (!(event.target instanceof Element) || !event.target.closest('[data-catalog-menu]')) setMenu(null);
        }
        function escape(event: KeyboardEvent) {
            if (event.key === 'Escape') {
                setMenu(null);
                if (!form.processing) setModal(null);
            }
        }
        document.addEventListener('click', outside);
        document.addEventListener('keydown', escape);
        return () => {
            document.removeEventListener('click', outside);
            document.removeEventListener('keydown', escape);
        };
    }, [form.processing]);

    function changeKind(next: Kind) {
        setKind(next);
        setSearch('');
        setFilter('all');
        setPage(1);
        setMenu(null);
    }

    function openModal(mode: Mode, target: CatalogRow | null = null) {
        if (mode === 'create' && !canCreate) return;
        if (mode === 'edit' && (!canEdit || !target)) return;
        if (mode === 'delete' && (!canDelete || !target || target.assigned_count > 0)) return;
        setMenu(null);
        form.clearErrors();
        form.setData({ name: target?.name ?? '', is_active: target?.is_active ?? true });
        setModal({ mode, target, kind });
    }

    function closeModal() {
        if (form.processing) return;
        setModal(null);
        form.reset();
        form.clearErrors();
    }

    function submit(event: FormEvent<HTMLFormElement>) {
        event.preventDefault();
        if (!modal || form.processing) return;
        const options = {
            preserveScroll: true,
            onSuccess: () => {
                setModal(null);
                form.reset();
                form.clearErrors();
            },
        };
        const url = `${baseUrl}/${modal.kind}`;
        if (modal.mode === 'create' && canCreate) form.post(url, options);
        if (modal.mode === 'edit' && canEdit && modal.target) form.put(`${url}/${modal.target.id}`, options);
        if (modal.mode === 'delete' && canDelete && modal.target && modal.target.assigned_count === 0) form.delete(`${url}/${modal.target.id}`, options);
    }

    return (
        <AppLayout user={user} title="Catálogos de actividades" canViewSettings={canViewSettings} canManageSettings={canManageSettings}>
            <Head title="Catálogos de actividades" />
            <div className="mx-auto max-w-[1440px] px-4 py-8 sm:px-6 lg:px-10">
                {canViewSettings && <Link href="/settings" className="mb-6 inline-flex items-center gap-2 text-xs font-semibold text-[#79529b] hover:underline"><Icon name="chevron" className="h-4 w-4 rotate-180" />Volver a configuración</Link>}
                <section className="relative overflow-hidden rounded-xl bg-[#152238] px-6 py-9 text-white sm:px-10">
                    <div className="absolute -right-20 -top-48 h-[480px] w-[480px] rounded-full border border-white/10" />
                    <div className="relative flex items-center justify-between gap-5">
                        <div>
                            <p className="text-[10px] font-semibold uppercase tracking-[0.22em] text-[#c4a9e0]">Administración institucional</p>
                            <h1 className="mt-3 text-3xl font-bold">Catálogos de actividades</h1>
                            <p className="mt-3 max-w-xl text-sm leading-7 text-slate-300">Administre las opciones de clasificación de las actividades institucionales.</p>
                        </div>
                        <div className="hidden h-24 w-24 shrink-0 items-center justify-center rounded-2xl border border-white/10 bg-white/5 sm:flex"><Icon name="catalog" className="h-12 w-12 text-[#c4a9e0]" /></div>
                    </div>
                </section>
                <div className="mt-6 flex flex-wrap gap-3" aria-label="Catálogos disponibles">
                    {(['sectors', 'types'] as Kind[]).map(tab => <button key={tab} type="button" aria-pressed={kind === tab} onClick={() => changeKind(tab)} className={`rounded-lg border px-5 py-3 text-sm font-semibold ${kind === tab ? 'border-[#79529b] bg-[#79529b] text-white' : 'border-slate-200 bg-white text-slate-600 hover:border-[#79529b]'}`}>{names[tab]} ({tab === 'sectors' ? sectors.length : types.length})</button>)}
                </div>
                {status && <div role="status" className="mt-5 rounded-lg border border-emerald-200 bg-emerald-50 p-4 text-sm text-emerald-800">{status}</div>}
                <section className="mt-6 rounded-xl border border-slate-200 bg-white shadow-sm">
                    <div className="border-b border-slate-100 p-5 sm:p-6">
                        <div className="flex flex-wrap items-center justify-between gap-4">
                            <div><h2 className="text-lg font-bold">{names[kind]}</h2><p className="mt-1 text-xs text-slate-500">{filtered.length} registros encontrados</p></div>
                            {canCreate && <button type="button" onClick={() => openModal('create')} className="flex items-center gap-2 rounded-lg bg-[#79529b] px-5 py-3 text-sm font-semibold text-white hover:bg-[#654384]"><Icon name="plus" />Nuevo {singular[kind]}</button>}
                        </div>
                        <div className="mt-5 grid gap-3 sm:grid-cols-[1fr_220px]">
                            <div className="relative"><Icon name="search" className="absolute left-4 top-1/2 h-5 w-5 -translate-y-1/2 text-slate-400" /><input type="search" aria-label="Buscar en catálogo" value={search} onChange={event => { setSearch(event.target.value); setPage(1); setMenu(null); }} placeholder="Buscar por nombre..." className="w-full rounded-lg border border-slate-200 bg-slate-50 py-3 pl-12 pr-4 text-sm outline-none focus:border-[#79529b]" /></div>
                            <select aria-label="Filtrar por estado" value={filter} onChange={event => { setFilter(event.target.value); setPage(1); setMenu(null); }} className="rounded-lg border border-slate-200 bg-slate-50 px-4 py-3 text-sm"><option value="all">Todos los estados</option><option value="active">Activos</option><option value="inactive">Inactivos</option></select>
                        </div>
                    </div>
                    <div className="grid gap-4 p-5 sm:grid-cols-2 sm:p-6 xl:grid-cols-3">
                        {visible.map(row => {
                            const allowDelete = canDelete && row.assigned_count === 0;
                            return <article key={`${kind}-${row.id}`} className={`relative rounded-xl border border-slate-200 bg-white shadow-sm transition hover:border-[#79529b]/40 ${menu === row.id ? 'z-20' : ''}`}>
                                <button type="button" onClick={() => openModal('view', row)} className="flex h-full w-full flex-col rounded-xl p-5 text-left focus-visible:outline focus-visible:outline-2 focus-visible:outline-[#79529b]">
                                    <div className={`flex w-full items-start gap-3 ${canEdit || allowDelete ? 'pr-9' : ''}`}>
                                        <div className="flex h-11 w-11 shrink-0 items-center justify-center rounded-xl bg-[#79529b]/10 text-[#79529b]"><Icon name={kind === 'sectors' ? 'users' : 'clipboard'} /></div>
                                        <div className="min-w-0"><h3 className="break-words text-sm font-bold text-[#152238]">{row.name}</h3><p className="mt-1 text-xs text-slate-400">#{row.id}</p></div>
                                    </div>
                                    <span className={`mt-4 rounded-md px-2.5 py-1 text-[10px] font-semibold ${row.is_active ? 'bg-emerald-50 text-emerald-700' : 'bg-slate-100 text-slate-500'}`}>{row.is_active ? 'Activo' : 'Inactivo'}</span>
                                    <div className="mt-5 w-full border-t border-slate-100 pt-4"><p className="text-[10px] uppercase tracking-wide text-slate-400">Actividades asociadas</p><p className="mt-1 text-sm font-semibold">{row.assigned_count}</p></div>
                                </button>
                                {(canEdit || allowDelete) && <div data-catalog-menu className="absolute right-3 top-3">
                                    <button type="button" aria-label={`Opciones de ${row.name}`} aria-expanded={menu === row.id} onClick={() => setMenu(menu === row.id ? null : row.id)} className="flex h-9 w-9 items-center justify-center rounded-lg text-slate-500 hover:bg-slate-100 hover:text-[#79529b]">
                                        <svg viewBox="0 0 24 24" fill="currentColor" className="h-5 w-5" aria-hidden="true"><circle cx="12" cy="5" r="1.7" /><circle cx="12" cy="12" r="1.7" /><circle cx="12" cy="19" r="1.7" /></svg>
                                    </button>
                                    {menu === row.id && <div className="absolute right-0 top-10 z-30 min-w-40 rounded-lg border border-slate-200 bg-white p-1 shadow-lg">
                                        {canEdit && <button type="button" onClick={() => openModal('edit', row)} className="flex w-full items-center gap-2 rounded-md px-3 py-2.5 text-left text-xs font-medium text-slate-700 hover:bg-slate-100"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.6" className="h-4 w-4" aria-hidden="true"><path d="M4 16l-1 5 5-1L21 7l-4-4L4 16zM14 6l4 4" /></svg>Editar</button>}
                                        {allowDelete && <button type="button" onClick={() => openModal('delete', row)} className="flex w-full items-center gap-2 rounded-md px-3 py-2.5 text-left text-xs font-medium text-red-600 hover:bg-red-50"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.6" className="h-4 w-4" aria-hidden="true"><path d="M3 6h18M9 6V3h6v3M5 6l1 15h12l1-15M10 10v7M14 10v7" /></svg>Eliminar</button>}
                                    </div>}
                                </div>}
                            </article>;
                        })}
                        {visible.length === 0 && <div className="col-span-full py-12 text-center"><Icon name="search" className="mx-auto h-10 w-10 text-[#79529b]" /><h3 className="mt-4 font-semibold">No se encontraron registros</h3><p className="mt-2 text-xs text-slate-500">Modifica los filtros de búsqueda.</p></div>}
                    </div>
                    <div className="flex flex-wrap items-center justify-between gap-4 border-t border-slate-100 p-5 sm:p-6">
                        <p className="text-xs text-slate-500">{filtered.length} registros</p>
                        <div className="flex items-center gap-2"><button type="button" disabled={currentPage === 1} onClick={() => { setPage(currentPage - 1); setMenu(null); }} className="rounded-lg border px-4 py-2 text-xs disabled:opacity-40">Anterior</button><span className="rounded-lg bg-[#79529b] px-4 py-2 text-xs font-bold text-white">{currentPage} / {totalPages}</span><button type="button" disabled={currentPage === totalPages} onClick={() => { setPage(currentPage + 1); setMenu(null); }} className="rounded-lg border px-4 py-2 text-xs disabled:opacity-40">Siguiente</button></div>
                    </div>
                </section>
            </div>
            {modal && <div className="fixed inset-0 z-[100] flex items-center justify-center overflow-y-auto bg-[#101c30]/60 p-4 backdrop-blur-sm">
                <div role="dialog" aria-modal="true" aria-labelledby="catalog-modal-title" className="my-auto w-full max-w-xl overflow-hidden rounded-2xl bg-white shadow-2xl">
                    <div className="flex items-center justify-between bg-[#152238] px-6 py-5 text-white"><div><p className="text-[10px] font-semibold uppercase tracking-widest text-[#c4a9e0]">Catálogos institucionales</p><h2 id="catalog-modal-title" className="mt-2 text-xl font-bold">{{ view: 'Información', create: 'Registrar', edit: 'Editar', delete: 'Eliminar' }[modal.mode]} · {singular[modal.kind]}</h2></div><button type="button" disabled={form.processing} onClick={closeModal} aria-label="Cerrar" className="rounded-lg p-2 hover:bg-white/10"><Icon name="close" /></button></div>
                    <form onSubmit={submit}>
                        <div className="max-h-[65vh] space-y-5 overflow-y-auto p-6">
                            {modal.mode === 'view' && modal.target && <><div className="rounded-xl bg-slate-50 p-5"><h3 className="break-words text-lg font-bold">{modal.target.name}</h3><p className="mt-2 text-xs text-slate-500">Identificador: #{modal.target.id}</p></div><div className="grid grid-cols-2 gap-4"><div><p className="text-xs text-slate-500">Estado</p><p className="mt-1 font-semibold">{modal.target.is_active ? 'Activo' : 'Inactivo'}</p></div><div><p className="text-xs text-slate-500">Actividades asociadas</p><p className="mt-1 font-semibold">{modal.target.assigned_count}</p></div></div>{modal.target.assigned_count > 0 && <p className="rounded-lg bg-slate-50 p-3 text-xs text-slate-600">Esta opción forma parte del historial de actividades y no puede eliminarse.</p>}</>}
                            {(modal.mode === 'create' || modal.mode === 'edit') && <><label className="block text-xs font-semibold" htmlFor="catalog-name">Nombre</label><input autoFocus id="catalog-name" required maxLength={modal.kind === 'sectors' ? 150 : 180} value={form.data.name} onChange={event => form.setData('name', event.target.value)} className="w-full rounded-lg border border-slate-200 bg-slate-50 px-4 py-3 text-sm outline-none focus:border-[#79529b]" /><label className="flex items-center justify-between gap-4 rounded-lg border border-slate-200 p-4"><span><span className="block text-sm font-semibold">Opción activa</span><span className="mt-1 block text-xs text-slate-500">Las opciones inactivas se conservan para el historial.</span></span><input type="checkbox" checked={form.data.is_active} onChange={event => form.setData('is_active', event.target.checked)} className="h-5 w-5 shrink-0 accent-[#79529b]" /></label></>}
                            {modal.mode === 'delete' && modal.target && <><h3 className="text-lg font-bold">¿Eliminar esta opción?</h3><p className="text-sm leading-7 text-slate-600">Se eliminará permanentemente <strong>{modal.target.name}</strong>. Esta acción no se puede deshacer.</p></>}
                            {Object.keys(form.errors).length > 0 && <div role="alert" className="space-y-2 rounded-lg border border-red-200 bg-red-50 p-4">{Object.entries(form.errors).map(([key, value]) => <p key={key} className="text-xs text-red-700">{String(value)}</p>)}</div>}
                        </div>
                        <div className="flex justify-end gap-3 border-t border-slate-200 bg-slate-50 p-5"><button type="button" disabled={form.processing} onClick={closeModal} className="rounded-lg border border-slate-200 bg-white px-5 py-3 text-xs font-semibold text-slate-600">{modal.mode === 'view' ? 'Cerrar' : 'Cancelar'}</button>{modal.mode !== 'view' && <button type="submit" disabled={form.processing} className={`rounded-lg px-6 py-3 text-xs font-semibold text-white disabled:opacity-40 ${modal.mode === 'delete' ? 'bg-red-600' : 'bg-[#79529b]'}`}>{form.processing ? 'Procesando...' : modal.mode === 'delete' ? 'Eliminar definitivamente' : 'Guardar'}</button>}</div>
                    </form>
                </div>
            </div>}
        </AppLayout>
    );
}
