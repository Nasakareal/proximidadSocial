import { Head } from '@inertiajs/react';
import { useState } from 'react';
import AppLayout, { Icon } from '../layouts/AppLayout';
import type { User } from '../layouts/AppLayout';

type Category = 'proximidad' | 'prevencion' | 'comunicado';

interface Post {
    id: number;
    author: string;
    department: string;
    municipality?: string;
    category: Category;
    published_at: string;
    content: string;
    images: string[];
}

interface Props {
    user: User;
    posts?: Post[];
    canViewSettings?: boolean;
    canManageSettings?: boolean;
}

const categories: Record<Category, string> = {
    proximidad: 'Proximidad Social',
    prevencion: 'Prevención',
    comunicado: 'Comunicado institucional',
};

const filters = [
    { value: 'all', name: 'Todas' },
    { value: 'proximidad', name: 'Proximidad Social' },
    { value: 'prevencion', name: 'Prevención' },
    { value: 'comunicado', name: 'Comunicados' },
] as const;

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
        <article className="overflow-hidden rounded-xl border border-slate-200 bg-white shadow-sm">

            <div className="p-5 sm:p-6">

                <div className="flex items-start gap-3">

                    <div className="flex h-12 w-12 shrink-0 items-center justify-center rounded-full bg-[#152238]">
                        <img
                            src="/img/proximidad_social_sin_fondo.png"
                            alt=""
                            className="h-9 w-9 object-contain"
                        />
                    </div>

                    <div className="min-w-0 flex-1">

                        <h3 className="font-bold text-[#152238]">
                            {post.author}
                        </h3>

                        <p className="mt-0.5 text-xs text-slate-500">
                            {post.department}
                        </p>

                        <div className="mt-2 flex flex-wrap items-center gap-2 text-[11px] text-slate-400">

                            <Icon name="clock" className="h-3.5 w-3.5" />

                            <span>{formatDate(post.published_at)}</span>

                            {post.municipality && (
                                <>
                                    <span>·</span>
                                    <Icon name="map" className="h-3.5 w-3.5" />
                                    <span>{post.municipality}</span>
                                </>
                            )}

                        </div>

                    </div>

                    <span className="rounded-md bg-[#79529b]/10 px-2.5 py-1.5 text-[10px] font-semibold text-[#79529b]">
                        {categories[post.category]}
                    </span>

                </div>

                <p className="mt-5 whitespace-pre-wrap text-sm leading-7 text-slate-700">
                    {post.content}
                </p>

            </div>

            {post.images.length > 0 && (
                <div className={`grid gap-1 bg-slate-100 ${post.images.length === 1
                    ? 'grid-cols-1'
                    : 'grid-cols-2'
                    }`}>

                    {post.images.map((image, index) => (
                        <img
                            key={`${image}-${index}`}
                            src={image}
                            alt={`Evidencia institucional ${index + 1}`}
                            loading="lazy"
                            className="max-h-[450px] w-full object-cover"
                        />
                    ))}

                </div>
            )}

        </article>
    );
}

export default function Dashboard({
    user,
    posts = [],
    canManageSettings = false,
    canViewSettings = false,
}: Props) {
    const [filter, setFilter] = useState<string>('all');

    const filteredPosts = posts.filter(post => (
        filter === 'all' || post.category === filter
    ));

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
                                    Publicaciones y novedades institucionales
                                </p>

                            </div>

                            <Icon name="globe" className="h-6 w-6 text-[#79529b]" />

                        </div>

                        {posts.length > 0 && (
                            <div className="flex flex-wrap gap-2">

                                {filters.map(item => (
                                    <button
                                        key={item.value}
                                        type="button"
                                        onClick={() => setFilter(item.value)}
                                        className={`rounded-full border px-4 py-2 text-xs font-semibold transition ${filter === item.value
                                            ? 'border-[#79529b] bg-[#79529b] text-white'
                                            : 'border-slate-200 bg-white text-slate-500 hover:border-[#79529b]'
                                            }`}
                                    >
                                        {item.name}
                                    </button>
                                ))}

                            </div>
                        )}

                        {filteredPosts.length === 0 ? (
                            <div className="rounded-xl border border-slate-200 bg-white px-8 py-16 text-center shadow-sm">

                                <div className="mx-auto flex h-20 w-20 items-center justify-center rounded-full bg-[#79529b]/10">

                                    <Icon
                                        name="clipboard"
                                        className="h-9 w-9 text-[#79529b]"
                                    />

                                </div>

                                <h3 className="mt-6 text-lg font-bold">
                                    {posts.length === 0 ? 'Aún no hay publicaciones' : 'No hay publicaciones en esta categoría'}
                                </h3>

                                <p className="mx-auto mt-3 max-w-sm text-sm leading-7 text-slate-500">
                                    {posts.length === 0
                                        ? 'No hay publicaciones disponibles para mostrar.'
                                        : 'Selecciona otra categoría para consultar las publicaciones.'}
                                </p>

                            </div>
                        ) : (
                            filteredPosts.map(post => (
                                <PostCard key={post.id} post={post} />
                            ))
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