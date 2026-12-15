import { Head } from '@inertiajs/react';
import { useCallback, useEffect, useRef, useState } from 'react';
import AppLayout, { Icon } from '../layouts/AppLayout';
import type { User } from '../layouts/AppLayout';
import EvidenceCarousel from '../components/EvidenceCarousel';

interface Post {
    photo_count?: number;
    id: number;
    sector: string;
    activity_type: string;
    municipality: string;
    status: string;
    published_at: string;
    attendees: number | null;
    legacy: boolean;
}

interface FeedPage {
    posts: Post[];
    next_cursor: string;
}

interface Props {
    user: User;
    feed?: FeedPage;
    canViewActivities?: boolean;
    canViewSettings?: boolean;
    canManageSettings?: boolean;
}

const emptyFeed: FeedPage = { posts: [], next_cursor: '' };

const statuses: Record<string, string> = {
    realizada: 'Realizada',
    programada: 'Programada',
    cancelada: 'Cancelada',
    pospuesta: 'Pospuesta',
};

function formatDate(value: string) {
    const date = new Date(value);

    if (Number.isNaN(date.getTime())) {
        return value;
    }

    return new Intl.DateTimeFormat('es-MX', {
        dateStyle: 'medium',
        timeStyle: 'short',
        timeZone: 'America/Mexico_City',
    }).format(date);
}

function PostCard({ post }: { post: Post }) {
    return (
        <article className="overflow-hidden rounded-xl border border-slate-200 bg-white shadow-sm" style={{ contentVisibility: 'auto', containIntrinsicSize: 'auto 230px' }}>
            <div className="p-5 sm:p-6">
                <div className="flex items-start gap-3">
                    <div className="flex h-12 w-12 shrink-0 items-center justify-center rounded-full bg-[#152238]">
                        <img src="/img/proximidad_social_sin_fondo.png?v=3" alt="" className="h-9 w-9 object-contain" loading="lazy" />
                    </div>
                    <div className="min-w-0 flex-1">
                        <h3 className="font-bold text-[#152238]">Proximidad Social</h3>
                        <p className="mt-0.5 text-xs text-slate-500">{post.legacy ? 'Registro histórico · POA' : 'Actividad institucional'}</p>
                        <div className="mt-2 flex flex-wrap items-center gap-2 text-[11px] text-slate-500">
                            <Icon name="clock" className="h-3.5 w-3.5" />
                            <span>{formatDate(post.published_at)}</span>
                            <span>·</span>
                            <Icon name="map" className="h-3.5 w-3.5" />
                            <span>{post.municipality}</span>
                        </div>
                    </div>
                    <span className="rounded-md bg-[#79529b]/10 px-2.5 py-1.5 text-[10px] font-semibold text-[#79529b]">{statuses[post.status] ?? post.status}</span>
                </div>
                <h4 className="mt-5 text-lg font-bold text-[#152238]">{post.activity_type}</h4>
                <p className="mt-2 text-sm leading-7 text-slate-600">Sector {post.sector.toLocaleLowerCase('es-MX')} · {post.municipality}</p>
                {(post.photo_count ?? 0) > 0 && <div className="mt-4"><EvidenceCarousel key={`${post.id}-${post.photo_count}`} activityId={post.id} count={post.photo_count ?? 0} /></div>}
                <div className="mt-4 flex flex-wrap items-center gap-2 border-t border-slate-100 pt-4 text-xs text-slate-500">
                    <Icon name="users" className="h-4 w-4 text-[#79529b]" />
                    {post.attendees === null ? 'Asistencia no registrada' : `${post.attendees.toLocaleString('es-MX')} ${post.attendees === 1 ? 'asistente registrado' : 'asistentes registrados'}`}
                </div>
            </div>
        </article>
    );
}

