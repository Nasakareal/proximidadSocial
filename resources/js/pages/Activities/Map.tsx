import { Head } from '@inertiajs/react';
import { useEffect, useRef, useState } from 'react';
import type { Map as LeafletMap, LayerGroup, CircleMarker } from 'leaflet';
import 'leaflet/dist/leaflet.css';
import AppLayout, { Icon } from '../../layouts/AppLayout';
import type { User } from '../../layouts/AppLayout';

type Option = { id: number; name: string; is_active: boolean };
type Status = 'realizada' | 'programada' | 'cancelada' | 'pospuesta';
type Point = { id: number; latitude: number; longitude: number; municipality: string; sector: string; activity_type: string; status: Status; activity_at: string; attendees: number | null; legacy: boolean };
type Counts = { total: number; located: number; visible: number };
type Result = { points: Point[]; counts: Counts; limit: number };
type Bounds = { south: number; north: number; west: number; east: number };
type Filters = { municipality: string; sector: string; type: string; status: string; from: string; to: string; own: boolean };
type Props = { user: User; canViewAllActivities: boolean; canViewSettings: boolean; canManageSettings: boolean; sectors: Option[]; types: Option[]; municipalities: string[]; tileURL?: string; tileAttribution?: string };
const emptyFilters: Filters = { municipality: '', sector: '', type: '', status: '', from: '', to: '', own: false };
const statusLabels: Record<Status, string> = { realizada: 'Realizada', programada: 'Programada', cancelada: 'Cancelada', pospuesta: 'Pospuesta' };
const statusColors: Record<Status, string> = { realizada: '#16845b', programada: '#2563eb', cancelada: '#dc2626', pospuesta: '#d97706' };
const field = 'w-full rounded-lg border border-slate-200 bg-white px-3 py-2.5 text-sm outline-none focus:border-[#79529b] focus:ring-2 focus:ring-[#79529b]/15';
const button = 'inline-flex items-center justify-center gap-2 rounded-lg border border-slate-200 bg-white px-4 py-2.5 text-xs font-semibold text-[#152238] hover:bg-slate-50 disabled:opacity-50';
const fmt = (v: string) => new Intl.DateTimeFormat('es-MX', { dateStyle: 'medium', timeStyle: 'short', timeZone: 'America/Mexico_City' }).format(new Date(v));
const number = (v: number) => v.toLocaleString('es-MX');
const getBounds = (map: LeafletMap): Bounds => { const b = map.getBounds(); return { south: Math.max(-90, b.getSouth()), north: Math.min(90, b.getNorth()), west: Math.max(-180, b.getWest()), east: Math.min(180, b.getEast()) }; };

function popup(point: Point) {
    const root = document.createElement('div');
    root.className = 'space-y-1 min-w-[190px] max-w-[260px] text-[#152238]';
    const title = document.createElement('strong');
    title.className = 'block text-sm';
    title.textContent = point.activity_type;
    root.append(title);
    for (const value of [`Folio ${String(point.id).padStart(6, '0')}`, point.sector, point.municipality, fmt(point.activity_at), statusLabels[point.status] ?? point.status, point.attendees == null ? 'Asistencia no registrada' : `${number(point.attendees)} asistentes`, point.legacy ? 'Registro histórico · POA' : 'Actividad institucional']) {
        const line = document.createElement('div');
        line.textContent = value;
        root.append(line);
    }
    return root;
}

