import { Head, Link } from '@inertiajs/react';

export default function Welcome() {
    const year = new Date().getFullYear();

    return (
        <>
            <Head title="Proximidad Social y Atención a la Violencia de Género Contra la Mujer" />

            <div className="flex min-h-screen flex-col bg-[#f7f8fa] font-sans text-[#152238]">

                <div className="h-1.5 bg-gradient-to-r from-[#14243d] via-[#79529b] to-[#14243d]" />

                <header className="border-b border-slate-200 bg-white">
                    <div className="mx-auto flex max-w-[1440px] items-center justify-between gap-5 px-6 py-5 lg:px-16">

                        <a href="/" className="flex items-center gap-5">
                            <img
                                src="/img/proximidad_social_sin_fondo.png?v=3"
                                alt="Proximidad Social"
                                className="h-16 w-16 object-contain sm:h-20 sm:w-20"
                            />

                            <div className="hidden h-14 w-px bg-slate-200 sm:block" />

                            <div>
                                <p className="text-[10px] font-semibold uppercase tracking-[0.20em] text-slate-500 sm:text-xs">
                                    Gobierno del Estado de Michoacán
                                </p>

                                <p className="mt-1 text-sm font-bold text-[#152238] sm:text-xl">
                                    Secretaría de Seguridad Pública
                                </p>

                                <p className="mt-1 text-xs font-semibold uppercase tracking-[0.18em] text-[#79529b]">
                                    Guardia Civil
                                </p>
                            </div>
                        </a>

                        <a
                            href="/login"
                            className="shrink-0 rounded-md border border-[#152238] px-5 py-3 text-xs font-semibold transition hover:bg-[#152238] hover:text-white sm:text-sm"
                        >
                            Iniciar sesión
                        </a>

                    </div>
                </header>

                <main className="flex flex-1 flex-col">

                    <section className="relative isolate flex flex-1 items-center overflow-hidden">

                        <div className="absolute inset-0 -z-20 bg-gradient-to-br from-white via-[#f7f8fa] to-[#eae5f1]" />

                        <div className="pointer-events-none absolute -right-64 -top-64 -z-10 h-[900px] w-[900px] rounded-full border border-[#79529b]/10" />

                        <div className="pointer-events-none absolute -right-40 -top-40 -z-10 h-[700px] w-[700px] rounded-full border border-[#79529b]/10" />

                        <div className="pointer-events-none absolute -right-16 -top-16 -z-10 h-[500px] w-[500px] rounded-full border border-[#79529b]/10" />

                        <div className="mx-auto grid w-full max-w-[1440px] items-center gap-12 px-6 py-16 lg:grid-cols-[1.5fr_1fr] lg:px-16 lg:py-24">

                            <div className="order-2 lg:order-1">

                                <div className="mb-8 flex items-center gap-4">
                                    <div className="h-[2px] w-12 bg-[#79529b]" />

                                    <span className="text-[11px] font-bold uppercase tracking-[0.25em] text-[#79529b]">
                                        Plataforma institucional
                                    </span>
                                </div>

                                <p className="mb-4 text-sm font-medium uppercase tracking-[0.2em] text-slate-500">
                                    Sistema de gestión y seguimiento
                                </p>

                                <h1 className="max-w-4xl text-4xl font-bold leading-[1.12] tracking-tight text-[#152238] sm:text-5xl xl:text-[64px]">

                                    Proximidad Social

                                    <span className="mt-3 block text-[#79529b]">
                                        y Atención a la Violencia de Género Contra la Mujer
                                    </span>

                                </h1>

                                <div className="my-8 h-1 w-20 rounded-full bg-gradient-to-r from-[#152238] to-[#79529b]" />

                                <p className="max-w-2xl text-base leading-8 text-slate-600 sm:text-lg">
                                    Plataforma institucional para la gestión,
                                    coordinación y seguimiento de las acciones
                                    de proximidad social, prevención de la violencia
                                    de género y fortalecimiento de la vinculación
                                    entre la Guardia Civil y la ciudadanía.
                                </p>

                                <div className="mt-10 flex flex-wrap items-center gap-5">

                                    <a
                                        href="/login"
                                        className="group inline-flex items-center justify-center gap-8 rounded-md bg-[#152238] px-8 py-4 text-sm font-semibold text-white shadow-lg shadow-[#152238]/15 transition hover:bg-[#79529b]"
                                    >
                                        Acceder al sistema

                                        <svg
                                            xmlns="http://www.w3.org/2000/svg"
                                            viewBox="0 0 24 24"
                                            fill="none"
                                            stroke="currentColor"
                                            strokeWidth="1.8"
                                            strokeLinecap="round"
                                            strokeLinejoin="round"
                                            className="h-5 w-5 transition-transform group-hover:translate-x-1"
                                        >
                                            <path d="M5 12h14m-7-7 7 7-7 7" />
                                        </svg>
                                    </a>

                                    <span className="text-xs font-medium text-slate-500">
                                        Acceso para personal autorizado
                                    </span>

                                </div>

                            </div>

                            <div className="order-1 flex flex-col items-center justify-center lg:order-2">

                                <div className="relative flex items-center justify-center">

                                    <div className="absolute h-full w-full scale-110 rounded-full border border-[#79529b]/10" />

                                    <div className="absolute h-full w-full scale-125 rounded-full border border-[#79529b]/5" />

                                    <img
                                        src="/img/proximidad_social_sin_fondo.png?v=3"
                                        alt="Escudo de Proximidad Social y Atención a la Violencia de Género Contra la Mujer"
                                        className="relative z-10 w-[220px] object-contain drop-shadow-[0_20px_25px_rgba(21,34,56,0.15)] sm:w-[300px] xl:w-[400px]"
                                    />

                                </div>

                                <div className="mt-12 text-center">

                                    <div className="mx-auto mb-5 h-px w-20 bg-[#79529b]/40" />

                                    <p className="text-sm font-bold uppercase tracking-[0.3em] text-[#152238]">
                                        Guardia Civil
                                    </p>

                                    <p className="mt-2 text-[11px] font-medium uppercase tracking-[0.3em] text-[#79529b]">
                                        Michoacán
                                    </p>

                                </div>

                            </div>

                        </div>

                    </section>

                    <section className="border-y border-slate-200 bg-white">

                        <div className="mx-auto grid max-w-[1440px] divide-y divide-slate-200 px-6 md:grid-cols-3 md:divide-x md:divide-y-0 lg:px-16">

                            <div className="flex items-center gap-5 px-4 py-8">

                                <div className="flex h-12 w-12 shrink-0 items-center justify-center rounded-full bg-[#79529b]/10">

                                    <svg
                                        viewBox="0 0 24 24"
                                        fill="none"
                                        stroke="currentColor"
                                        strokeWidth="1.5"
                                        strokeLinecap="round"
                                        strokeLinejoin="round"
                                        className="h-6 w-6 text-[#79529b]"
                                    >
                                        <circle cx="9" cy="7" r="4" />
                                        <path d="M2 21v-2a4 4 0 0 1 4-4h6a4 4 0 0 1 4 4v2M17 3a4 4 0 0 1 0 8M22 21v-2a4 4 0 0 0-3-4" />
                                    </svg>

                                </div>

                                <div>
                                    <h2 className="text-sm font-bold">
                                        Proximidad Social
                                    </h2>

                                    <p className="mt-1 text-xs leading-6 text-slate-500">
                                        Vinculación y acercamiento ciudadano.
                                    </p>
                                </div>

                            </div>

                            <div className="flex items-center gap-5 px-4 py-8">

                                <div className="flex h-12 w-12 shrink-0 items-center justify-center rounded-full bg-[#79529b]/10">

                                    <svg
                                        viewBox="0 0 24 24"
                                        fill="none"
                                        stroke="currentColor"
                                        strokeWidth="1.5"
                                        strokeLinecap="round"
                                        strokeLinejoin="round"
                                        className="h-6 w-6 text-[#79529b]"
                                    >
                                        <path d="M12 22s8-4 8-11V5l-8-3-8 3v6c0 7 8 11 8 11Z" />
                                        <path d="m9 12 2 2 4-4" />
                                    </svg>

                                </div>

                                <div>
                                    <h2 className="text-sm font-bold">
                                        Prevención de la violencia
                                    </h2>

                                    <p className="mt-1 text-xs leading-6 text-slate-500">
                                        Acciones de prevención y atención institucional.
                                    </p>
                                </div>

                            </div>

                            <div className="flex items-center gap-5 px-4 py-8">

                                <div className="flex h-12 w-12 shrink-0 items-center justify-center rounded-full bg-[#79529b]/10">

                                    <svg
                                        viewBox="0 0 24 24"
                                        fill="none"
                                        stroke="currentColor"
                                        strokeWidth="1.5"
                                        strokeLinecap="round"
                                        strokeLinejoin="round"
                                        className="h-6 w-6 text-[#79529b]"
                                    >
                                        <path d="M3 3v18h18M8 16v-4M13 16V8M18 16V4" />
                                    </svg>

                                </div>

                                <div>
                                    <h2 className="text-sm font-bold">
                                        Gestión institucional
                                    </h2>

                                    <p className="mt-1 text-xs leading-6 text-slate-500">
                                        Información, seguimiento y evaluación.
                                    </p>
                                </div>

                            </div>

                        </div>

                    </section>

                </main>

                <footer className="bg-[#101c30] text-white">

                    <div className="mx-auto flex max-w-[1440px] flex-col justify-between gap-8 px-6 py-10 lg:flex-row lg:items-center lg:px-16">

                        <div className="flex items-center gap-5">

                            <img
                                src="/img/proximidad_social_sin_fondo.png?v=3"
                                alt="Escudo institucional"
                                className="h-16 w-16 shrink-0 object-contain"
                            />

                            <div>

                                <p className="text-sm font-semibold">
                                    Proximidad Social y Atención a la Violencia de Género Contra la Mujer
                                </p>

                                <p className="mt-2 text-xs text-slate-400">
                                    Secretaría de Seguridad Pública · Guardia Civil
                                </p>

                                <p className="mt-1 text-xs text-slate-400">
                                    Gobierno del Estado de Michoacán de Ocampo
                                </p>

                            </div>

                        </div>

                        <div className="lg:text-right">

                            <Link
                                href="/politica-de-privacidad"
                                className="mb-4 inline-block text-xs font-semibold text-[#c1a5de] underline-offset-4 transition hover:text-white hover:underline"
                            >
                                Política de Privacidad
                            </Link>

                            <div className="flex items-center gap-2 lg:justify-end">

                                <svg
                                    viewBox="0 0 24 24"
                                    fill="none"
                                    stroke="currentColor"
                                    strokeWidth="1.5"
                                    className="h-4 w-4 text-[#c1a5de]"
                                >
                                    <rect x="3" y="11" width="18" height="11" rx="2" />
                                    <path d="M7 11V7a5 5 0 0 1 10 0v4" />
                                </svg>

                                <p className="text-xs font-medium text-slate-300">
                                    Sistema de acceso restringido
                                </p>

                            </div>

                            <p className="mt-3 text-[11px] text-slate-400">
                                © {year} · Uso exclusivamente institucional
                            </p>

                        </div>

                    </div>

                    <div className="h-1 bg-gradient-to-r from-[#14243d] via-[#79529b] to-[#14243d]" />

                </footer>

            </div>
        </>
    );
}
