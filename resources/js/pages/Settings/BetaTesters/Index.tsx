import { Head, router, useForm } from '@inertiajs/react';
import type { FormEvent } from 'react';
import AppLayout from '../../../layouts/AppLayout';
import type { User } from '../../../layouts/AppLayout';

interface Tester {
    id: number;
    name: string;
    email: string;
    is_active: boolean;
    expires_at: string;
    activity_limit: number;
    storage_limit_bytes: number;
    activity_count: number;
    photo_bytes: number;
}

interface Props {
    user: User;
    testers: Tester[];
}

export default function Index({ user, testers }: Props) {
    const form = useForm({
        name: '',
        email: '',
        password: '',
        expires_at: '',
        activity_limit: 100,
        storage_limit_bytes: 52428800,
    });

    function submit(event: FormEvent) {
        event.preventDefault();
        form.post('/settings/beta-testers', { onSuccess: () => form.reset() });
    }

    function action(tester: Tester, name: string) {
        router.put(`/settings/beta-testers/${tester.id}`, { action: name, expires_at: tester.expires_at });
    }

    return (
        <AppLayout user={user} title="Evaluadores de aplicación" canViewSettings canManageSettings>
            <Head title="Evaluadores de aplicación" />
            <div className="mx-auto max-w-7xl space-y-6 px-4 py-8">
                <section className="rounded-xl bg-[#152238] p-7 text-white">
                    <p className="text-xs font-semibold uppercase tracking-[0.2em] text-[#c4a9e0]">
                        Administración segura
                    </p>
                    <h1 className="mt-2 text-2xl font-bold">Evaluadores de aplicación</h1>
                    <p className="mt-2 text-sm text-slate-300">
                        Cuentas aisladas, con expiración, límites y datos ficticios.
                    </p>
                </section>

                <form onSubmit={submit} className="grid gap-3 rounded-xl border bg-white p-5 md:grid-cols-3">
                    <input
                        className="rounded border p-2"
                        placeholder="Nombre"
                        value={form.data.name}
                        onChange={(e) => form.setData('name', e.target.value)}
                        required
                    />
                    <input
                        className="rounded border p-2"
                        type="email"
                        placeholder="Correo independiente"
                        value={form.data.email}
                        onChange={(e) => form.setData('email', e.target.value)}
                        required
                    />
                    <input
                        className="rounded border p-2"
                        type="password"
                        placeholder="Contraseña (12+ caracteres)"
                        value={form.data.password}
                        onChange={(e) => form.setData('password', e.target.value)}
                        required
                    />
                    <input
                        className="rounded border p-2"
                        type="datetime-local"
                        value={form.data.expires_at}
                        onChange={(e) => form.setData('expires_at', e.target.value)}
                        required
                    />
                    <input
                        className="rounded border p-2"
                        type="number"
                        min={1}
                        max={500}
                        title="Límite de actividades"
                        value={form.data.activity_limit}
                        onChange={(e) => form.setData('activity_limit', Number(e.target.value))}
                    />
                    <input
                        className="rounded border p-2"
                        type="number"
                        min={1}
                        max={500}
                        title="Almacenamiento en MB"
                        value={Math.round(form.data.storage_limit_bytes / 1048576)}
                        onChange={(e) => form.setData('storage_limit_bytes', Number(e.target.value) * 1048576)}
                    />
                    <button
                        className="rounded bg-[#79529b] px-4 py-2 font-semibold text-white"
                        disabled={form.processing}
                    >
                        Crear cuenta de prueba
                    </button>
                </form>

                <div className="overflow-x-auto rounded-xl border bg-white">
                    <table className="w-full text-left text-sm">
                        <thead className="bg-slate-50">
                            <tr>
                                <th className="p-3">Cuenta</th>
                                <th className="p-3">Expira</th>
                                <th className="p-3">Uso</th>
                                <th className="p-3">Acciones</th>
                            </tr>
                        </thead>
                        <tbody>
                            {testers.map((tester) => (
                                <tr key={tester.id} className="border-t">
                                    <td className="p-3">
                                        <strong>{tester.name}</strong>
                                        <br />
                                        <span className="text-slate-500">
                                            {tester.email} · {tester.is_active ? 'Activa' : 'Inactiva'}
                                        </span>
                                    </td>
                                    <td className="p-3">
                                        <input
                                            className="rounded border p-1"
                                            type="datetime-local"
                                            defaultValue={tester.expires_at}
                                            onBlur={(e) =>
                                                router.put(`/settings/beta-testers/${tester.id}`, {
                                                    action: 'expire',
                                                    expires_at: e.target.value,
                                                })
                                            }
                                        />
                                    </td>
                                    <td className="p-3">
                                        {tester.activity_count}/{tester.activity_limit} actividades
                                        <br />
                                        {Math.ceil(tester.photo_bytes / 1048576)} MB
                                    </td>
                                    <td className="p-3">
                                        <div className="flex flex-wrap gap-2">
                                            <button
                                                className="rounded border px-2 py-1"
                                                onClick={() =>
                                                    action(tester, tester.is_active ? 'deactivate' : 'activate')
                                                }
                                            >
                                                {tester.is_active ? 'Desactivar' : 'Activar'}
                                            </button>
                                            <button
                                                className="rounded border px-2 py-1"
                                                onClick={() => action(tester, 'revoke_sessions')}
                                            >
                                                Revocar sesiones
                                            </button>
                                            <button
                                                className="rounded border px-2 py-1"
                                                onClick={() =>
                                                    router.delete(`/settings/beta-testers/${tester.id}/records`)
                                                }
                                            >
                                                Limpiar datos
                                            </button>
                                            <button
                                                className="rounded border border-red-300 px-2 py-1 text-red-700"
                                                onClick={() => router.delete(`/settings/beta-testers/${tester.id}`)}
                                            >
                                                Eliminar cuenta
                                            </button>
                                        </div>
                                    </td>
                                </tr>
                            ))}
                        </tbody>
                    </table>
                </div>
            </div>
        </AppLayout>
    );
}
