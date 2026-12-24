import { Head, useForm } from '@inertiajs/react';
import { useEffect, useRef, useState } from 'react';
import type { FormEvent, ReactNode } from 'react';
import AppLayout, { Icon } from '../../layouts/AppLayout';
import type { User } from '../../layouts/AppLayout';
import EvidenceCarousel, { EvidenceGallery } from '../../components/EvidenceCarousel';
import { activityDay, downloadPoa } from '../../lib/poaExport';
import { shareActivityOnWhatsApp } from '../../lib/activityWhatsApp';

type Status = 'realizada' | 'programada' | 'cancelada' | 'pospuesta';
type Source = '' | 'gps' | 'manual';
type Option = { id: number; name: string; is_active: boolean };
type Activity = {
    photo_count?: number;
    legacy_poa_folio?: number | null;
    scheduled_at?: string | null;
    id: number;
    owner_name: string;
    is_own: boolean;
    sector_id: number;
    sector_name: string;
    activity_type_id: number;
    activity_type_name: string;
    activity_at: string;
    status: Status;
    municipality: string;
    place: string;
    street: string | null;
    street_number: string | null;
    neighborhood: string | null;
    liaison: string | null;
    operational_cell: string | null;
    official_unit: string | null;
    description: string;
    attendees: number | null;
    children: number | null;
    students: number | null;
    attendance_notes: string | null;
    agreements: string | null;
    contact?: string | null;
    latitude: number | null;
    longitude: number | null;
    location_source: Source | null;
    location_accuracy_m: number | null;
    created_at: string;
    updated_at: string;
    can_edit: boolean;
    can_delete: boolean;
};
type Form = {
    sector_id: number;
    activity_type_id: number;
    activity_at: string;
    status: Status;
    municipality: string;
    street: string;
    street_number: string;
    neighborhood: string;
    liaison: string;
    operational_cell: string;
    official_unit: string;
    description: string;
    attendees: number | null;
    children: number | null;
    students: number | null;
    attendance_notes: string;
    agreements: string;
    contact: string;
    latitude: number | null;
    longitude: number | null;
    location_source: Source;
    location_accuracy_m: number | null;
    date_override_reason: string;
    location_override_reason: string;
};
type Props = {
    user: User;
    activities: Activity[];
    completion?: Activity;
    sectors: Option[];
    types: Option[];
    municipalities: string[];
    reverseGeocodingEnabled?: boolean;
    canExportActivities?: boolean;
    canViewActivities?: boolean;
    canViewAllActivities?: boolean;
    canCreateActivities?: boolean;
    canCreateActivityCatalogs?: boolean;
    canAttachOnCreate?: boolean;
    canManualDate?: boolean;
    canManualLocation?: boolean;
    canViewContact?: boolean;
    canViewSettings?: boolean;
    canManageSettings?: boolean;
    status?: string;
};
type Modal =
    | { mode: 'view' | 'edit' | 'delete'; row: Activity }
    | { mode: 'create' }
    | { mode: 'photos'; activityId: number };
type Evidence = { id: number };
type EvidencePage = { photos: Evidence[]; next_before: number };
const statuses: Record<Status, string> = {
    realizada: 'Realizada',
    programada: 'Programada',
    cancelada: 'Cancelada',
    pospuesta: 'Pospuesta',
};
const colors: Record<Status, string> = {
    realizada: 'bg-emerald-50 text-emerald-800',
    programada: 'bg-sky-50 text-sky-800',
    cancelada: 'bg-red-50 text-red-800',
    pospuesta: 'bg-amber-50 text-amber-800',
};
const fieldClass =
    'w-full rounded-lg border border-slate-300 bg-white px-3 py-2.5 text-sm text-[#152238] outline-none focus:border-[#79529b] focus:ring-2 focus:ring-[#79529b]/15';
const primary =
    'inline-flex items-center justify-center gap-2 rounded-lg bg-[#79529b] px-4 py-2.5 text-sm font-semibold text-white hover:bg-[#68438a] disabled:opacity-50';
const secondary =
    'inline-flex items-center justify-center gap-2 rounded-lg border border-slate-200 bg-white px-4 py-2.5 text-sm font-semibold text-slate-700 hover:bg-slate-50 disabled:opacity-50';
const blank = (): Form => ({
    sector_id: 0,
    activity_type_id: 0,
    activity_at: '',
    status: 'realizada',
    municipality: '',
    street: '',
    street_number: '',
    neighborhood: '',
    liaison: '',
    operational_cell: '',
    official_unit: '',
    description: '',
    attendees: null,
    children: null,
    students: null,
    attendance_notes: '',
    agreements: '',
    contact: '',
    latitude: null,
    longitude: null,
    location_source: '',
    location_accuracy_m: null,
    date_override_reason: '',
    location_override_reason: '',
});
const norm = (v: string) =>
    v
        .normalize('NFD')
        .replace(/[\u0300-\u036f]/g, '')
        .toLowerCase();
const fmt = (v: string) => {
    const d = new Date(v);
    return Number.isNaN(d.getTime())
        ? 'No registrada'
        : new Intl.DateTimeFormat('es-MX', {
              dateStyle: 'medium',
              timeStyle: 'short',
              timeZone: 'America/Mexico_City',
          }).format(d);
};
const maps = (lat: number, lon: number) =>
    `https://www.google.com/maps/search/?api=1&query=${encodeURIComponent(`${lat},${lon}`)}`;
function Field({ label, error, children }: { label: string; error?: string; children: ReactNode }) {
    return (
        <label
            data-field-error={error ? 'true' : undefined}
            className={`block space-y-1.5 scroll-mt-28 ${error ? '[&_input]:!border-red-500 [&_select]:!border-red-500 [&_textarea]:!border-red-500 [&_input]:!ring-red-200 [&_select]:!ring-red-200 [&_textarea]:!ring-red-200' : ''}`}
        >
            <span className="block text-xs font-semibold text-slate-700">{label}</span>
            {children}
            {error && <span className="block text-xs text-red-700">{error}</span>}
        </label>
    );
}
function Detail({ label, value }: { label: string; value: ReactNode }) {
    return (
        <div className="min-w-0">
            <dt className="text-xs font-semibold text-slate-500">{label}</dt>
            <dd className="mt-1 whitespace-pre-wrap break-words text-sm text-[#152238]">{value ?? 'No registrado'}</dd>
        </div>
    );
}
function StatusTag({ value }: { value: Status }) {
    return (
        <span
            className={`inline-flex rounded-full px-2.5 py-1 text-xs font-semibold ${colors[value] ?? 'bg-slate-100 text-slate-700'}`}
        >
            {statuses[value] ?? value}
        </span>
    );
}

function Preview({ file }: { file: File }) {
    const [src, setSrc] = useState('');
    useEffect(() => {
        const url = URL.createObjectURL(file);
        setSrc(url);
        return () => URL.revokeObjectURL(url);
    }, [file]);
    return src ? (
        <img src={src} alt={file.name} className="h-28 w-full rounded-lg object-cover" loading="lazy" />
    ) : null;
}

async function compressEvidence(file: File): Promise<string> {
    if (file.size > 25 * 1024 * 1024) throw new Error('El archivo supera 25 MB.');
    const url = URL.createObjectURL(file);
    try {
        const image = new Image();
        image.src = url;
        await image.decode();
        if (!image.naturalWidth || !image.naturalHeight || image.naturalWidth * image.naturalHeight > 60_000_000)
            throw new Error('Resolución de fotografía no admitida.');
        const canvas = document.createElement('canvas');
        const ctx = canvas.getContext('2d');
        if (!ctx) throw new Error('No se pudo preparar la fotografía.');
        for (const size of [1600, 1280, 960]) {
            const scale = Math.min(1, size / Math.max(image.naturalWidth, image.naturalHeight));
            canvas.width = Math.max(1, Math.round(image.naturalWidth * scale));
            canvas.height = Math.max(1, Math.round(image.naturalHeight * scale));
            ctx.fillStyle = '#fff';
            ctx.fillRect(0, 0, canvas.width, canvas.height);
            ctx.drawImage(image, 0, 0, canvas.width, canvas.height);
            for (const quality of [0.84, 0.7, 0.55]) {
                const data = canvas.toDataURL('image/jpeg', quality);
                const encoded = data.slice('data:image/jpeg;base64,'.length);
                if (data.startsWith('data:image/jpeg;base64,') && encoded.length <= 4 * Math.floor((700 * 1024) / 3))
                    return encoded;
            }
        }
        throw new Error('No se pudo comprimir la fotografía.');
    } finally {
        URL.revokeObjectURL(url);
    }
}

function evidenceHeaders(): Record<string, string> {
    const headers: Record<string, string> = { Accept: 'application/json', 'Content-Type': 'application/json' };
    const cookie = document.cookie.split('; ').find((value) => value.startsWith('XSRF-TOKEN='));
    if (cookie) headers['X-XSRF-TOKEN'] = decodeURIComponent(cookie.slice('XSRF-TOKEN='.length));
    return headers;
}

