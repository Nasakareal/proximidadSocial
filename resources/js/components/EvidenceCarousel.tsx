import { useEffect, useId, useRef, useState } from 'react';

type Photo = { id: number };
type PhotoPage = { photos: Photo[]; next_before: number };


type LightboxProps = {
    activityId: number;
    photo: Photo;
    position: number;
    totalLabel: string;
    canPrevious: boolean;
    canNext: boolean;
    busy?: boolean;
    error?: string;
    onPrevious: () => void;
    onNext: () => void;
    onClose: () => void;
};

function EvidenceLightbox({ activityId, photo, position, totalLabel, canPrevious, canNext, busy = false, error = '', onPrevious, onNext, onClose }: LightboxProps) {
    const dialog = useRef<HTMLDialogElement>(null);
    const titleId = useId();
    const [failed, setFailed] = useState('');
    const [retry, setRetry] = useState(0);
    const imageKey = `${photo.id}-${retry}`;
    const url = `/activities/${activityId}/photos/${photo.id}${retry ? `?retry=${retry}` : ''}`;

    useEffect(() => {
        const node = dialog.current;
        if (!node) return;
        const focused = document.activeElement;
        if (!node.open) node.showModal();
        return () => {
            if (node.open) node.close();
            if (focused instanceof HTMLElement && focused.isConnected) focused.focus({ preventScroll: true });
        };
    }, []);

    const control = 'flex h-11 w-11 shrink-0 items-center justify-center rounded-full border border-white/20 bg-white/10 text-2xl text-white transition hover:bg-white/20 focus-visible:outline focus-visible:outline-2 focus-visible:outline-white disabled:opacity-30';

    return <dialog ref={dialog} aria-labelledby={titleId} onCancel={event => { event.preventDefault(); event.stopPropagation(); onClose(); }} onClick={event => { event.stopPropagation(); if (event.target === event.currentTarget) onClose(); }} onKeyDown={event => {
        if (event.key === 'Escape') { event.preventDefault(); event.stopPropagation(); onClose(); }
        if (event.key === 'ArrowLeft') { event.preventDefault(); event.stopPropagation(); if (canPrevious && !busy) onPrevious(); }
        if (event.key === 'ArrowRight') { event.preventDefault(); event.stopPropagation(); if (canNext && !busy) onNext(); }
    }} className="m-auto h-[94dvh] max-h-none w-[min(96vw,1200px)] max-w-none overflow-hidden rounded-xl border-0 bg-[#101c30] p-0 text-white shadow-2xl backdrop:bg-black/90">
        <div className="flex h-full min-h-0 flex-col overscroll-contain">
            <header className="flex shrink-0 items-center justify-between gap-3 border-b border-white/10 px-4 py-3 sm:px-6">
                <div className="min-w-0"><h2 id={titleId} className="truncate text-sm font-semibold sm:text-base">Evidencia fotográfica</h2><p className="mt-1 text-xs text-slate-300">Folio {String(activityId).padStart(6, '0')}</p></div>
                <button type="button" autoFocus onClick={onClose} aria-label="Cerrar fotografía" className={control}>×</button>
            </header>
            <div className="relative flex min-h-0 flex-1 items-center justify-center bg-black p-3 sm:p-5" onClick={event => { if (event.target === event.currentTarget) onClose(); }}>
                {failed === imageKey ? <div className="rounded-lg bg-white/10 p-6 text-center"><p className="text-sm">No se pudo cargar la fotografía.</p><button type="button" className="mt-3 rounded-lg bg-white/15 px-4 py-2 text-sm font-semibold hover:bg-white/25" onClick={() => { setFailed(''); setRetry(n => n + 1); }}>Reintentar</button></div> : <img key={imageKey} src={url} alt={`Evidencia fotográfica ${position + 1}`} className="max-h-full max-w-full object-contain" decoding="async" onError={() => setFailed(imageKey)} />}
                {canPrevious && <button type="button" aria-label="Fotografía anterior" disabled={busy} className={`${control} absolute left-2 top-1/2 -translate-y-1/2 bg-black/70 sm:left-5`} onClick={onPrevious}>‹</button>}
                {canNext && <button type="button" aria-label="Fotografía siguiente" disabled={busy} className={`${control} absolute right-2 top-1/2 -translate-y-1/2 bg-black/70 sm:right-5`} onClick={onNext}>›</button>}
            </div>
            <footer className="shrink-0 border-t border-white/10 px-4 py-3 text-center text-xs text-slate-300">
                {error && <p role="alert" className="mb-2 text-red-300">{error}</p>}
                <p aria-live="polite">{busy ? 'Cargando fotografías…' : `${position + 1} de ${totalLabel}`}</p>
                <div className="mt-2 flex items-center justify-center gap-3">
                    <button type="button" disabled={!canPrevious || busy} onClick={onPrevious} className="rounded-lg border border-white/20 px-4 py-2 hover:bg-white/10 disabled:opacity-30">Anterior</button>
                    <button type="button" disabled={!canNext || busy} onClick={onNext} className="rounded-lg border border-white/20 px-4 py-2 hover:bg-white/10 disabled:opacity-30">Siguiente</button>
                </div>
            </footer>
        </div>
    </dialog>;
}

