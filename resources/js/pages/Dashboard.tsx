import { Head, Link } from '@inertiajs/react';

interface User {
    id: number;
    name: string;
    email: string;
}

interface Props {
    user: User;
}

export default function Dashboard({ user }: Props) {
    return (
        <>
            <Head title="Panel institucional" />

            <div className="min-h-screen bg-[#f4f5f8] text-[#152238]">

                <header className="border-b border-slate-200 bg-white">

                    <div className="mx-auto flex max-w-7xl flex-wrap items-center justify-between gap-4 px-6 py-5">

                        <div className="flex items-center gap-4">

                            <img
                                src="/img/proximidad_social_sin_fondo.png"
                                alt="Escudo institucional"
                                className="h-14 w-14 object-contain"
                            />

                            <div>
                                <p className="text-xs font-semibold uppercase tracking-widest text-[#79529b]">
                                    Guardia Civil
                                </p>

                                <p className="mt-1 text-sm font-bold">
                                    Proximidad Social y Violencia de Género Contra la Mujer
                                </p>
                            </div>

                        </div>

                        <Link
                            href="/logout"
                            method="post"
                            as="button"
                            className="rounded-lg border border-slate-300 px-5 py-2.5 text-sm font-semibold transition hover:bg-slate-100"
                        >
                            Cerrar sesión
                        </Link>

                    </div>

                </header>

                <main className="mx-auto max-w-7xl px-6 py-12">

                    <p className="text-xs font-bold uppercase tracking-widest text-[#79529b]">
                        Panel institucional
                    </p>

                    <h1 className="mt-3 text-3xl font-bold">
                        Bienvenido, {user.name}
                    </h1>

                    <p className="mt-3 text-sm text-slate-500">
                        Sistema de gestión institucional de Proximidad Social.
                    </p>

                    <div className="mt-10 rounded-xl border border-slate-200 bg-white p-8 shadow-sm">

                        <div className="mb-6 h-1 w-12 rounded-full bg-[#79529b]" />

                        <h2 className="text-xl font-bold">
                            Sesión iniciada correctamente
                        </h2>

                        <p className="mt-3 text-sm text-slate-500">
                            Su cuenta se encuentra autenticada en la plataforma.
                        </p>

                        <dl className="mt-8 grid gap-6 sm:grid-cols-2">

                            <div>
                                <dt className="text-xs font-semibold uppercase tracking-wider text-slate-400">
                                    Usuario
                                </dt>

                                <dd className="mt-2 font-semibold">
                                    {user.name}
                                </dd>
                            </div>

                            <div>
                                <dt className="text-xs font-semibold uppercase tracking-wider text-slate-400">
                                    Correo electrónico
                                </dt>

                                <dd className="mt-2 font-semibold">
                                    {user.email}
                                </dd>
                            </div>

                        </dl>

                    </div>

                </main>

            </div>
        </>
    );
}