export default function Dashboard({
    user,
    feed = emptyFeed,
    canViewActivities = false,
    canManageSettings = false,
    canViewSettings = false,
}: Props) {
    const [posts, setPosts] = useState(feed.posts);
    const [cursor, setCursor] = useState(feed.next_cursor);
    const [loading, setLoading] = useState(false);
    const [error, setError] = useState('');
    const [denied, setDenied] = useState(false);
    const sentinel = useRef<HTMLDivElement>(null);
    const request = useRef<AbortController | null>(null);

    useEffect(() => {
        request.current?.abort();
        request.current = null;
        setPosts(feed.posts);
        setCursor(feed.next_cursor);
        setLoading(false);
        setError('');
        setDenied(false);
        return () => { request.current?.abort(); request.current = null; };
    }, [feed, user.id, canViewActivities]);

    const load = useCallback(async (refresh = false) => {
        if (!canViewActivities || denied || request.current || (!refresh && !cursor)) return;
        const controller = new AbortController();
        request.current = controller;
        setLoading(true);
        setError('');
        try {
            const cookie = document.cookie.split('; ').find(value => value.startsWith('XSRF-TOKEN='));
            const headers: Record<string, string> = { Accept: 'application/json', 'Content-Type': 'application/json' };
            if (cookie) headers['X-XSRF-TOKEN'] = decodeURIComponent(cookie.slice('XSRF-TOKEN='.length));
            const response = await fetch('/dashboard/feed', {
                method: 'POST', credentials: 'same-origin', cache: 'no-store', headers,
                body: JSON.stringify({ cursor: refresh ? '' : cursor }), signal: controller.signal,
            });
            if (request.current !== controller) return;
            if (response.status === 401 || response.status === 403 || response.redirected) {
                setPosts([]);
                setCursor('');
                setDenied(true);
                return;
            }
            if (!response.ok) throw new Error('No fue posible cargar las publicaciones.');
            const page: FeedPage = await response.json();
            if (request.current !== controller) return;
            if (!Array.isArray(page.posts) || typeof page.next_cursor !== 'string') throw new Error('Respuesta inválida.');
            if (refresh) setPosts(page.posts);
            else setPosts(previous => {
                const ids = new Set(previous.map(post => post.id));
                return [...previous, ...page.posts.filter(post => !ids.has(post.id))];
            });
            setCursor(page.next_cursor === cursor && !refresh ? '' : page.next_cursor);
        } catch {
            if (!controller.signal.aborted && request.current === controller) setError('No fue posible cargar las publicaciones. Intenta nuevamente.');
        } finally {
            if (request.current === controller) {
                request.current = null;
                setLoading(false);
            }
        }
    }, [canViewActivities, cursor, denied]);

    useEffect(() => {
        if (!canViewActivities || denied || !cursor || loading || error || !sentinel.current || typeof IntersectionObserver === 'undefined') return;
        const observer = new IntersectionObserver(entries => {
            if (entries.some(entry => entry.isIntersecting)) void load();
        }, { rootMargin: '0px 0px 240px 0px' });
        observer.observe(sentinel.current);
        return () => observer.disconnect();
    }, [canViewActivities, denied, cursor, loading, error, load]);

    return (
        <AppLayout
            user={user}
            title="Inicio"
            canManageSettings={canManageSettings}
            canViewSettings={canViewSettings}
        >

            <Head title="Inicio institucional" />

            <div className="mx-auto max-w-[1440px] px-4 py-8 sm:px-6 lg:px-10">

                <div className="mt-8 grid items-start gap-6 xl:grid-cols-[240px_minmax(0,1fr)_280px]">

                    <aside className="hidden space-y-5 xl:block">

                        <section className="rounded-xl border border-slate-200 bg-white p-5 shadow-sm">

                            <p className="text-[10px] font-bold uppercase tracking-widest text-[#79529b]">
                                Mi cuenta
                            </p>

                            <div className="mt-5 flex items-center gap-3">

                                <div className="flex h-12 w-12 shrink-0 items-center justify-center rounded-full bg-[#79529b]/10 text-[#79529b]">
                                    <Icon name="user" className="h-6 w-6" />
                                </div>

                                <div className="min-w-0">
                                    <p className="truncate text-sm font-bold">
                                        {user.name}
                                    </p>

                                    <p className="mt-1 text-[11px] text-slate-500">
                                        Personal institucional
                                    </p>
                                </div>

                            </div>

                        </section>

                        <section className="rounded-xl border border-slate-200 bg-white p-5 shadow-sm">

                            <h2 className="text-sm font-bold">
                                Principios institucionales
                            </h2>

                            <div className="mt-4 space-y-4">

                                {[
                                    'Legalidad',
                                    'Profesionalismo',
                                    'Respeto a los derechos humanos',
                                    'Servicio a la ciudadanía',
                                ].map(item => (
                                    <div
                                        key={item}
                                        className="flex items-start gap-2 text-xs leading-5 text-slate-500"
                                    >
                                        <Icon name="shield" className="mt-0.5 h-4 w-4 shrink-0 text-[#79529b]" />
                                        {item}
                                    </div>
                                ))}

                            </div>

                        </section>

                    </aside>

                    <section className="mx-auto w-full min-w-0 max-w-[760px] space-y-5">

                        <div className="flex items-center justify-between">

                            <div>

                                <h2 className="text-xl font-bold">
                                    Actividad institucional
                                </h2>

                                <p className="mt-1 text-xs text-slate-500">
                                    Actividades registradas en la plataforma
                                </p>

                            </div>

                            <Icon name="globe" className="h-6 w-6 text-[#79529b]" />

                        </div>

                        {canViewActivities && !denied && (
                            <div className="flex items-center justify-between gap-3">
                                <span className="text-xs text-slate-500">Más recientes primero</span>
                                <button type="button" disabled={loading} onClick={() => void load(true)} className="rounded-lg border border-slate-200 bg-white px-4 py-2 text-xs font-semibold text-[#79529b] hover:border-[#79529b] disabled:opacity-50">Actualizar</button>
                            </div>
                        )}
                        {!canViewActivities || denied ? (
                            <div className="rounded-xl border border-slate-200 bg-white px-8 py-16 text-center shadow-sm">
                                <Icon name="lock" className="mx-auto h-10 w-10 text-[#79529b]" />
                                <h3 className="mt-5 text-lg font-bold">Publicaciones restringidas</h3>
                                <p className="mt-3 text-sm text-slate-500">No tienes acceso al feed de actividades. Si cambió tu sesión, vuelve a cargar la página.</p>
                            </div>
                        ) : (
                            <>
                                {posts.length === 0 && !loading && !error && (
                                    <div className="rounded-xl border border-slate-200 bg-white px-8 py-16 text-center shadow-sm">
                                        <div className="mx-auto flex h-20 w-20 items-center justify-center rounded-full bg-[#79529b]/10">
                                            <Icon name="clipboard" className="h-9 w-9 text-[#79529b]" />
                                        </div>
                                        <h3 className="mt-6 text-lg font-bold">Aún no hay publicaciones</h3>
                                        <p className="mt-3 text-sm text-slate-500">No hay actividades disponibles para mostrar.</p>
                                    </div>
                                )}
                                {posts.map(post => <PostCard key={post.id} post={post} />)}
                                {error && <p role="alert" className="rounded-lg border border-red-200 bg-red-50 p-3 text-sm text-red-700">{error}</p>}
                                {cursor && (
                                    <div ref={sentinel} className="py-4 text-center">
                                        <button type="button" disabled={loading} onClick={() => void load()} className="rounded-lg border border-slate-200 bg-white px-5 py-3 text-xs font-semibold text-[#79529b] hover:border-[#79529b] disabled:opacity-50" aria-live="polite">{loading ? 'Cargando publicaciones…' : error ? 'Reintentar' : 'Cargar más publicaciones'}</button>
                                    </div>
                                )}
                                {!cursor && posts.length > 0 && !loading && <p className="py-5 text-center text-xs text-slate-500">Estás al día con las publicaciones disponibles.</p>}
                            </>
                        )}

                    </section>

                    <aside className="space-y-5">

                        <section className="rounded-xl border border-slate-200 bg-white p-5 shadow-sm">

                            <div className="flex items-start gap-3">

                                <Icon name="shield" className="h-6 w-6 shrink-0 text-[#79529b]" />

                                <div>

                                    <h2 className="text-sm font-bold">
                                        Confidencialidad
                                    </h2>

                                    <p className="mt-3 text-xs leading-6 text-slate-500">
                                        No publique datos personales de víctimas,
                                        domicilios, expedientes, imágenes sensibles
                                        ni información operativa reservada.
                                    </p>

                                </div>

                            </div>

                        </section>

                    </aside>

                </div>

            </div>

        </AppLayout>
    );
}