export function EvidenceGallery({ activityId, photos, hasMore, busy, error, onLoadMore }: { activityId: number; photos: Photo[]; hasMore: boolean; busy: boolean; error: string; onLoadMore: () => Promise<void> }) {
    const [selected, setSelected] = useState<number | null>(null);
    const nextAfter = useRef<number | null>(null);
    const position = photos.findIndex(p => p.id === selected);
    const photo = photos[position];

    useEffect(() => {
        if (nextAfter.current === null || busy) return;
        const previous = photos.findIndex(p => p.id === nextAfter.current);
        nextAfter.current = null;
        if (previous >= 0 && previous + 1 < photos.length) setSelected(photos[previous + 1].id);
    }, [photos, busy]);

    function next() {
        if (position + 1 < photos.length) setSelected(photos[position + 1].id);
        else if (hasMore && !busy && photo) { nextAfter.current = photo.id; void onLoadMore(); }
    }

    return <>
        <div className="grid grid-cols-2 gap-3 sm:grid-cols-3">{photos.map(item => <button type="button" key={item.id} aria-label="Ampliar evidencia fotográfica" onClick={() => setSelected(item.id)} className="cursor-zoom-in overflow-hidden rounded-lg border border-slate-200 bg-slate-50 focus-visible:outline-[#79529b]"><img alt={`Evidencia ${item.id}`} src={`/activities/${activityId}/photos/${item.id}?thumbnail=1`} className="aspect-[4/3] w-full object-cover" loading="lazy" decoding="async" /></button>)}</div>
        {photo && <EvidenceLightbox activityId={activityId} photo={photo} position={position} totalLabel={`${photos.length}${hasMore ? '+' : ''}`} canPrevious={position > 0} canNext={position + 1 < photos.length || hasMore} busy={busy} error={error} onPrevious={() => setSelected(photos[position - 1].id)} onNext={next} onClose={() => { nextAfter.current = null; setSelected(null); }} />}
    </>;
}