export default function Index({
    user,
    completion,
    activities = [],
    sectors = [],
    types = [],
    municipalities = [],
    reverseGeocodingEnabled = false,
    canViewAllActivities = false,
    canCreateActivities = false,
    canCreateActivityCatalogs = false,
    canAttachOnCreate = false,
    canManualDate = false,
    canManualLocation = false,
    canViewContact = false,
    canExportActivities = false,
    canViewSettings = false,
    canManageSettings = false,
    status,
}: Props) {
    const [query, setQuery] = useState('');
    const [sector, setSector] = useState('');
    const [type, setType] = useState('');
    const [day, setDay] = useState('');
    const [endDay, setEndDay] = useState('');
    const [pageSize, setPageSize] = useState(12);
    const [pageInput, setPageInput] = useState('');
    const [exportScope, setExportScope] = useState<'filtradas' | 'todas'>('filtradas');
    const [exportError, setExportError] = useState('');
    const [ownOnly, setOwnOnly] = useState(false);
    const [page, setPage] = useState(1);
    const [menu, setMenu] = useState<number | null>(null);
    const [modal, setModal] = useState<Modal | null>(() => (completion ? { mode: 'edit', row: completion } : null));
    const [quickCatalog, setQuickCatalog] = useState<'sector' | 'type' | null>(null);
    const [gpsBusy, setGpsBusy] = useState(false);
    const [gpsError, setGpsError] = useState('');
    const [gpsNotice, setGpsNotice] = useState('');
    const gpsToken = useRef(0);
    const dialogRef = useRef<HTMLDialogElement>(null);
    const form = useForm<Form>(
        completion
            ? {
                  ...blank(),
                  sector_id: completion.sector_id,
                  activity_type_id: completion.activity_type_id,
                  municipality: completion.municipality,
                  street: completion.street ?? '',
                  street_number: completion.street_number ?? '',
                  neighborhood: completion.neighborhood ?? '',
                  liaison: completion.liaison ?? '',
                  operational_cell: completion.operational_cell ?? '',
                  official_unit: completion.official_unit ?? '',
                  description: completion.description,
                  contact: canViewContact ? (completion.contact ?? '') : '',
              }
            : blank(),
    );
    const removal = useForm({ deletion_reason: '' });
    const catalogForm = useForm({ name: '', is_active: true, return_to: '/activities' });
    const [selectedPhotos, setSelectedPhotos] = useState<File[]>([]);
    const [photoBusy, setPhotoBusy] = useState(false);
    const [photoError, setPhotoError] = useState('');
    const [photoProgress, setPhotoProgress] = useState('');
    const [photoItems, setPhotoItems] = useState<Evidence[]>([]);
    const [photoBefore, setPhotoBefore] = useState(0);
    const [photoLoading, setPhotoLoading] = useState(false);
    const [galleryError, setGalleryError] = useState('');
    const [photoVersion, setPhotoVersion] = useState(0);
    const [evidenceChanges, setEvidenceChanges] = useState<Record<number, number>>({});
    const galleryRequest = useRef<AbortController | null>(null);
    const photoLock = useRef(false);
    const busy = form.processing || removal.processing || catalogForm.processing || photoBusy;
    const dateInvalid = Boolean(day && endDay && endDay < day);
    const filtered = activities.filter((a) => {
        if (a.status !== 'realizada') return false;
        if (dateInvalid) return false;
        if (day || endDay) {
            const date = activityDay(a.activity_at);
            if (!date || (day && date < day) || ((endDay || day) && date > (endDay || day))) return false;
        }
        return (
            (!ownOnly || a.is_own) &&
            (!sector || a.sector_id === Number(sector)) &&
            (!type || a.activity_type_id === Number(type)) &&
            norm(
                `${a.id} ${a.legacy_poa_folio ?? ''} ${a.activity_type_name} ${a.sector_name} ${a.description} ${a.owner_name} ${a.municipality} ${a.place} ${a.liaison ?? ''}`,
            ).includes(norm(query.trim()))
        );
    });
    const pages = Math.max(1, Math.ceil(filtered.length / pageSize));
    const currentPage = Math.min(page, pages);
    const visible = filtered.slice((currentPage - 1) * pageSize, currentPage * pageSize);
    const nearbyPages = Array.from(
        { length: Math.min(5, pages) },
        (_, i) => Math.max(1, Math.min(currentPage - 2, pages - 4)) + i,
    );
    const exportRows = (exportScope === 'filtradas' ? filtered : activities).filter((a) => a.status === 'realizada');
    const goPage = (target: number) => {
        if (!Number.isFinite(target)) return;
        setPage(Math.min(pages, Math.max(1, Math.trunc(target))));
        setPageInput('');
        setMenu(null);
    };
    const resetFilters = () => {
        setQuery('');
        setSector('');
        setType('');
        setDay('');
        setEndDay('');
        setOwnOnly(false);
        setPage(1);
        setPageInput('');
        setExportError('');
    };
    const exportActivities = () => {
        if (!canExportActivities) return;
        setExportError('');
        try {
            downloadPoa(exportRows, canViewContact, exportScope);
        } catch (error) {
            setExportError(error instanceof Error ? error.message : 'No se pudo generar el archivo Excel.');
        }
    };
    const row = modal && 'row' in modal ? modal.row : null;
    const editing = modal?.mode === 'edit';
    const creating = modal?.mode === 'create';
    const completing =
        editing && row?.id === completion?.id && (row?.status === 'programada' || row?.status === 'pospuesta');
    const capturing = creating || completing;
    const photoActivity =
        modal?.mode === 'photos'
            ? modal.activityId
            : modal?.mode === 'view' || modal?.mode === 'edit'
              ? (row?.id ?? null)
              : null;
    const changingLocation = form.data.location_source !== '';

    useEffect(() => {
        const dialog = dialogRef.current;
        if (quickCatalog && dialog?.open) dialog.close();
        if (!quickCatalog && modal && dialog && !dialog.open) dialog.showModal();
        if (!modal && dialog?.open) dialog.close();
    }, [modal, quickCatalog]);
    useEffect(() => {
        const outside = (e: MouseEvent) => {
            if (!(e.target instanceof Element) || !e.target.closest('[data-activity-menu]')) setMenu(null);
        };
        document.addEventListener('click', outside);
        return () => {
            document.removeEventListener('click', outside);
            gpsToken.current++;
        };
    }, []);
    async function loadEvidence(id: number, before = 0) {
        galleryRequest.current?.abort();
        const request = new AbortController();
        galleryRequest.current = request;
        setPhotoLoading(true);
        setGalleryError('');
        try {
            const response = await fetch(`/activities/${id}/photos${before ? `?before=${before}` : ''}`, {
                credentials: 'same-origin',
                headers: { Accept: 'application/json' },
                signal: request.signal,
                cache: 'no-store',
            });
            if (!response.ok) throw new Error('No se pudieron consultar las fotografías.');
            const data: EvidencePage = await response.json();
            if (!Array.isArray(data.photos)) throw new Error('Respuesta de fotografías inválida.');
            if (!request.signal.aborted) {
                setPhotoItems((old) =>
                    before ? [...old, ...data.photos.filter((p) => !old.some((v) => v.id === p.id))] : data.photos,
                );
                setPhotoBefore(data.next_before || 0);
            }
        } catch (error) {
            if (!request.signal.aborted)
                setGalleryError(error instanceof Error ? error.message : 'No se pudieron consultar las fotografías.');
        } finally {
            if (!request.signal.aborted) setPhotoLoading(false);
        }
    }
    useEffect(() => {
        setPhotoItems([]);
        setPhotoBefore(0);
        setGalleryError('');
        setPhotoLoading(false);
        if (photoActivity !== null) void loadEvidence(photoActivity);
        return () => galleryRequest.current?.abort();
    }, [photoActivity, photoVersion]);

    function selectEvidence(files: FileList | null) {
        if (!files || busy) return;
        const incoming = Array.from(files);
        const accepted = incoming.filter(
            (file) =>
                file.size > 0 && file.size <= 25 * 1024 * 1024 && /^image\/(jpeg|png|webp|heic|heif)$/i.test(file.type),
        );
        setSelectedPhotos((old) => [
            ...old,
            ...accepted.filter(
                (file) =>
                    !old.some(
                        (v) => v.name === file.name && v.size === file.size && v.lastModified === file.lastModified,
                    ),
            ),
        ]);
        setPhotoError(
            accepted.length === incoming.length
                ? ''
                : 'Algunos archivos no son fotografías compatibles o superan 25 MB.',
        );
    }

    async function uploadEvidence(id: number, files: File[]) {
        if (!files.length || photoLock.current) return false;
        photoLock.current = true;
        setPhotoBusy(true);
        setPhotoError('');
        const errors: string[] = [];
        let uploaded = 0;
        try {
            for (let i = 0; i < files.length; i++) {
                const file = files[i];
                setPhotoProgress(`Enviando fotografía ${i + 1} de ${files.length}...`);
                try {
                    const image = await compressEvidence(file);
                    const response = await fetch(`/activities/${id}/photos`, {
                        method: 'POST',
                        credentials: 'same-origin',
                        headers: evidenceHeaders(),
                        body: JSON.stringify({ image }),
                    });
                    if (!response.ok) {
                        const data = await response.json().catch(() => null);
                        const message = data?.errors?.image;
                        throw new Error(
                            (Array.isArray(message) ? message[0] : message) ||
                                (response.status === 403
                                    ? 'Sin permiso para adjuntar fotografías.'
                                    : response.status === 404
                                      ? 'No se encontró la ruta o la actividad. Comprueba que el servidor esté actualizado.'
                                      : `Error del servidor (${response.status}).`),
                        );
                    }
                    const data: Evidence = await response.json();
                    if (!Number.isSafeInteger(data.id) || data.id <= 0) throw new Error('No se confirmó la recepción.');
                    uploaded++;
                    setSelectedPhotos((old) => old.filter((v) => v !== file));
                } catch (error) {
                    errors.push(`${file.name}: ${error instanceof Error ? error.message : 'No se pudo enviar.'}`);
                }
            }
        } finally {
            photoLock.current = false;
            setPhotoBusy(false);
            setPhotoProgress(`${uploaded} de ${files.length} fotografías confirmadas.`);
            setPhotoError(errors.join('\n'));
            setPhotoVersion((v) => v + 1);
            if (uploaded > 0) setEvidenceChanges((old) => ({ ...old, [id]: (old[id] ?? 0) + 1 }));
        }
        return errors.length === 0 && uploaded === files.length;
    }

    async function uploadAfterSave(id: number, files: File[]) {
        resetGPS();
        form.reset();
        setModal({ mode: 'photos', activityId: id });
        if (await uploadEvidence(id, files)) finish();
    }

    function resetGPS() {
        gpsToken.current++;
        setGpsBusy(false);
        setGpsError('');
        setGpsNotice('');
    }
    function open(next: Modal) {
        if (busy || (selectedPhotos.length > 0 && !window.confirm('Hay fotografías sin enviar. ¿Deseas descartarlas?')))
            return;
        if (next.mode === 'create' && !canCreateActivities) return;
        if (next.mode === 'edit' && !next.row.can_edit) return;
        if (next.mode === 'delete' && !next.row.can_delete) return;
        resetGPS();
        setMenu(null);
        form.clearErrors();
        removal.clearErrors();
        removal.setData('deletion_reason', '');
        setSelectedPhotos([]);
        setPhotoError('');
        setPhotoProgress('');
        if (next.mode === 'edit') {
            const a = next.row;
            form.setData({
                ...blank(),
                sector_id: a.sector_id,
                activity_type_id: a.activity_type_id,
                status: 'realizada',
                municipality: a.municipality,
                street: a.street ?? '',
                street_number: a.street_number ?? '',
                neighborhood: a.neighborhood ?? '',
                liaison: a.liaison ?? '',
                operational_cell: a.operational_cell ?? '',
                official_unit: a.official_unit ?? '',
                description: a.description,
                attendees: a.attendees,
                children: a.children,
                students: a.students,
                attendance_notes: a.attendance_notes ?? '',
                agreements: a.agreements ?? '',
                contact: canViewContact ? (a.contact ?? '') : '',
            });
        } else form.setData(blank());
        setModal(next);
    }
    function close() {
        if (busy || (selectedPhotos.length && !window.confirm('Hay fotografías sin enviar. ¿Deseas descartarlas?')))
            return;
        resetGPS();
        setModal(null);
        setSelectedPhotos([]);
        setPhotoError('');
        setPhotoProgress('');
        form.clearErrors();
        removal.clearErrors();
    }
    function finish() {
        resetGPS();
        setModal(null);
        setSelectedPhotos([]);
        setPhotoError('');
        setPhotoProgress('');
        form.reset();
        removal.reset();
    }
    function requestGPS() {
        if (!capturing && !(editing && canManualLocation)) return;
        resetGPS();
        if (!window.isSecureContext || !navigator.geolocation) {
            setGpsError('La geolocalización requiere HTTPS o localhost y un navegador compatible.');
            return;
        }
        const token = ++gpsToken.current;
        setGpsBusy(true);
        navigator.geolocation.getCurrentPosition(
            async (p) => {
                if (token !== gpsToken.current) return;
                form.setData((d) => ({
                    ...d,
                    latitude: p.coords.latitude,
                    longitude: p.coords.longitude,
                    location_source: 'gps',
                    location_accuracy_m: p.coords.accuracy,
                }));
                form.clearErrors('latitude', 'longitude', 'location_source', 'location_accuracy_m');
                if (!reverseGeocodingEnabled) {
                    setGpsNotice(
                        'Coordenadas obtenidas. Completa el domicilio manualmente; la geocodificación inversa no está configurada.',
                    );
                    setGpsBusy(false);
                    return;
                }
                try {
                    const cookie = document.cookie.split('; ').find((v) => v.startsWith('XSRF-TOKEN='));
                    const headers: Record<string, string> = {
                        Accept: 'application/json',
                        'Content-Type': 'application/json',
                    };
                    if (cookie) headers['X-XSRF-TOKEN'] = decodeURIComponent(cookie.slice('XSRF-TOKEN='.length));
                    const response = await fetch('/activities/reverse-geocode', {
                        method: 'POST',
                        credentials: 'same-origin',
                        headers,
                        body: JSON.stringify({ latitude: p.coords.latitude, longitude: p.coords.longitude }),
                    });
                    if (!response.ok) throw new Error('Geocodificación no disponible');
                    const address: Partial<
                        Record<'street' | 'street_number' | 'neighborhood' | 'municipality', string>
                    > = await response.json();
                    if (token !== gpsToken.current) return;
                    form.setData((d) => ({
                        ...d,
                        street:
                            d.street === form.data.street && address.street ? address.street.slice(0, 180) : d.street,
                        street_number:
                            d.street_number === form.data.street_number && address.street_number
                                ? address.street_number.slice(0, 40)
                                : d.street_number,
                        neighborhood:
                            d.neighborhood === form.data.neighborhood && address.neighborhood
                                ? address.neighborhood.slice(0, 180)
                                : d.neighborhood,
                        municipality:
                            d.municipality === form.data.municipality &&
                            address.municipality &&
                            municipalities.includes(address.municipality)
                                ? address.municipality
                                : d.municipality,
                    }));
                    form.clearErrors('street', 'street_number', 'neighborhood', 'municipality');
                    setGpsNotice(
                        'Revisa el domicilio sugerido y completa los datos faltantes. © OpenStreetMap contributors.',
                    );
                } catch {
                    if (token === gpsToken.current)
                        setGpsNotice(
                            'Coordenadas obtenidas, pero no se pudo consultar el domicilio. Captúralo manualmente.',
                        );
                } finally {
                    if (token === gpsToken.current) setGpsBusy(false);
                }
            },
            (err) => {
                if (token !== gpsToken.current) return;
                setGpsBusy(false);
                setGpsError(
                    err.code === 1
                        ? 'Permite el acceso a la ubicación en tu navegador.'
                        : err.code === 3
                          ? 'No se obtuvo la ubicación a tiempo. Intenta de nuevo.'
                          : 'No se pudo determinar la ubicación.',
                );
            },
            { enableHighAccuracy: true, timeout: 20000, maximumAge: 0 },
        );
    }
    function changeSource(value: Source) {
        resetGPS();
        form.setData((d) => ({
            ...d,
            location_source: value,
            latitude: null,
            longitude: null,
            location_accuracy_m: null,
            location_override_reason: '',
        }));
    }
    function focusFirstError() {
        requestAnimationFrame(() => {
            const first = dialogRef.current?.querySelector<HTMLElement>('[data-field-error="true"]');
            if (!first) return;
            first.scrollIntoView({ behavior: 'smooth', block: 'center' });
            const control = first.querySelector<HTMLElement>('input:not([readonly]), select, textarea, button');
            control?.focus({ preventScroll: true });
        });
    }
    useEffect(() => {
        if (modal && (Object.keys(form.errors).length || Object.keys(removal.errors).length)) focusFirstError();
    }, [form.errors, removal.errors, modal]);
    function submit(e: FormEvent<HTMLFormElement>) {
        e.preventDefault();
        if (busy || gpsBusy) return;
        const options = { preserveScroll: true, onSuccess: finish, onError: focusFirstError };
        if (modal?.mode === 'delete' && row?.can_delete) {
            removal.clearErrors();
            if (!removal.data.deletion_reason.trim()) {
                removal.setError('deletion_reason', 'Indica el motivo de eliminación.');
                return;
            }
            removal.delete(`/activities/${row.id}`, options);
            return;
        }
        if (!(creating && canCreateActivities) && !(editing && row?.can_edit)) return;
        const d = form.data;
        const errors: Partial<Record<keyof Form, string>> = {};
        if (!d.sector_id) errors.sector_id = 'Selecciona un sector.';
        if (!d.activity_type_id) errors.activity_type_id = 'Selecciona un tipo de actividad.';
        if (!municipalities.includes(d.municipality)) errors.municipality = 'Selecciona un municipio.';
        if (!d.street.trim()) errors.street = 'Captura la calle.';
        if (!d.street_number.trim()) errors.street_number = 'Captura el número exterior o S/N.';
        if (!d.neighborhood.trim()) errors.neighborhood = 'Captura la colonia o localidad.';
        if (!d.description.trim()) errors.description = 'Captura la descripción.';
        if (d.attendees === null || !Number.isInteger(d.attendees) || d.attendees < 1 || d.attendees > 4294967295)
            errors.attendees = 'Registra al menos un asistente (número entero válido).';
        for (const key of ['children', 'students'] as const) {
            const n = d[key];
            if (n !== null && (!Number.isInteger(n) || n < 0 || n > 4294967295))
                errors[key] = 'Captura un número entero no negativo.';
        }
        if (canManualDate && d.activity_at && !d.date_override_reason.trim())
            errors.date_override_reason = 'Indica el motivo de captura manual.';
        if (capturing || changingLocation) {
            if (!d.location_source) errors.location_source = 'Obtén la ubicación antes de guardar.';
            else {
                if (d.latitude === null || !Number.isFinite(d.latitude) || d.latitude < -90 || d.latitude > 90)
                    errors.latitude = 'Latitud inválida.';
                if (d.longitude === null || !Number.isFinite(d.longitude) || d.longitude < -180 || d.longitude > 180)
                    errors.longitude = 'Longitud inválida.';
                if (
                    d.location_source === 'gps' &&
                    (d.location_accuracy_m === null ||
                        !Number.isFinite(d.location_accuracy_m) ||
                        d.location_accuracy_m < 0 ||
                        d.location_accuracy_m > 99999999.99)
                )
                    errors.location_accuracy_m = 'Obtén nuevamente la ubicación GPS.';
                if (((editing && !completing) || d.location_source === 'manual') && !d.location_override_reason.trim())
                    errors.location_override_reason = 'Indica el motivo de corrección o captura manual.';
            }
        }
        form.clearErrors();
        if (Object.keys(errors).length) {
            form.setError(errors);
            return;
        }
        if (creating) {
            const files = [...selectedPhotos];
            form.post('/activities', {
                ...options,
                onSuccess: (page) => {
                    const id = Number(new URL(page.url, window.location.origin).searchParams.get('created_activity'));
                    if (!files.length) {
                        finish();
                        return;
                    }
                    if (!Number.isSafeInteger(id) || id <= 0) {
                        finish();
                        window.alert(
                            'La actividad se guardó, pero no se recibió su folio para adjuntar fotografías. Abre su detalle y vuelve a seleccionar las imágenes.',
                        );
                        return;
                    }
                    return uploadAfterSave(id, files);
                },
            });
        } else if (row?.can_edit) {
            const id = row.id;
            const files = [...selectedPhotos];
            form.put(completing ? `/activities/agenda/${id}/complete` : `/activities/${id}`, {
                ...options,
                onSuccess: () => {
                    if (!files.length) {
                        finish();
                        return;
                    }
                    return uploadAfterSave(id, files);
                },
            });
        }
    }
    function selectOptions(options: Option[], current: number) {
        return options
            .filter((o) => o.is_active || (editing && o.id === current))
            .map((o) => (
                <option key={o.id} value={o.id}>
                    {o.name}
                    {!o.is_active ? ' (inactivo)' : ''}
                </option>
            ));
    }
    function openQuickCatalog(kind: 'sector' | 'type') {
        if (!canCreateActivityCatalogs || catalogForm.processing) return;
        catalogForm.reset();
        catalogForm.clearErrors();
        setQuickCatalog(kind);
    }
    function submitQuickCatalog(e: FormEvent<HTMLFormElement>) {
        e.preventDefault();
        if (!quickCatalog || catalogForm.processing) return;
        catalogForm.post(
            quickCatalog === 'sector' ? '/settings/activity-catalogs/sectors' : '/settings/activity-catalogs/types',
            {
                preserveScroll: true,
                preserveState: true,
                onSuccess: () => {
                    setQuickCatalog(null);
                    catalogForm.reset();
                },
            },
        );
    }
    function textField(
        key: 'street' | 'street_number' | 'neighborhood' | 'liaison' | 'operational_cell' | 'official_unit' | 'contact',
        label: string,
        max: number,
        required = false,
    ) {
        return (
            <Field label={label} error={form.errors[key]}>
                <input
                    className={fieldClass}
                    required={required}
                    maxLength={max}
                    value={form.data[key]}
                    onChange={(e) => form.setData(key, e.target.value)}
                />
            </Field>
        );
    }
    function area(
        key: 'description' | 'attendance_notes' | 'agreements' | 'date_override_reason' | 'location_override_reason',
        label: string,
        max: number,
        required = false,
    ) {
        return (
            <Field label={label} error={form.errors[key]}>
                <textarea
                    rows={key === 'description' ? 4 : 2}
                    className={fieldClass}
                    required={required}
                    maxLength={max}
                    value={form.data[key]}
                    onChange={(e) => form.setData(key, e.target.value)}
                />
            </Field>
        );
    }
    function evidencePanel(id: number | null, canAdd: boolean) {
        return (
            <section className="space-y-4 rounded-lg border border-slate-200 p-4">
                <div className="flex flex-wrap items-center justify-between gap-2">
                    <h3 className="flex items-center gap-2 text-sm font-bold text-[#152238]">
                        <Icon name="image" className="h-5 w-5 text-[#79529b]" /> Evidencias fotográficas
                    </h3>
                    {id !== null && (
                        <span className="text-xs text-slate-500">
                            {photoItems.length}
                            {photoBefore ? '+' : ''} fotografías
                        </span>
                    )}
                </div>
                {id !== null && (
                    <>
                        {photoLoading && !photoItems.length && (
                            <p role="status" className="text-xs text-slate-500">
                                Consultando fotografías...
                            </p>
                        )}
                        {galleryError && (
                            <div className="space-y-2">
                                <p role="alert" className="text-xs text-red-700">
                                    {galleryError}
                                </p>
                                <button type="button" className={secondary} onClick={() => void loadEvidence(id)}>
                                    Reintentar consulta
                                </button>
                            </div>
                        )}
                        {!photoLoading && !galleryError && !photoItems.length && (
                            <p className="text-xs text-slate-500">No hay fotografías registradas.</p>
                        )}
                        {photoItems.length > 0 && (
                            <EvidenceGallery
                                key={id}
                                activityId={id}
                                photos={photoItems}
                                hasMore={photoBefore > 0}
                                busy={photoLoading}
                                error={galleryError}
                                onLoadMore={() => loadEvidence(id, photoBefore)}
                            />
                        )}
                        {photoBefore > 0 && (
                            <button
                                type="button"
                                disabled={photoLoading || photoBusy}
                                className={secondary}
                                onClick={() => void loadEvidence(id, photoBefore)}
                            >
                                {photoLoading ? 'Cargando...' : 'Ver más fotografías'}
                            </button>
                        )}
                    </>
                )}
                {canAdd && (
                    <>
                        <p className="text-xs leading-5 text-slate-500">
                            Selecciona las fotografías necesarias. Se comprimen y se almacenan de forma privada; no
                            adjuntes imágenes sensibles sin autorización.
                        </p>
                        <div className="flex flex-wrap gap-2">
                            <label
                                className={`${secondary} cursor-pointer ${busy ? 'pointer-events-none opacity-50' : ''}`}
                            >
                                <Icon name="plus" /> Seleccionar fotografías
                                <input
                                    type="file"
                                    multiple
                                    accept="image/jpeg,image/png,image/webp,image/heic,image/heif"
                                    disabled={busy}
                                    className="sr-only"
                                    onChange={(e) => {
                                        selectEvidence(e.target.files);
                                        e.target.value = '';
                                    }}
                                />
                            </label>
                            <label
                                className={`${secondary} cursor-pointer ${busy ? 'pointer-events-none opacity-50' : ''}`}
                            >
                                <Icon name="image" /> Tomar foto
                                <input
                                    type="file"
                                    accept="image/*"
                                    capture="environment"
                                    disabled={busy}
                                    className="sr-only"
                                    onChange={(e) => {
                                        selectEvidence(e.target.files);
                                        e.target.value = '';
                                    }}
                                />
                            </label>
                        </div>
                        {selectedPhotos.length > 0 && (
                            <>
                                <p className="text-xs font-semibold text-[#79529b]">
                                    {selectedPhotos.length} fotografías pendientes de enviar
                                </p>
                                <div className="grid grid-cols-2 gap-3 sm:grid-cols-3">
                                    {selectedPhotos.map((file, i) => (
                                        <div
                                            key={`${file.name}-${file.lastModified}-${i}`}
                                            className="min-w-0 rounded-lg border border-slate-200 p-2"
                                        >
                                            <Preview file={file} />
                                            <p title={file.name} className="mt-2 truncate text-xs text-slate-600">
                                                {file.name}
                                            </p>
                                            <button
                                                type="button"
                                                disabled={busy}
                                                className="mt-1 text-xs font-semibold text-red-700 disabled:opacity-50"
                                                onClick={() =>
                                                    setSelectedPhotos((old) => old.filter((v) => v !== file))
                                                }
                                            >
                                                Quitar
                                            </button>
                                        </div>
                                    ))}
                                </div>
                                {id === null || editing ? (
                                    <p className="text-xs text-slate-500">
                                        Se enviarán automáticamente al guardar la actividad.
                                    </p>
                                ) : (
                                    <button
                                        type="button"
                                        className={primary}
                                        disabled={busy}
                                        onClick={async () => {
                                            if (
                                                (await uploadEvidence(id, [...selectedPhotos])) &&
                                                modal?.mode === 'photos'
                                            )
                                                finish();
                                        }}
                                    >
                                        {photoBusy
                                            ? 'Enviando...'
                                            : modal?.mode === 'photos'
                                              ? 'Reintentar fotografías pendientes'
                                              : 'Subir fotografías seleccionadas'}
                                    </button>
                                )}
                            </>
                        )}
                        {photoProgress && (
                            <p role="status" className="text-xs font-semibold text-[#79529b]">
                                {photoProgress}
                            </p>
                        )}
                        {photoError && (
                            <p
                                role="alert"
                                className="whitespace-pre-wrap rounded-lg border border-red-200 bg-red-50 p-3 text-xs text-red-700"
                            >
                                {photoError}
                            </p>
                        )}
                    </>
                )}
            </section>
        );
    }
    const errorMessages = Array.from(
        new Set(Object.values(modal?.mode === 'delete' ? removal.errors : form.errors)),
    ).filter(Boolean);
    return (
        <AppLayout
            user={user}
            title="Actividades"
            canViewSettings={canViewSettings}
            canManageSettings={canManageSettings}
        >
            <Head title="Actividades institucionales" />
            <div className="mx-auto max-w-[1440px] px-4 py-8 sm:px-6 lg:px-10">
                <section className="relative overflow-hidden rounded-xl bg-[#152238] px-6 py-9 text-white sm:px-10">
                    <div className="pointer-events-none absolute -right-20 -top-48 h-[480px] w-[480px] rounded-full border border-white/10" />
                    <div className="relative flex flex-wrap items-center justify-between gap-5">
                        <div>
                            <p className="text-[10px] font-semibold uppercase tracking-[0.23em] text-[#c4a9e0]">
                                Proximidad social
                            </p>
                            <h1 className="mt-3 text-3xl font-bold">Actividades institucionales</h1>
                            <p className="mt-3 text-sm text-slate-300">
                                {canViewAllActivities
                                    ? 'Consulta de actividades realizadas por el personal. La planeación se gestiona en la agenda.'
                                    : 'Registro de tus actividades realizadas. La planeación se gestiona en la agenda.'}
                            </p>
                        </div>
                        {canCreateActivities && (
                            <button type="button" className={primary} onClick={() => open({ mode: 'create' })}>
                                <Icon name="plus" /> Registrar actividad
                            </button>
                        )}
                    </div>
                </section>
                {status && (
                    <div
                        role="status"
                        className="mt-5 rounded-lg border border-emerald-200 bg-emerald-50 p-4 text-sm text-emerald-800"
                    >
                        {status}
                    </div>
                )}
                <section className="mt-6 rounded-xl border border-slate-200 bg-white p-5 shadow-sm">
                    <div className="flex flex-wrap items-center justify-between gap-3">
                        <div>
                            <h2 className="font-bold text-[#152238]">Registro de actividades</h2>
                            <p className="mt-1 text-xs text-slate-500">
                                {filtered.length} de {activities.length} registros disponibles
                            </p>
                        </div>
                        {canViewAllActivities && (
                            <label className="flex items-center gap-2 text-sm text-slate-600">
                                <input
                                    type="checkbox"
                                    checked={ownOnly}
                                    onChange={(e) => {
                                        setOwnOnly(e.target.checked);
                                        setPage(1);
                                        setPageInput('');
                                    }}
                                />{' '}
                                Solo mis actividades
                            </label>
                        )}
                    </div>
                    <div className="mt-4 grid gap-3 sm:grid-cols-2 xl:grid-cols-4">
                        <Field label="Buscar">
                            <input
                                type="search"
                                className={fieldClass}
                                placeholder="Folio, lugar o descripción"
                                value={query}
                                onChange={(e) => {
                                    setQuery(e.target.value);
                                    setPage(1);
                                    setPageInput('');
                                }}
                            />
                        </Field>
                        <Field label="Sector">
                            <select
                                className={fieldClass}
                                value={sector}
                                onChange={(e) => {
                                    setSector(e.target.value);
                                    setPage(1);
                                    setPageInput('');
                                }}
                            >
                                <option value="">Todos los sectores</option>
                                {sectors.map((o) => (
                                    <option key={o.id} value={o.id}>
                                        {o.name}
                                    </option>
                                ))}
                            </select>
                        </Field>
                        <Field label="Tipo de actividad">
                            <select
                                className={fieldClass}
                                value={type}
                                onChange={(e) => {
                                    setType(e.target.value);
                                    setPage(1);
                                    setPageInput('');
                                }}
                            >
                                <option value="">Todos los tipos</option>
                                {types.map((o) => (
                                    <option key={o.id} value={o.id}>
                                        {o.name}
                                    </option>
                                ))}
                            </select>
                        </Field>
                        <Field label="Día o fecha inicial">
                            <input
                                type="date"
                                className={fieldClass}
                                value={day}
                                onChange={(e) => {
                                    setDay(e.target.value);
                                    setPage(1);
                                    setPageInput('');
                                }}
                            />
                        </Field>
                        <Field
                            label="Hasta (opcional)"
                            error={dateInvalid ? 'Debe ser igual o posterior a la fecha inicial.' : undefined}
                        >
                            <input
                                type="date"
                                min={day || undefined}
                                className={fieldClass}
                                value={endDay}
                                onChange={(e) => {
                                    setEndDay(e.target.value);
                                    setPage(1);
                                    setPageInput('');
                                }}
                            />
                        </Field>
                        <Field label="Registros por página">
                            <select
                                className={fieldClass}
                                value={pageSize}
                                onChange={(e) => {
                                    setPageSize(Number(e.target.value));
                                    setPage(1);
                                    setPageInput('');
                                }}
                            >
                                {[12, 24, 48, 96].map((size) => (
                                    <option key={size} value={size}>
                                        {size}
                                    </option>
                                ))}
                            </select>
                        </Field>
                        <div className="flex items-end">
                            <button type="button" className={`${secondary} w-full`} onClick={resetFilters}>
                                Limpiar filtros
                            </button>
                        </div>
                    </div>
                    <div className="mt-5 flex flex-wrap items-end justify-between gap-3 border-t border-slate-100 pt-4">
                        <div className="text-xs text-slate-500">
                            <p className="font-semibold text-slate-700">
                                {filtered.length
                                    ? `Mostrando ${(currentPage - 1) * pageSize + 1}–${Math.min(currentPage * pageSize, filtered.length)} de ${filtered.length} actividades`
                                    : 'Sin resultados'}
                            </p>
                            <p className="mt-1">
                                Selecciona un día o agrega una fecha final para consultar un periodo.
                            </p>
                        </div>
                        {canExportActivities && (
                            <div className="flex flex-wrap items-end gap-2">
                                <Field label="Exportar POA">
                                    <select
                                        className={fieldClass}
                                        value={exportScope}
                                        onChange={(e) => {
                                            setExportScope(e.target.value === 'todas' ? 'todas' : 'filtradas');
                                            setExportError('');
                                        }}
                                    >
                                        <option value="filtradas">Resultados filtrados ({filtered.length})</option>
                                        <option value="todas">Todas las realizadas ({activities.length})</option>
                                    </select>
                                </Field>
                                <button
                                    type="button"
                                    className="inline-flex items-center justify-center gap-2 rounded-lg bg-emerald-700 px-4 py-2.5 text-sm font-semibold text-white hover:bg-emerald-800 disabled:opacity-50"
                                    disabled={!exportRows.length}
                                    onClick={exportActivities}
                                >
                                    Descargar Excel (.xlsx)
                                </button>
                            </div>
                        )}
                    </div>
                    {exportError && (
                        <p role="alert" className="mt-3 text-sm text-red-700">
                            {exportError}
                        </p>
                    )}
                </section>
                {visible.length ? (
                    <div className="mt-6 grid gap-5 md:grid-cols-2 xl:grid-cols-3">
                        {visible.map((a) => (
                            <article
                                key={a.id}
                                className="relative flex min-w-0 flex-col rounded-xl border border-slate-200 bg-white shadow-sm transition hover:border-[#79529b]/40 hover:shadow-md"
                            >
                                <button
                                    type="button"
                                    onClick={() => open({ mode: 'view', row: a })}
                                    className="flex min-h-[240px] w-full flex-1 flex-col rounded-xl p-5 text-left focus-visible:outline-[#79529b]"
                                >
                                    <div className="flex w-full items-center justify-between gap-3 pr-8">
                                        <span className="text-xs font-bold text-[#79529b]">
                                            FOLIO {String(a.id).padStart(6, '0')}
                                        </span>
                                        <StatusTag value={a.status} />
                                    </div>
                                    <h3 className="mt-4 break-words text-lg font-bold text-[#152238]">
                                        {a.activity_type_name}
                                    </h3>
                                    <p className="mt-1 text-xs font-semibold text-[#79529b]">{a.sector_name}</p>
                                    <p className="mt-3 line-clamp-3 break-words text-sm leading-6 text-slate-600">
                                        {a.description}
                                    </p>
                                    <div className="mt-auto w-full pt-4 text-xs text-slate-500">
                                        <div className="flex items-center gap-2 border-t border-slate-100 pt-3">
                                            <Icon name="map" className="h-4 w-4 shrink-0" />
                                            <span className="truncate">
                                                {a.municipality} · {a.place}
                                            </span>
                                        </div>
                                        <div className="mt-2 flex items-center gap-2">
                                            <Icon name="clock" className="h-4 w-4 shrink-0" />
                                            {fmt(a.activity_at)}
                                        </div>
                                        <div className="mt-2 flex items-center gap-2">
                                            <Icon name="user" className="h-4 w-4 shrink-0" />
                                            {a.is_own ? 'Mi actividad' : a.owner_name}
                                        </div>
                                    </div>
                                </button>
                                {((a.photo_count ?? 0) > 0 || evidenceChanges[a.id] > 0) && (
                                    <div className="px-5 pb-5">
                                        <EvidenceCarousel
                                            key={`${a.id}-${a.photo_count}-${evidenceChanges[a.id] ?? 0}`}
                                            activityId={a.id}
                                            count={a.photo_count ?? 0}
                                            compact
                                        />
                                    </div>
                                )}
                                <div data-activity-menu className="absolute right-3 top-3">
                                    <button
                                        type="button"
                                        aria-label={`Acciones de actividad ${a.id}`}
                                        aria-expanded={menu === a.id}
                                        className="rounded-md px-2 py-1 font-bold text-slate-500 hover:bg-slate-100"
                                        onClick={() => setMenu(menu === a.id ? null : a.id)}
                                    >
                                        ⋮
                                    </button>
                                    {menu === a.id && (
                                        <div className="absolute right-0 z-10 mt-1 w-52 rounded-lg border border-slate-200 bg-white p-1 shadow-lg">
                                            <button
                                                type="button"
                                                className="block w-full rounded px-3 py-2 text-left text-sm font-semibold text-emerald-700 hover:bg-emerald-50"
                                                onClick={() => {
                                                    setMenu(null);
                                                    void shareActivityOnWhatsApp(a);
                                                }}
                                            >
                                                Compartir por WhatsApp
                                            </button>
                                            {a.can_edit && (
                                                <button
                                                    type="button"
                                                    className="block w-full rounded px-3 py-2 text-left text-sm hover:bg-slate-50"
                                                    onClick={() => open({ mode: 'edit', row: a })}
                                                >
                                                    Editar
                                                </button>
                                            )}
                                            {a.can_delete && (
                                                <button
                                                    type="button"
                                                    className="block w-full rounded px-3 py-2 text-left text-sm text-red-700 hover:bg-red-50"
                                                    onClick={() => open({ mode: 'delete', row: a })}
                                                >
                                                    Eliminar
                                                </button>
                                            )}
                                        </div>
                                    )}
                                </div>
                            </article>
                        ))}
                    </div>
                ) : (
                    <div className="mt-6 rounded-xl border border-slate-200 bg-white p-12 text-center">
                        <Icon name="clipboard" className="mx-auto h-12 w-12 text-[#79529b]" />
                        <h2 className="mt-4 font-bold text-[#152238]">
                            {activities.length ? 'No se encontraron actividades' : 'Sin actividades registradas'}
                        </h2>
                        <p className="mt-2 text-sm text-slate-500">
                            {activities.length
                                ? 'Modifica los filtros de búsqueda.'
                                : 'Aquí aparecerán los registros que tengas autorización de consultar.'}
                        </p>
                        {canCreateActivities && !activities.length && (
                            <button
                                type="button"
                                className={`${primary} mt-5`}
                                onClick={() => open({ mode: 'create' })}
                            >
                                Registrar actividad
                            </button>
                        )}
                    </div>
                )}
                {pages > 1 && (
                    <nav
                        aria-label="Paginación de actividades"
                        className="mt-6 flex flex-wrap items-center justify-center gap-2 rounded-xl border border-slate-200 bg-white p-4"
                    >
                        <button
                            type="button"
                            className={secondary}
                            disabled={currentPage === 1}
                            onClick={() => goPage(1)}
                        >
                            Primera
                        </button>
                        <button
                            type="button"
                            className={secondary}
                            disabled={currentPage === 1}
                            onClick={() => goPage(currentPage - 1)}
                        >
                            Anterior
                        </button>
                        {nearbyPages.map((n) => (
                            <button
                                key={n}
                                type="button"
                                aria-current={n === currentPage ? 'page' : undefined}
                                aria-label={`Página ${n}`}
                                className={n === currentPage ? primary : secondary}
                                onClick={() => goPage(n)}
                            >
                                {n}
                            </button>
                        ))}
                        <button
                            type="button"
                            className={secondary}
                            disabled={currentPage === pages}
                            onClick={() => goPage(currentPage + 1)}
                        >
                            Siguiente
                        </button>
                        <button
                            type="button"
                            className={secondary}
                            disabled={currentPage === pages}
                            onClick={() => goPage(pages)}
                        >
                            Última
                        </button>
                        <div className="flex items-center gap-2 sm:ml-3">
                            <label htmlFor="activity-page" className="text-xs text-slate-600">
                                Ir a página
                            </label>
                            <input
                                id="activity-page"
                                type="number"
                                min={1}
                                max={pages}
                                value={pageInput}
                                placeholder={String(currentPage)}
                                className={`${fieldClass} !w-20`}
                                onChange={(e) => setPageInput(e.target.value)}
                                onKeyDown={(e) => {
                                    if (e.key === 'Enter' && pageInput) goPage(Number(pageInput));
                                }}
                            />
                            <button
                                type="button"
                                className={secondary}
                                disabled={!pageInput}
                                onClick={() => goPage(Number(pageInput))}
                            >
                                Ir
                            </button>
                        </div>
                        <span className="w-full text-center text-xs text-slate-500">
                            Página {currentPage} de {pages}
                        </span>
                    </nav>
                )}
            </div>
            <dialog
                ref={dialogRef}
                aria-labelledby="activity-dialog-title"
                onCancel={(e) => {
                    e.preventDefault();
                    close();
                }}
                className="m-auto max-h-[90dvh] w-[calc(100%_-_2rem)] max-w-3xl overflow-y-auto rounded-xl border-0 bg-white p-0 text-slate-800 shadow-2xl backdrop:bg-slate-950/60"
            >
                {modal && (
                    <>
                        <header className="sticky top-0 z-10 flex items-center justify-between gap-3 border-b border-slate-200 bg-white px-5 py-4 sm:px-7">
                            <div>
                                <p className="text-[10px] font-semibold uppercase tracking-wider text-[#79529b]">
                                    Actividades institucionales
                                </p>
                                <h2 id="activity-dialog-title" className="mt-1 text-xl font-bold text-[#152238]">
                                    {completing
                                        ? 'Registrar realización de la actividad'
                                        : creating
                                          ? 'Registrar actividad'
                                          : editing
                                            ? 'Editar actividad'
                                            : modal.mode === 'delete'
                                              ? 'Eliminar actividad'
                                              : modal.mode === 'photos'
                                                ? `Actividad ${String(modal.activityId).padStart(6, '0')} guardada`
                                                : `Actividad ${String(row?.id).padStart(6, '0')}`}
                                </h2>
                            </div>
                            <button
                                type="button"
                                aria-label="Cerrar"
                                disabled={busy}
                                className={secondary}
                                onClick={close}
                            >
                                <Icon name="close" />
                            </button>
                        </header>
                        {modal.mode === 'view' && row && (
                            <div className="space-y-6 p-5 sm:p-7">
                                <div className="flex flex-wrap items-center gap-3">
                                    <h3 className="text-xl font-bold text-[#152238]">{row.activity_type_name}</h3>
                                    <StatusTag value={row.status} />
                                </div>
                                <dl className="grid gap-4 sm:grid-cols-2">
                                    <Detail label="Sector" value={row.sector_name} />
                                    <Detail label="Responsable" value={row.is_own ? 'Mi actividad' : row.owner_name} />
                                    <Detail label="Fecha de actividad" value={fmt(row.activity_at)} />
                                    {row.scheduled_at && (
                                        <Detail label="Fecha agendada" value={fmt(row.scheduled_at)} />
                                    )}
                                    <Detail label="Fecha de registro" value={fmt(row.created_at)} />
                                    <Detail label="Municipio" value={row.municipality} />
                                    <Detail label="Lugar" value={row.place} />
                                    <Detail label="Enlace de vinculación" value={row.liaison} />
                                    <Detail label="Célula / adscripción" value={row.operational_cell} />
                                    <Detail label="Unidad oficial y placas" value={row.official_unit} />
                                    <Detail label="Última actualización" value={fmt(row.updated_at)} />
                                </dl>
                                <dl className="space-y-4">
                                    <Detail label="Descripción" value={row.description} />
                                    <div className="grid grid-cols-3 gap-3 rounded-lg bg-slate-50 p-4">
                                        <Detail label="Asistentes" value={row.attendees} />
                                        <Detail label="Niños" value={row.children} />
                                        <Detail label="Alumnos" value={row.students} />
                                    </div>
                                    <Detail label="Observaciones de asistencia" value={row.attendance_notes} />
                                    <Detail label="Acuerdos" value={row.agreements} />
                                    {canViewContact && <Detail label="Contacto" value={row.contact} />}
                                </dl>
                                <section className="rounded-lg border border-slate-200 p-4">
                                    <h3 className="font-semibold text-[#152238]">Ubicación registrada</h3>
                                    {row.latitude != null && row.longitude != null ? (
                                        <>
                                            <p className="mt-2 text-sm">
                                                {row.latitude.toFixed(7)}, {row.longitude.toFixed(7)}
                                            </p>
                                            <p className="mt-1 text-xs text-slate-500">
                                                {row.location_source === 'manual' ? 'Captura manual' : 'GPS'}
                                                {row.location_accuracy_m != null
                                                    ? ` · Precisión aproximada: ${Math.round(row.location_accuracy_m)} m`
                                                    : ''}
                                            </p>
                                            <a
                                                className="mt-3 inline-flex items-center gap-2 text-sm font-semibold text-[#79529b] hover:underline"
                                                href={maps(row.latitude, row.longitude)}
                                                target="_blank"
                                                rel="noopener noreferrer"
                                            >
                                                <Icon name="map" /> Abrir en Google Maps
                                            </a>
                                        </>
                                    ) : (
                                        <p className="mt-2 text-sm text-slate-500">Sin coordenadas registradas.</p>
                                    )}
                                </section>
                                {evidencePanel(row.id, row.can_edit)}
                                <div className="flex justify-end gap-3">
                                    {row.can_edit && (
                                        <button
                                            type="button"
                                            className={primary}
                                            onClick={() => open({ mode: 'edit', row })}
                                        >
                                            Editar actividad
                                        </button>
                                    )}
                                    <button type="button" className={secondary} onClick={close}>
                                        Cerrar
                                    </button>
                                </div>
                            </div>
                        )}
                        {modal.mode === 'photos' && (
                            <div className="space-y-4 p-5 sm:p-7">
                                <p className="text-sm text-emerald-800">
                                    La actividad ya está guardada. Si alguna fotografía falla, puedes reintentar el
                                    envío sin volver a guardar la actividad.
                                </p>
                                {evidencePanel(modal.activityId, true)}
                                <div className="flex justify-end">
                                    <button type="button" disabled={busy} className={secondary} onClick={close}>
                                        Cerrar
                                    </button>
                                </div>
                            </div>
                        )}
                        {modal.mode !== 'view' && modal.mode !== 'photos' && (
                            <form noValidate onSubmit={submit} className="space-y-6 p-5 sm:p-7">
                                {modal.mode === 'delete' ? (
                                    <>
                                        <p className="text-sm leading-6 text-slate-600">
                                            La actividad dejará de aparecer en el registro, pero se conservará su
                                            historial. Indica el motivo de eliminación.
                                        </p>
                                        <Field label="Motivo de eliminación" error={removal.errors.deletion_reason}>
                                            <textarea
                                                className={fieldClass}
                                                rows={4}
                                                required
                                                maxLength={500}
                                                value={removal.data.deletion_reason}
                                                onChange={(e) => removal.setData('deletion_reason', e.target.value)}
                                            />
                                        </Field>
                                    </>
                                ) : (
                                    <>
                                        {completing && (
                                            <p className="rounded-lg bg-violet-50 p-3 text-sm text-violet-900">
                                                Completa y verifica los resultados reales, la fecha y la ubicación. Se
                                                conservará el folio de agenda.
                                            </p>
                                        )}
                                        <fieldset
                                            disabled={busy}
                                            className="space-y-4 rounded-lg border border-slate-200 p-4"
                                        >
                                            <legend className="text-sm font-bold text-[#152238]">
                                                Ubicación geográfica
                                            </legend>
                                            {editing && !completing && row && (
                                                <p className="text-xs text-slate-500">
                                                    {row.latitude != null && row.longitude != null
                                                        ? `Coordenadas actuales: ${row.latitude}, ${row.longitude}.`
                                                        : 'Sin coordenadas actuales.'}{' '}
                                                    {!canManualLocation
                                                        ? 'No tienes permiso para modificarlas.'
                                                        : 'Se conservarán si no seleccionas una nueva ubicación.'}
                                                </p>
                                            )}
                                            {(capturing || canManualLocation) && (
                                                <>
                                                    <div
                                                        data-field-error={
                                                            form.errors.location_source ||
                                                            form.errors.location_accuracy_m
                                                                ? 'true'
                                                                : undefined
                                                        }
                                                        className={`flex flex-wrap gap-2 ${form.errors.location_source || form.errors.location_accuracy_m ? 'rounded-lg border border-red-500 p-2' : ''}`}
                                                    >
                                                        <button
                                                            type="button"
                                                            className={primary}
                                                            disabled={gpsBusy}
                                                            onClick={requestGPS}
                                                        >
                                                            <Icon name="map" />
                                                            {gpsBusy
                                                                ? 'Obteniendo ubicación...'
                                                                : 'Obtener mi ubicación actual'}
                                                        </button>
                                                        {canManualLocation && (
                                                            <button
                                                                type="button"
                                                                className={secondary}
                                                                onClick={() => changeSource('manual')}
                                                            >
                                                                Captura manual
                                                            </button>
                                                        )}
                                                        {editing && !completing && changingLocation && (
                                                            <button
                                                                type="button"
                                                                className={secondary}
                                                                onClick={() => changeSource('')}
                                                            >
                                                                Conservar ubicación anterior
                                                            </button>
                                                        )}
                                                    </div>
                                                    {gpsNotice && (
                                                        <p role="status" className="text-xs text-slate-600">
                                                            {gpsNotice}
                                                        </p>
                                                    )}
                                                    {gpsError && (
                                                        <p role="alert" className="text-xs text-red-700">
                                                            {gpsError}
                                                        </p>
                                                    )}
                                                    {form.errors.location_source && (
                                                        <p className="text-xs text-red-700">
                                                            {form.errors.location_source}
                                                        </p>
                                                    )}
                                                    {changingLocation && (
                                                        <>
                                                            <div className="grid gap-3 sm:grid-cols-2">
                                                                <Field label="Latitud *" error={form.errors.latitude}>
                                                                    <input
                                                                        className={fieldClass}
                                                                        type="number"
                                                                        min={-90}
                                                                        max={90}
                                                                        step="any"
                                                                        required
                                                                        readOnly={
                                                                            form.data.location_source !== 'manual'
                                                                        }
                                                                        value={form.data.latitude ?? ''}
                                                                        onChange={(e) =>
                                                                            form.setData(
                                                                                'latitude',
                                                                                e.target.value === ''
                                                                                    ? null
                                                                                    : Number(e.target.value),
                                                                            )
                                                                        }
                                                                    />
                                                                </Field>
                                                                <Field label="Longitud *" error={form.errors.longitude}>
                                                                    <input
                                                                        className={fieldClass}
                                                                        type="number"
                                                                        min={-180}
                                                                        max={180}
                                                                        step="any"
                                                                        required
                                                                        readOnly={
                                                                            form.data.location_source !== 'manual'
                                                                        }
                                                                        value={form.data.longitude ?? ''}
                                                                        onChange={(e) =>
                                                                            form.setData(
                                                                                'longitude',
                                                                                e.target.value === ''
                                                                                    ? null
                                                                                    : Number(e.target.value),
                                                                            )
                                                                        }
                                                                    />
                                                                </Field>
                                                            </div>
                                                            {form.data.location_accuracy_m != null && (
                                                                <p className="text-xs text-slate-500">
                                                                    Precisión aproximada:{' '}
                                                                    {Math.round(form.data.location_accuracy_m)} m
                                                                </p>
                                                            )}
                                                            {form.errors.location_accuracy_m && (
                                                                <p className="text-xs text-red-700">
                                                                    {form.errors.location_accuracy_m}
                                                                </p>
                                                            )}
                                                            {form.data.latitude !== null &&
                                                                form.data.longitude !== null && (
                                                                    <a
                                                                        href={maps(
                                                                            form.data.latitude,
                                                                            form.data.longitude,
                                                                        )}
                                                                        target="_blank"
                                                                        rel="noopener noreferrer"
                                                                        className="inline-flex items-center gap-2 text-sm font-semibold text-[#79529b] hover:underline"
                                                                    >
                                                                        <Icon name="map" /> Abrir ubicación en Google
                                                                        Maps
                                                                    </a>
                                                                )}
                                                            {((editing && !completing) ||
                                                                form.data.location_source === 'manual') &&
                                                                area(
                                                                    'location_override_reason',
                                                                    'Motivo de la ubicación manual o corrección *',
                                                                    500,
                                                                    true,
                                                                )}
                                                        </>
                                                    )}
                                                </>
                                            )}
                                        </fieldset>
                                        <fieldset disabled={busy} className="space-y-4">
                                            <legend className="mb-3 text-sm font-bold text-[#152238]">
                                                Información general
                                            </legend>
                                            <div className="grid gap-4 sm:grid-cols-2">
                                                <div className="flex items-end gap-2">
                                                    <div className="min-w-0 flex-1">
                                                        <Field label="Sector *" error={form.errors.sector_id}>
                                                            <select
                                                                className={fieldClass}
                                                                required
                                                                value={form.data.sector_id || ''}
                                                                onChange={(e) =>
                                                                    form.setData('sector_id', Number(e.target.value))
                                                                }
                                                            >
                                                                <option value="">Selecciona un sector</option>
                                                                {selectOptions(sectors, row?.sector_id ?? 0)}
                                                            </select>
                                                        </Field>
                                                    </div>
                                                    {canCreateActivityCatalogs && (
                                                        <button
                                                            type="button"
                                                            className={secondary}
                                                            onClick={() => openQuickCatalog('sector')}
                                                            aria-label="Crear sector"
                                                            title="Crear sector"
                                                        >
                                                            <Icon name="plus" />
                                                        </button>
                                                    )}
                                                </div>
                                                <div className="flex items-end gap-2">
                                                    <div className="min-w-0 flex-1">
                                                        <Field
                                                            label="Tipo de actividad *"
                                                            error={form.errors.activity_type_id}
                                                        >
                                                            <select
                                                                className={fieldClass}
                                                                required
                                                                value={form.data.activity_type_id || ''}
                                                                onChange={(e) =>
                                                                    form.setData(
                                                                        'activity_type_id',
                                                                        Number(e.target.value),
                                                                    )
                                                                }
                                                            >
                                                                <option value="">Selecciona un tipo</option>
                                                                {selectOptions(types, row?.activity_type_id ?? 0)}
                                                            </select>
                                                        </Field>
                                                    </div>
                                                    {canCreateActivityCatalogs && (
                                                        <button
                                                            type="button"
                                                            className={secondary}
                                                            onClick={() => openQuickCatalog('type')}
                                                            aria-label="Crear tipo de actividad"
                                                            title="Crear tipo de actividad"
                                                        >
                                                            <Icon name="plus" />
                                                        </button>
                                                    )}
                                                </div>
                                                <div className="rounded-lg bg-emerald-50 p-3 text-sm font-semibold text-emerald-800">
                                                    Registro de actividad realizada
                                                </div>
                                                <Field label="Municipio *" error={form.errors.municipality}>
                                                    <select
                                                        className={fieldClass}
                                                        required
                                                        value={form.data.municipality}
                                                        onChange={(e) => form.setData('municipality', e.target.value)}
                                                    >
                                                        <option value="">Selecciona un municipio</option>
                                                        {[...municipalities]
                                                            .sort((a, b) => a.localeCompare(b, 'es'))
                                                            .map((m) => (
                                                                <option key={m} value={m}>
                                                                    {m}
                                                                </option>
                                                            ))}
                                                    </select>
                                                </Field>
                                            </div>
                                            {editing && row && !row.street && (
                                                <p className="rounded-lg bg-amber-50 p-3 text-xs text-amber-900">
                                                    Domicilio anterior: {row.place}. Separa los datos antes de guardar.
                                                </p>
                                            )}
                                            <div className="grid gap-4 sm:grid-cols-3">
                                                <div className="sm:col-span-2">
                                                    {textField('street', 'Calle *', 180, true)}
                                                </div>
                                                {textField('street_number', 'Número exterior *', 40, true)}
                                            </div>
                                            {textField('neighborhood', 'Colonia o localidad *', 180, true)}
                                            <p className="text-xs text-slate-500">
                                                Si no existe número exterior, escribe S/N.
                                            </p>
                                            {textField('liaison', 'Enlace de vinculación', 255)}
                                            <div className="grid gap-4 sm:grid-cols-2">
                                                {textField('operational_cell', 'Célula / adscripción', 180)}
                                                {textField('official_unit', 'Unidad oficial y placas', 180)}
                                            </div>
                                            {area('description', 'Descripción de la actividad *', 10000, true)}
                                        </fieldset>
                                        <fieldset disabled={busy} className="space-y-4 border-t border-slate-200 pt-4">
                                            <legend className="text-sm font-bold text-[#152238]">Fecha y hora</legend>
                                            <p className="text-xs leading-5 text-slate-500">
                                                {editing && row
                                                    ? `Fecha ${completing ? 'programada' : 'actual'}: ${fmt(row.activity_at)}. `
                                                    : ''}
                                                {canManualDate
                                                    ? 'Deja el campo vacío para usar la hora del servidor al registrar una realización o conservar la fecha al editar un registro realizado. Horario del centro de México.'
                                                    : capturing
                                                      ? 'Se asignará automáticamente la fecha y hora del servidor.'
                                                      : 'La fecha original se conservará.'}
                                            </p>
                                            {canManualDate && (
                                                <>
                                                    <Field
                                                        label="Fecha y hora manual (opcional)"
                                                        error={form.errors.activity_at}
                                                    >
                                                        <input
                                                            type="datetime-local"
                                                            className={fieldClass}
                                                            value={form.data.activity_at}
                                                            onChange={(e) =>
                                                                form.setData((d) => ({
                                                                    ...d,
                                                                    activity_at: e.target.value,
                                                                    date_override_reason: e.target.value
                                                                        ? d.date_override_reason
                                                                        : '',
                                                                }))
                                                            }
                                                        />
                                                    </Field>
                                                    {form.data.activity_at &&
                                                        area(
                                                            'date_override_reason',
                                                            'Motivo de captura manual *',
                                                            500,
                                                            true,
                                                        )}
                                                </>
                                            )}
                                        </fieldset>
                                        <fieldset disabled={busy} className="space-y-4 border-t border-slate-200 pt-4">
                                            <legend className="text-sm font-bold text-[#152238]">
                                                Asistencia y acuerdos
                                            </legend>
                                            <div className="grid gap-3 sm:grid-cols-3">
                                                {(['attendees', 'children', 'students'] as const).map((key, i) => (
                                                    <Field
                                                        key={key}
                                                        label={['Asistentes *', 'Niños', 'Alumnos'][i]}
                                                        error={form.errors[key]}
                                                    >
                                                        <input
                                                            className={fieldClass}
                                                            type="number"
                                                            required={key === 'attendees'}
                                                            min={key === 'attendees' ? 1 : 0}
                                                            max={4294967295}
                                                            step={1}
                                                            value={form.data[key] ?? ''}
                                                            onChange={(e) =>
                                                                form.setData(
                                                                    key,
                                                                    e.target.value === ''
                                                                        ? null
                                                                        : Number(e.target.value),
                                                                )
                                                            }
                                                        />
                                                    </Field>
                                                ))}
                                            </div>
                                            <p className="text-xs text-slate-500">
                                                Asistentes: mínimo 1. Niños y alumnos son opcionales; pueden quedar
                                                vacíos o tener cero.
                                            </p>
                                            {area('attendance_notes', 'Observaciones de asistencia', 10000)}
                                            {area('agreements', 'Acuerdos', 10000)}
                                            {(creating || canViewContact) &&
                                                textField('contact', 'Contacto (información restringida)', 4000)}
                                        </fieldset>
                                        {creating && canAttachOnCreate && evidencePanel(null, true)}
                                        {editing && row && evidencePanel(row.id, row.can_edit)}
                                    </>
                                )}
                                {errorMessages.length > 0 && (
                                    <div
                                        role="alert"
                                        className="rounded-lg border border-red-200 bg-red-50 p-3 text-xs text-red-800"
                                    >
                                        {errorMessages.map((message, i) => (
                                            <p key={i}>{message}</p>
                                        ))}
                                    </div>
                                )}
                                <footer className="flex flex-wrap justify-end gap-3 border-t border-slate-200 pt-4">
                                    <button type="button" className={secondary} disabled={busy} onClick={close}>
                                        Cancelar
                                    </button>
                                    <button
                                        type="submit"
                                        disabled={busy || gpsBusy}
                                        className={
                                            modal.mode === 'delete'
                                                ? 'rounded-lg bg-red-700 px-4 py-2.5 text-sm font-semibold text-white disabled:opacity-50'
                                                : primary
                                        }
                                    >
                                        {busy
                                            ? 'Guardando...'
                                            : modal.mode === 'delete'
                                              ? 'Eliminar actividad'
                                              : 'Guardar actividad'}
                                    </button>
                                </footer>
                            </form>
                        )}
                    </>
                )}
            </dialog>
            {quickCatalog && (
                <div className="fixed inset-0 z-[120] flex items-center justify-center bg-slate-950/65 p-4">
                    <form
                        onSubmit={submitQuickCatalog}
                        className="w-full max-w-md space-y-5 rounded-xl bg-white p-6 shadow-2xl"
                    >
                        <div>
                            <p className="text-xs font-semibold uppercase tracking-wider text-[#79529b]">
                                Catálogo de actividades
                            </p>
                            <h2 className="mt-2 text-xl font-bold text-[#152238]">
                                {quickCatalog === 'sector' ? 'Crear sector' : 'Crear tipo de actividad'}
                            </h2>
                        </div>
                        <Field label="Nombre *" error={catalogForm.errors.name}>
                            <input
                                autoFocus
                                required
                                maxLength={quickCatalog === 'sector' ? 150 : 180}
                                className={fieldClass}
                                value={catalogForm.data.name}
                                onChange={(e) => catalogForm.setData('name', e.target.value)}
                            />
                        </Field>
                        <div className="flex justify-end gap-3">
                            <button
                                type="button"
                                className={secondary}
                                disabled={catalogForm.processing}
                                onClick={() => {
                                    setQuickCatalog(null);
                                    catalogForm.clearErrors();
                                }}
                            >
                                Cancelar
                            </button>
                            <button type="submit" className={primary} disabled={catalogForm.processing}>
                                {catalogForm.processing ? 'Guardando...' : 'Crear y regresar'}
                            </button>
                        </div>
                    </form>
                </div>
            )}
        </AppLayout>
    );
}