export default function ActivityMap({ user, canViewAllActivities, canViewSettings, canManageSettings, sectors, types, municipalities, tileURL = '', tileAttribution = '' }: Props) {
    const element = useRef<HTMLDivElement>(null);
    const mapRef = useRef<LeafletMap | null>(null);
    const layerRef = useRef<LayerGroup | null>(null);
    const leafletRef = useRef<typeof import('leaflet') | null>(null);
    const markersRef = useRef<Map<number, CircleMarker>>(new Map());
    const [bounds, setBounds] = useState<Bounds | null>(null);
    const [filters, setFilters] = useState<Filters>({ ...emptyFilters });
    const [applied, setApplied] = useState<Filters>({ ...emptyFilters });
    const [result, setResult] = useState<Result | null>(null);
    const [busy, setBusy] = useState(false);
    const [error, setError] = useState('');
    const [mapError, setMapError] = useState('');
    const [tileNotice, setTileNotice] = useState('');
    const [refresh, setRefresh] = useState(0);
    const [ready, setReady] = useState(false);

    useEffect(() => {
        let disposed = false;
        let map: LeafletMap | undefined;
        let observer: ResizeObserver | undefined;
        setReady(false);
        import('leaflet').then(L => {
            if (disposed || !element.current) return;
            leafletRef.current = L;
            map = L.map(element.current, { minZoom: 6, maxZoom: 19, preferCanvas: true, maxBounds: [[-80, -179.99], [80, 179.99]], maxBoundsViscosity: 1 }).setView([19.15, -101.9], 8);
            mapRef.current = map;
            const local = ['localhost', '127.0.0.1', '[::1]'].includes(window.location.hostname);
            const url = tileURL || (local ? 'https://tile.openstreetmap.org/{z}/{x}/{y}.png' : '');
            if (url) {
                const attribution = tileURL ? (tileAttribution || 'Mapa base institucional') : '&copy; <a href="https://www.openstreetmap.org/copyright">OpenStreetMap</a> contributors';
                L.tileLayer(url, { attribution, maxZoom: 19, noWrap: true, referrerPolicy: 'strict-origin-when-cross-origin' }).on('tileerror', () => { if (!disposed) setTileNotice('No se pudo cargar alguna tesela del mapa base. Los registros siguen disponibles.'); }).addTo(map);
            } else {
                setTileNotice('Mapa base sin configurar. Los puntos se muestran sobre una cuadrícula vacía.');
            }
            layerRef.current = L.layerGroup().addTo(map);
            const update = () => { if (!disposed && map) setBounds(getBounds(map)); };
            map.on('moveend', update);
            if (typeof ResizeObserver !== 'undefined') {
                observer = new ResizeObserver(() => { if (!disposed && map) map.invalidateSize({ pan: false, debounceMoveend: true }); });
                observer.observe(element.current);
            }
            update();
            setReady(true);
        }).catch(() => { if (!disposed) setMapError('No fue posible inicializar el mapa. Recarga la página.'); });
        return () => {
            disposed = true;
            observer?.disconnect();
            map?.remove();
            mapRef.current = null;
            layerRef.current = null;
            leafletRef.current = null;
            markersRef.current.clear();
        };
    }, [tileURL, tileAttribution]);

    useEffect(() => {
        if (!bounds || !ready) return;
        const controller = new AbortController();
        let current = true;
        setBusy(true);
        setError('');
        setResult(null);
        const timer = window.setTimeout(async () => {
            try {
                const params = new URLSearchParams();
                for (const [key, value] of Object.entries(bounds)) params.set(key, String(value));
                for (const [key, value] of Object.entries(applied)) {
                    if (typeof value === 'boolean') { if (value) params.set(key, '1'); }
                    else if (value) params.set(key, value);
                }
                const response = await fetch(`/activities/map/points?${params}`, { credentials: 'same-origin', headers: { Accept: 'application/json' }, cache: 'no-store', signal: controller.signal });
                if (!response.ok) throw new Error(response.status === 403 ? 'No tienes autorización para consultar estas actividades.' : `No se pudieron consultar las actividades (${response.status}).`);
                if (!response.headers.get('content-type')?.includes('application/json')) throw new Error('La sesión pudo haber expirado. Recarga la página.');
                const data: Result = await response.json();
                if (!Array.isArray(data.points) || !data.counts) throw new Error('Respuesta inválida del servidor.');
                if (current) setResult(data);
            } catch (e) {
                if (current && !controller.signal.aborted) setError(e instanceof Error ? e.message : 'Error al consultar las actividades.');
            } finally { if (current) setBusy(false); }
        }, 300);
        return () => { current = false; window.clearTimeout(timer); controller.abort(); };
    }, [bounds, applied, refresh, ready]);

    useEffect(() => {
        const layer = layerRef.current;
        const L = leafletRef.current;
        if (!layer || !L || !ready) return;
        layer.clearLayers();
        markersRef.current.clear();
        const groups = new Map<string, Point[]>();
        for (const point of result?.points ?? []) {
            const key = `${point.latitude},${point.longitude}`;
            const group = groups.get(key) ?? [];
            group.push(point);
            groups.set(key, group);
        }
        for (const group of groups.values()) {
            const point = group[0];
            const color = group.length > 1 ? '#79529b' : (statusColors[point.status] ?? '#79529b');
            const marker = L.circleMarker([point.latitude, point.longitude], { radius: group.length > 1 ? 10 : 7, color: '#ffffff', weight: 2, fillColor: color, fillOpacity: 0.95 });
            const content = document.createElement('div');
            if (group.length > 1) {
                const label = document.createElement('strong');
                label.textContent = `${group.length} actividades en esta ubicación`;
                content.append(label);
                content.className = 'max-h-[250px] overflow-y-auto space-y-3';
            }
            for (const item of group) { content.append(popup(item)); markersRef.current.set(item.id, marker); }
            marker.bindPopup(content, { autoPan: false, maxWidth: 300 });
            marker.addTo(layer);
        }
    }, [result, ready]);

    function change<K extends keyof Filters>(key: K, value: Filters[K]) { setFilters(old => ({ ...old, [key]: value })); }
    const points = result?.points ?? [];
    const invalidDates = !!filters.from && !!filters.to && filters.from > filters.to;
    const filtered = Object.values(applied).some(Boolean);

    return <AppLayout user={user} title="Mapa de actividades" canViewSettings={canViewSettings} canManageSettings={canManageSettings}>
        <Head title="Mapa de actividades" />
        <div className="mx-auto max-w-[1600px] space-y-6 px-4 py-8 sm:px-6 lg:px-10">
            <section className="rounded-xl bg-[#152238] p-6 text-white sm:p-9">
                <p className="text-[10px] font-semibold uppercase tracking-[0.25em] text-[#c4a9e0]">Operación institucional</p>
                <h1 className="mt-3 text-2xl font-bold sm:text-4xl">Mapa de actividades</h1>
                <p className="mt-3 text-sm text-slate-300">Distribución geográfica de las actividades registradas en Michoacán.</p>
            </section>
            <form className="rounded-xl border border-slate-200 bg-white p-5 shadow-sm" onSubmit={e => { e.preventDefault(); if (!invalidDates) { setApplied({ ...filters }); setRefresh(n => n + 1); } }}>
                <div className="mb-4 flex flex-wrap items-center justify-between gap-3"><h2 className="text-base font-bold">Filtros del mapa</h2>{canViewAllActivities && <label className="flex items-center gap-2 text-sm"><input type="checkbox" checked={filters.own} onChange={e => change('own', e.target.checked)} /> Solo mis actividades</label>}</div>
                <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-6">
                    <label className="space-y-1 text-xs font-semibold">Municipio<select className={field} value={filters.municipality} onChange={e => change('municipality', e.target.value)}><option value="">Todos</option>{[...municipalities].sort((a, b) => a.localeCompare(b, 'es')).map(v => <option key={v}>{v}</option>)}</select></label>
                    <label className="space-y-1 text-xs font-semibold">Sector<select className={field} value={filters.sector} onChange={e => change('sector', e.target.value)}><option value="">Todos</option>{sectors.map(v => <option key={v.id} value={v.id}>{v.name}</option>)}</select></label>
                    <label className="space-y-1 text-xs font-semibold">Tipo<select className={field} value={filters.type} onChange={e => change('type', e.target.value)}><option value="">Todos</option>{types.map(v => <option key={v.id} value={v.id}>{v.name}</option>)}</select></label>
                    <label className="space-y-1 text-xs font-semibold">Estado<select className={field} value={filters.status} onChange={e => change('status', e.target.value)}><option value="">Todos</option>{Object.entries(statusLabels).map(([k, v]) => <option key={k} value={k}>{v}</option>)}</select></label>
                    <label className="space-y-1 text-xs font-semibold">Desde<input className={field} type="date" value={filters.from} onChange={e => change('from', e.target.value)} /></label>
                    <label className="space-y-1 text-xs font-semibold">Hasta<input className={`${field} ${invalidDates ? '!border-red-500' : ''}`} type="date" value={filters.to} onChange={e => change('to', e.target.value)} /></label>
                </div>
                {invalidDates && <p className="mt-2 text-xs text-red-700">La fecha final no puede ser anterior a la inicial.</p>}
                <div className="mt-4 flex flex-wrap items-center gap-2"><button type="submit" disabled={invalidDates} className="rounded-lg bg-[#79529b] px-5 py-2.5 text-xs font-semibold text-white disabled:opacity-50">Aplicar filtros</button><button type="button" className={button} onClick={() => { setFilters({ ...emptyFilters }); setApplied({ ...emptyFilters }); setRefresh(n => n + 1); }}>Limpiar</button><button type="button" className={button} onClick={() => setRefresh(n => n + 1)}>Actualizar</button><span className="ml-auto text-xs text-slate-500">{filtered ? 'Filtros aplicados' : 'Todas las actividades autorizadas'}</span></div>
            </form>
            <div className="grid grid-cols-2 gap-3 lg:grid-cols-4">{[{ label: 'Actividades autorizadas', value: result?.counts.total }, { label: 'Con coordenadas', value: result?.counts.located }, { label: 'Sin coordenadas', value: result ? result.counts.total - result.counts.located : undefined }, { label: 'En zona visible', value: result?.counts.visible }].map(item => <div key={item.label} className="rounded-xl border border-slate-200 bg-white p-4 shadow-sm"><p className="text-xs text-slate-500">{item.label}</p><p className="mt-2 text-2xl font-bold text-[#152238]">{item.value == null ? '—' : number(item.value)}</p></div>)}</div>
            <section className="overflow-hidden rounded-xl border border-slate-200 bg-white shadow-sm">
                <div className="flex flex-wrap items-center justify-between gap-3 border-b border-slate-100 p-4"><div className="flex flex-wrap gap-3">{Object.entries(statusLabels).map(([k, v]) => <span className="flex items-center gap-1.5 text-xs text-slate-600" key={k}><span className="h-2.5 w-2.5 rounded-full" style={{ backgroundColor: statusColors[k as Status] }} />{v}</span>)}<span className="flex items-center gap-1.5 text-xs text-slate-600"><span className="h-2.5 w-2.5 rounded-full bg-[#79529b]" />Coincidentes</span></div><button type="button" disabled={!ready} className={button} onClick={() => mapRef.current?.setView([19.15, -101.9], 8)}>Vista estatal</button></div>
                {tileNotice && <p className="border-b border-amber-100 bg-amber-50 px-4 py-2 text-xs text-amber-800">{tileNotice}</p>}
                {mapError && <p role="alert" className="p-4 text-sm text-red-700">{mapError}</p>}
                <div className="grid lg:grid-cols-[minmax(0,1fr)_320px]">
                    <div className="relative isolate min-w-0"><div ref={element} aria-label="Mapa de actividades" className="h-[500px] w-full bg-[#e8edf1] sm:h-[650px]" style={{ backgroundImage: 'linear-gradient(to right, #d4dce3 1px, transparent 1px), linear-gradient(to bottom, #d4dce3 1px, transparent 1px)', backgroundSize: '32px 32px' }} />{busy && <div className="pointer-events-none absolute left-1/2 top-3 z-[500] -translate-x-1/2 rounded-full bg-white px-4 py-2 text-xs font-semibold shadow" role="status">Consultando zona visible…</div>}</div>
                    <aside className="border-t border-slate-200 lg:border-l lg:border-t-0"><div className="border-b border-slate-100 p-4"><h2 className="text-sm font-bold">Actividades en el mapa</h2><p className="mt-1 text-xs text-slate-500">{number(points.length)} registros mostrados{result && result.counts.visible > result.limit ? ` de ${number(result.counts.visible)}` : ''}</p>{result && result.counts.visible > result.limit && <p className="mt-2 text-xs text-amber-800">Acerca el mapa o aplica filtros para consultar más actividades de la zona.</p>}</div><div className="max-h-[570px] overflow-y-auto p-3">{error && <div role="alert" className="rounded-lg bg-red-50 p-3 text-xs text-red-700">{error}<button type="button" onClick={() => setRefresh(n => n + 1)} className="mt-2 block font-bold underline">Reintentar</button></div>}{!busy && !error && result && points.length === 0 && <p className="p-4 text-center text-xs text-slate-500">No hay actividades georreferenciadas en esta zona.</p>}{points.map(point => <button key={point.id} type="button" onClick={() => markersRef.current.get(point.id)?.openPopup()} className="mb-2 block w-full rounded-lg border border-slate-200 p-3 text-left hover:border-[#79529b] hover:bg-slate-50"><span className="flex items-center gap-2 text-[10px] font-bold text-[#79529b]"><span className="h-2 w-2 rounded-full" style={{ backgroundColor: statusColors[point.status] ?? '#79529b' }} />FOLIO {String(point.id).padStart(6, '0')}</span><span className="mt-1 block text-sm font-semibold">{point.activity_type}</span><span className="mt-1 block text-xs text-slate-500">{point.municipality} · {point.sector}</span><span className="mt-1 block text-[11px] text-slate-500">{fmt(point.activity_at)}</span></button>)}</div></aside>
                </div>
            </section>
            <div className="flex items-start gap-3 rounded-xl border border-[#79529b]/15 bg-[#79529b]/5 p-4 text-xs leading-6 text-slate-600"><Icon name="shield" className="h-5 w-5 shrink-0 text-[#79529b]" /><p>Solo se muestran actividades autorizadas con coordenadas registradas. No se incluyen contactos ni domicilios escritos. Las ubicaciones son información institucional; no compartas capturas sin autorización.</p></div>
        </div>
    </AppLayout>;
}
