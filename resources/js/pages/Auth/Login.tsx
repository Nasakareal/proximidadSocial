import { Head, Link, useForm } from '@inertiajs/react';
import { useState } from 'react';
import type { FormEvent } from 'react';

export default function Login() {
    const [showPassword, setShowPassword] = useState(false);

    const { data, setData, post, processing, errors, reset } = useForm({
        email: '',
        password: '',
    });

    function submit(e: FormEvent<HTMLFormElement>) {
        e.preventDefault();

        post('/login', {
            onFinish: () => reset('password'),
        });
    }

    return (
        <>
            <Head title="Acceso institucional" />

            <div className="min-h-screen bg-[#f7f8fa] text-[#152238]">

                <div className="grid min-h-screen lg:grid-cols-2">

                    <aside className="relative hidden flex-col justify-between overflow-hidden bg-[#101c30] p-16 text-white lg:flex">

                        <div className="pointer-events-none absolute -right-64 -top-64 h-[800px] w-[800px] rounded-full border border-white/10" />
                        <div className="pointer-events-none absolute -right-48 -top-48 h-[650px] w-[650px] rounded-full border border-white/10" />

                        <div className="relative">
                            <p className="text-xs font-semibold uppercase tracking-[0.25em] text-slate-400">
                                Gobierno del Estado de Michoacán
                            </p>

                            <p className="mt-3 text-xl font-semibold">
                                Secretaría de Seguridad Pública
                            </p>

                            <p className="mt-2 text-sm tracking-widest text-[#bca0d8]">
                                GUARDIA CIVIL
                            </p>
                        </div>

                        <div className="relative mx-auto max-w-xl">

                            <img
                                src="/img/proximidad_social_sin_fondo.png?v=3"
                                alt="Escudo institucional"
                                className="mb-10 h-44 w-44 object-contain"
                            />

                            <div className="mb-6 h-1 w-16 bg-[#a580c7]" />

                            <h1 className="text-4xl font-bold leading-tight xl:text-5xl">
                                Proximidad Social
                                <span className="mt-3 block text-[#c3a7df]">
                                    y Atención a la Violencia de Género Contra la Mujer
                                </span>
                            </h1>

                            <p className="mt-7 max-w-lg text-base leading-8 text-slate-300">
                                Sistema de gestión, coordinación y seguimiento
                                de las actividades institucionales.
                            </p>

                        </div>

                        <div className="relative border-t border-white/10 pt-6 text-xs text-slate-400">
                            © {new Date().getFullYear()} Gobierno del Estado de Michoacán.
                            <p className="mt-2">Uso exclusivamente institucional.</p>
                        </div>

                    </aside>

                    <main className="flex flex-col justify-center px-6 py-12 sm:px-16">

                        <div className="mx-auto w-full max-w-md">

                            <Link
                                href="/"
                                className="mb-10 inline-flex items-center gap-2 text-sm text-slate-500 transition hover:text-[#79529b]"
                            >
                                <span>←</span>
                                Regresar al inicio
                            </Link>

                            <img
                                src="/img/proximidad_social_sin_fondo.png?v=3"
                                alt="Proximidad Social"
                                className="mb-8 h-24 w-24 object-contain"
                            />

                            <p className="text-xs font-bold uppercase tracking-[0.2em] text-[#79529b]">
                                Plataforma institucional
                            </p>

                            <h2 className="mt-3 text-4xl font-bold tracking-tight">
                                Iniciar sesión
                            </h2>

                            <p className="mt-4 text-sm leading-7 text-slate-500">
                                Introduzca sus credenciales institucionales
                                para acceder al sistema.
                            </p>

                            <form onSubmit={submit} className="mt-10 space-y-6">

                                <div>

                                    <label
                                        htmlFor="email"
                                        className="mb-2 block text-sm font-semibold"
                                    >
                                        Correo electrónico
                                    </label>

                                    <input
                                        id="email"
                                        type="email"
                                        value={data.email}
                                        onChange={e => setData('email', e.target.value)}
                                        autoComplete="username"
                                        required
                                        autoFocus
                                        placeholder="usuario@correo.com"
                                        className="w-full rounded-lg border border-slate-300 bg-white px-4 py-3.5 text-sm outline-none transition focus:border-[#79529b] focus:ring-2 focus:ring-[#79529b]/15"
                                    />

                                    {errors.email && (
                                        <p className="mt-2 text-xs text-red-600">
                                            {errors.email}
                                        </p>
                                    )}

                                </div>

                                <div>

                                    <label
                                        htmlFor="password"
                                        className="mb-2 block text-sm font-semibold"
                                    >
                                        Contraseña
                                    </label>

                                    <div className="relative">

                                        <input
                                            id="password"
                                            type={showPassword ? 'text' : 'password'}
                                            value={data.password}
                                            onChange={e => setData('password', e.target.value)}
                                            autoComplete="current-password"
                                            required
                                            placeholder="••••••••"
                                            className="w-full rounded-lg border border-slate-300 bg-white px-4 py-3.5 pr-24 text-sm outline-none transition focus:border-[#79529b] focus:ring-2 focus:ring-[#79529b]/15"
                                        />

                                        <button
                                            type="button"
                                            onClick={() => setShowPassword(!showPassword)}
                                            className="absolute right-4 top-1/2 -translate-y-1/2 text-xs font-semibold text-[#79529b]"
                                        >
                                            {showPassword ? 'Ocultar' : 'Mostrar'}
                                        </button>

                                    </div>

                                    {errors.password && (
                                        <p className="mt-2 text-xs text-red-600">
                                            {errors.password}
                                        </p>
                                    )}

                                </div>

                                <button
                                    type="submit"
                                    disabled={processing}
                                    className="flex w-full items-center justify-center gap-3 rounded-lg bg-[#152238] px-6 py-4 text-sm font-bold text-white transition hover:bg-[#79529b] disabled:cursor-not-allowed disabled:opacity-60"
                                >
                                    {processing ? 'Verificando credenciales...' : 'Acceder al sistema'}
                                </button>

                            </form>

                            <div className="mt-10 rounded-lg border border-[#79529b]/15 bg-[#79529b]/5 p-5">

                                <div className="flex items-center gap-3">

                                    <svg
                                        viewBox="0 0 24 24"
                                        fill="none"
                                        stroke="currentColor"
                                        strokeWidth="1.5"
                                        className="h-5 w-5 text-[#79529b]"
                                    >
                                        <rect x="3" y="11" width="18" height="11" rx="2" />
                                        <path d="M7 11V7a5 5 0 0 1 10 0v4" />
                                    </svg>

                                    <span className="text-xs font-bold text-[#79529b]">
                                        Acceso restringido
                                    </span>

                                </div>

                                <p className="mt-3 text-xs leading-6 text-slate-500">
                                    El acceso está reservado al personal autorizado.
                                    La información deberá utilizarse exclusivamente
                                    para el cumplimiento de las funciones institucionales.
                                </p>

                            </div>

                            <p className="mt-8 text-center text-[11px] text-slate-400">
                                Guardia Civil · Michoacán de Ocampo
                            </p>

                            <p className="mt-3 text-center text-[11px]">
                                <Link href="/politica-de-privacidad" className="font-semibold text-[#79529b] hover:underline">
                                    Política de Privacidad
                                </Link>
                            </p>

                        </div>

                    </main>

                </div>

            </div>
        </>
    );
}