export default function EvidenceCarousel({ activityId, count, compact = false }: { activityId: number; count: number; compact?: boolean }) {
    const anchor = useRef<HTMLDivElement>(null);
    const request = useRef<AbortController | null>(null);
    const [near, setNear] = useState(false);
    const [items, setItems] = useState<Photo[]>([]);
    const [position, setPosition] = useState(0);
    const [before, setBefore] = useState(0);
    const [loaded, setLoaded] = useState(false);
    const [busy, setBusy] = useState(false);
    const [error, setError] = useState('');
    const [broken, setBroken] = useState<number | null>(null);
    const [retry, setRetry] = useState(0);
    const [imageRetry, setImageRetry] = useState(0);
    const [viewerOpen, setViewerOpen] = useState(false);

    useEffect(() => {
        const node = anchor.current;
        if (!node) return;
        if (!('IntersectionObserver' in window)) { setNear(true); return; }
        const observer = new IntersectionObserver(entries => {
            if (entries.some(entry => entry.isIntersecting)) { setNear(true); observer.disconnect(); }
        }, { rootMargin: '120px 0px' });
        observer.observe(node);
        return () => observer.disconnect();
    }, []);

    useEffect(() => () => {
        request.current?.abort();
        request.current = null;
    }, []);

    async function load(cursor = 0) {
        if (request.current) return;
        const controller = new AbortController();
        request.current = controller;
        setBusy(true);
        setError('');
        try {
            const response = await fetch(`/activities/${activityId}/photos${cursor ? `?before=${cursor}` : ''}`, {
                credentials: 'same-origin', headers: { Accept: 'application/json' }, cache: 'no-store', signal: controller.signal,
            });
            if (response.redirected || !response.ok) throw new Error('No se pudieron consultar las fotografías.');
            const page: PhotoPage = await response.json();
            if (!Array.isArray(page.photos) || !page.photos.every(p => Number.isSafeInteger(p.id) && p.id > 0) || !Number.isSafeInteger(page.next_before) || page.next_before < 0) throw new Error('Respuesta de fotografías inválida.');
            if (controller.signal.aborted || request.current !== controller) return;
            const incoming = page.photos.filter(p => !cursor || !items.some(old => old.id === p.id));
            setItems(cursor ? [...items, ...incoming] : incoming);
            setBefore(incoming.length && (!cursor || page.next_before < cursor) ? page.next_before : 0);
            if (cursor && incoming.length) setPosition(items.length);
            else if (!cursor) setPosition(0);
            setLoaded(true);
            setBroken(null);
        } catch (e) {
            if (!controller.signal.aborted && request.current === controller) setError(e instanceof Error ? e.message : 'No se pudieron consultar las fotografías.');
        } finally {
            if (request.current === controller) {
                request.current = null;
                if (!controller.signal.aborted) setBusy(false);
            }
        }
    }

    useEffect(() => {
        if (near && !loaded) void load();
    }, [near, retry]);

    const photo = items[position];
    const total = before ? Math.max(count, items.length + 1) : items.length;
    const totalLabel = before && count <= items.length ? `${items.length}+` : String(total);
    const url = photo ? `/activities/${activityId}/photos/${photo.id}` : '';
    const arrow = 'flex h-8 w-8 shrink-0 items-center justify-center rounded-full border border-slate-200 bg-white text-lg font-semibold text-[#79529b] hover:bg-slate-50 disabled:opacity-30';

    function previous() { if (position > 0) { setPosition(p => p - 1); setBroken(null); } }
    function next() { if (busy) return; if (position < items.length - 1) { setPosition(p => p + 1); setBroken(null); } else if (before) void load(before); }

    if (loaded && !items.length && !error) return null;

    return <div ref={anchor} className="min-w-0 rounded-lg border border-slate-200 bg-slate-50 p-2" aria-label="Carrusel de evidencias fotográficas">
        <div className="mb-2 flex items-center justify-between gap-2 px-1 text-xs text-slate-500">
            <span className="font-semibold text-[#79529b]">Evidencias fotográficas</span>
            <span>{loaded ? totalLabel : count > 0 ? count : ''}</span>
        </div>
        {photo ? <>
            <div className="flex items-center gap-2">
                {total > 1 && <button type="button" className={arrow} aria-label="Fotografía anterior" disabled={busy || position === 0} onClick={previous}>‹</button>}
                <button type="button" onClick={() => setViewerOpen(true)} aria-label="Abrir fotografía completa" className={`flex min-w-0 flex-1 cursor-zoom-in items-center justify-center overflow-hidden rounded-md bg-slate-200/60 ${compact ? 'h-28' : 'h-40 sm:h-44'}`}>
                    {broken === photo.id ? <span className="px-2 text-center text-xs text-slate-500">Fotografía no disponible. Abrir imagen.</span> : <img key={`${photo.id}-${imageRetry}`} src={`${url}?thumbnail=1${imageRetry ? `&retry=${imageRetry}` : ''}`} alt={`Evidencia ${position + 1}`} className="h-full w-full object-contain" loading="lazy" decoding="async" onError={() => setBroken(photo.id)} />}
                </button>
                {total > 1 && <button type="button" className={arrow} aria-label="Fotografía siguiente" disabled={busy || (position >= items.length - 1 && !before)} onClick={next}>›</button>}
            </div>
            <div className="mt-2 flex items-center justify-center gap-2 text-[11px] text-slate-500" aria-live="polite">{busy ? 'Cargando…' : `${position + 1} de ${totalLabel}`}{broken === photo.id && <button type="button" className="font-semibold text-[#79529b]" onClick={() => { setBroken(null); setImageRetry(v => v + 1); }}>Reintentar</button>}</div>
        </> : !error && <div className={`flex items-center justify-center rounded-md bg-slate-100 text-xs text-slate-500 ${compact ? 'h-28' : 'h-40 sm:h-44'}`}>{near ? 'Cargando fotografías…' : 'Evidencias disponibles'}</div>}
        {error && <div role="alert" className="mt-2 flex flex-wrap items-center justify-between gap-2 px-1 text-xs text-red-700"><span>{error}</span><button type="button" disabled={busy} className="font-semibold text-[#79529b]" onClick={() => { if (loaded && before) void load(before); else setRetry(v => v + 1); }}>Reintentar</button></div>}
        {viewerOpen && photo && <EvidenceLightbox activityId={activityId} photo={photo} position={position} totalLabel={totalLabel} canPrevious={position > 0} canNext={position < items.length - 1 || before > 0} busy={busy} error={error} onPrevious={previous} onNext={next} onClose={() => setViewerOpen(false)} />}
    </div>;
}
