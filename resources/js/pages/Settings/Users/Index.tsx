import { Head, Link, useForm } from '@inertiajs/react';
import { useState, useEffect } from 'react';
import type { FormEvent } from 'react';
import AppLayout, { Icon } from '../../../layouts/AppLayout';
import type { User, IconName } from '../../../layouts/AppLayout';

interface UserRow extends User {
    role_names: string;
    whatsapp_phone: string;
    turno: string;
    role_count: number;
    super_admin: boolean;
    can_manage: boolean;
    role_id: number;
    created_at: string | null;
    updated_at: string | null;
}

interface RoleOption {
    id: number;
    name: string;
    display_name: string;
    is_active: boolean;
}

interface Props {
    user: User;
    users: UserRow[];
    roles: RoleOption[];
    canManageSettings: boolean;
    canCreateUsers?: boolean;
    canEditUsers?: boolean;
    canDeleteUsers?: boolean;
    canAssignRoles?: boolean;
    canResetPasswords?: boolean;
    canManageWhatsapp?: boolean;
    status?: string;
}

type ModalMode = 'create' | 'view' | 'edit' | 'role' | 'password' | 'whatsapp' | 'delete';

interface ModalState {
    mode: ModalMode;
    target: UserRow | null;
}

function initials(name: string) {
    return name
        .trim()
        .split(/\s+/)
        .slice(0, 2)
        .map((word) => word.charAt(0))
        .join('')
        .toUpperCase();
}

function formatDate(value: string | null) {
    if (!value) return 'No disponible';

    const date = new Date(value);

    if (Number.isNaN(date.getTime())) {
        return 'No disponible';
    }

    return new Intl.DateTimeFormat('es-MX', {
        dateStyle: 'medium',
        timeStyle: 'short',
        timeZone: 'America/Mexico_City',
    }).format(date);
}

function normalize(value: string) {
    return value
        .normalize('NFD')
        .replace(/[\u0300-\u036f]/g, '')
        .toLowerCase();
}

function turnoLabel(turno: string) {
    if (turno === 'TURNO A') return 'Turno A';
    if (turno === 'TURNO B') return 'Turno B';
    return 'Sin turno';
}

function StatCard({ title, value, icon }: { title: string; value: number; icon: IconName }) {
    return (
        <div className="flex items-center gap-4 rounded-xl border border-slate-200 bg-white p-6 shadow-sm">
            <div className="flex h-14 w-14 shrink-0 items-center justify-center rounded-xl bg-[#79529b]/10 text-[#79529b]">
                <Icon name={icon} className="h-7 w-7" />
            </div>

            <div>
                <p className="text-xs font-medium text-slate-500">{title}</p>

                <p className="mt-1 text-3xl font-bold text-[#152238]">{value}</p>
            </div>
        </div>
    );
}

export default function Index({
    user,
    users = [],
    roles = [],
    canManageSettings,
    canCreateUsers = false,
    canEditUsers = false,
    canDeleteUsers = false,
    canAssignRoles = false,
    canResetPasswords = false,
    canManageWhatsapp = false,
    status,
}: Props) {
    const [search, setSearch] = useState('');
    const [roleFilter, setRoleFilter] = useState('all');
    const [page, setPage] = useState(1);
    const [pageSize, setPageSize] = useState(10);
    const [modal, setModal] = useState<ModalState | null>(null);
    const [showPassword, setShowPassword] = useState(false);
    const [openMenuId, setOpenMenuId] = useState<number | null>(null);

    const form = useForm({
        name: '',
        email: '',
        password: '',
        role_id: 0,
        action: '',
        whatsapp_phone: '',
        turno: '',
    });

    const withRoles = users.filter((item) => item.role_count > 0).length;

    const filteredUsers = users.filter((item) => {
        const term = normalize(search.trim());

        const matchesSearch = normalize(`${item.name} ${item.email} ${item.role_names} ${item.turno}`).includes(term);

        const matchesRole =
            roleFilter === 'all' ||
            (roleFilter === 'assigned' && item.role_count > 0) ||
            (roleFilter === 'unassigned' && item.role_count === 0);

        return matchesSearch && matchesRole;
    });

    const totalPages = Math.max(1, Math.ceil(filteredUsers.length / pageSize));

    const currentPage = Math.min(page, totalPages);

    const visibleUsers = filteredUsers.slice((currentPage - 1) * pageSize, currentPage * pageSize);

    function canEditUser(target: UserRow) {
        return canEditUsers && target.can_manage === true;
    }

    function canDeleteUser(target: UserRow) {
        return canDeleteUsers && target.can_manage === true && !target.super_admin && target.id !== user.id;
    }

    function canAssignRole(target: UserRow) {
        return (
            canAssignRoles &&
            target.can_manage === true &&
            target.id !== user.id &&
            roles.some((role) => role.is_active && role.id !== target.role_id)
        );
    }

    function canResetPassword(target: UserRow) {
        return canResetPasswords && target.can_manage === true;
    }

    function canOpenModal(mode: ModalMode, target: UserRow | null) {
        if (mode === 'create') return canCreateUsers;
        if (!target) return false;
        if (mode === 'edit') return canEditUser(target);
        if (mode === 'whatsapp') return canManageWhatsapp && canEditUser(target);
        if (mode === 'delete') return canDeleteUser(target);
        if (mode === 'role') return canAssignRole(target);
        if (mode === 'password') return canResetPassword(target);
        return mode === 'view';
    }

    useEffect(() => {
        if (openMenuId === null) return;

        function handleOutside(event: PointerEvent) {
            if (!(event.target instanceof Element) || !event.target.closest('[data-user-actions]')) {
                setOpenMenuId(null);
            }
        }

        function handleKey(event: KeyboardEvent) {
            if (event.key === 'Escape') {
                setOpenMenuId(null);
                document.getElementById(`user-actions-${openMenuId}`)?.focus();
            }
        }

        document.addEventListener('pointerdown', handleOutside);
        document.addEventListener('keydown', handleKey);

        return () => {
            document.removeEventListener('pointerdown', handleOutside);
            document.removeEventListener('keydown', handleKey);
        };
    }, [openMenuId]);

    useEffect(() => {
        setOpenMenuId(null);
    }, [search, roleFilter, currentPage, pageSize]);

    function openModal(mode: ModalMode, target: UserRow | null = null) {
        if (!canOpenModal(mode, target)) return;

        setOpenMenuId(null);
        form.clearErrors();

        form.setData({
            name: target?.name ?? '',
            email: target?.email ?? '',
            password: '',
            role_id: mode === 'role' ? 0 : (target?.role_id ?? 0),
            action: mode,
            whatsapp_phone: target?.whatsapp_phone ?? '',
            turno: target?.turno ?? '',
        });

        setShowPassword(false);
        setModal({ mode, target });
    }

    function closeModal() {
        if (form.processing) return;

        setModal(null);
        form.reset();
        form.clearErrors();
        setShowPassword(false);
    }

    useEffect(() => {
        function handleEscape(event: KeyboardEvent) {
            if (event.key === 'Escape' && !form.processing) {
                setModal(null);
                form.reset();
                form.clearErrors();
                setShowPassword(false);
            }
        }

        window.addEventListener('keydown', handleEscape);

        return () => window.removeEventListener('keydown', handleEscape);
    }, [form.processing]);

    function submit(event: FormEvent<HTMLFormElement>) {
        event.preventDefault();

        if (!modal || form.processing || modal.mode === 'view' || !canOpenModal(modal.mode, modal.target)) return;

        if ((modal.mode === 'create' || modal.mode === 'role') && form.data.role_id <= 0) {
            form.setError('role_id', 'Debes seleccionar un rol.');
            return;
        }

        const options = {
            preserveScroll: true,
            onSuccess: () => {
                setModal(null);
                form.reset();
                form.clearErrors();
            },
        };

        if (modal.mode === 'create') {
            form.post('/settings/users', options);
        }

        if (['edit', 'role', 'password', 'whatsapp'].includes(modal.mode) && modal.target) {
            form.put(`/settings/users/${modal.target.id}`, options);
        }

        if (modal.mode === 'delete' && modal.target) {
            form.delete(`/settings/users/${modal.target.id}`, options);
        }
    }

    const modalTitles: Record<ModalMode, string> = {
        create: 'Registrar usuario',
        view: 'Información del usuario',
        edit: 'Editar usuario',
        role: 'Asignar rol',
        password: 'Restablecer contraseña',
        whatsapp: 'Teléfono autorizado de WhatsApp',
        delete: 'Eliminar usuario',
    };

    const inputClass =
        'mt-2 w-full rounded-lg border border-slate-200 bg-slate-50 px-4 py-3 text-sm outline-none transition focus:border-[#79529b] focus:ring-2 focus:ring-[#79529b]/10';

    return (
        <AppLayout user={user} title="Administración de usuarios" canManageSettings={canManageSettings}>
            <Head title="Administración de usuarios" />

            <div className="mx-auto max-w-[1440px] px-4 py-8 sm:px-6 lg:px-10">
                <Link
                    href="/settings"
                    className="mb-6 inline-flex items-center gap-2 text-xs font-semibold text-[#79529b] hover:underline"
                >
                    <Icon name="chevron" className="h-4 w-4 rotate-180" />
                    Volver a configuración
                </Link>

                <section className="relative overflow-hidden rounded-xl bg-[#152238] px-6 py-9 text-white sm:px-10">
                    <div className="absolute -right-20 -top-48 h-[480px] w-[480px] rounded-full border border-white/10" />

                    <div className="absolute -right-10 -top-32 h-[360px] w-[360px] rounded-full border border-white/10" />

                    <div className="relative flex items-center justify-between gap-5">
                        <div>
                            <p className="text-[10px] font-semibold uppercase tracking-[0.22em] text-[#c4a9e0]">
                                Control de acceso
                            </p>

                            <h1 className="mt-3 text-3xl font-bold tracking-tight">Administración de usuarios</h1>

                            <p className="mt-3 max-w-xl text-sm leading-7 text-slate-300">
                                Gestione las cuentas institucionales y los accesos del personal a la plataforma.
                            </p>
                        </div>

                        <div className="hidden h-24 w-24 shrink-0 items-center justify-center rounded-2xl border border-white/10 bg-white/5 sm:flex">
                            <Icon name="users" className="h-12 w-12 text-[#c4a9e0]" />
                        </div>
                    </div>
                </section>

                <div className="mt-6 grid gap-4 md:grid-cols-3">
                    <StatCard title="Usuarios registrados" value={users.length} icon="users" />

                    <StatCard title="Con rol asignado" value={withRoles} icon="shield" />

                    <StatCard title="Sin rol asignado" value={users.length - withRoles} icon="user" />
                </div>

                {status && (
                    <div
                        role="status"
                        className="mt-6 flex items-center gap-3 rounded-lg border border-emerald-200 bg-emerald-50 p-4 text-sm font-medium text-emerald-800"
                    >
                        <Icon name="shield" />
                        {status}
                    </div>
                )}

                <section className="mt-7 rounded-xl border border-slate-200 bg-white shadow-sm">
                    <div className="border-b border-slate-100 p-5 sm:p-6">
                        <div className="flex flex-wrap items-center justify-between gap-4">
                            <div>
                                <h2 className="text-lg font-bold">Directorio de usuarios</h2>

                                <p className="mt-1 text-xs text-slate-500">
                                    {filteredUsers.length} registros encontrados
                                </p>
                            </div>

                            {canCreateUsers && (
                                <button
                                    type="button"
                                    onClick={() => openModal('create')}
                                    className="flex items-center gap-2 rounded-lg bg-[#79529b] px-5 py-3 text-sm font-semibold text-white shadow-sm transition hover:bg-[#654384]"
                                >
                                    <Icon name="plus" />
                                    Nuevo usuario
                                </button>
                            )}
                        </div>

                        <div className="mt-6 grid gap-3 md:grid-cols-[minmax(0,1fr)_220px_130px]">
                            <div className="relative">
                                <Icon
                                    name="search"
                                    className="absolute left-4 top-1/2 h-5 w-5 -translate-y-1/2 text-slate-400"
                                />

                                <input
                                    type="search"
                                    aria-label="Buscar usuarios"
                                    value={search}
                                    onChange={(event) => {
                                        setSearch(event.target.value);
                                        setPage(1);
                                    }}
                                    placeholder="Buscar por nombre, correo o rol..."
                                    className="w-full rounded-lg border border-slate-200 bg-slate-50 py-3 pl-12 pr-4 text-sm outline-none focus:border-[#79529b]"
                                />
                            </div>

                            <select
                                aria-label="Filtrar por rol"
                                value={roleFilter}
                                onChange={(event) => {
                                    setRoleFilter(event.target.value);
                                    setPage(1);
                                }}
                                className="rounded-lg border border-slate-200 bg-slate-50 px-4 py-3 text-sm outline-none focus:border-[#79529b]"
                            >
                                <option value="all">Todos los usuarios</option>
                                <option value="assigned">Con rol</option>
                                <option value="unassigned">Sin rol</option>
                            </select>

                            <select
                                aria-label="Registros por página"
                                value={pageSize}
                                onChange={(event) => {
                                    setPageSize(Number(event.target.value));
                                    setPage(1);
                                }}
                                className="rounded-lg border border-slate-200 bg-slate-50 px-4 py-3 text-sm outline-none"
                            >
                                <option value={10}>10 registros</option>
                                <option value={25}>25 registros</option>
                                <option value={50}>50 registros</option>
                            </select>
                        </div>
                    </div>

                    <div className="p-5 sm:p-6">
                        <div className="grid gap-4 sm:grid-cols-2 xl:grid-cols-3">
                            {visibleUsers.map((item) => {
                                const canEdit = canEditUser(item);
                                const canDelete = canDeleteUser(item);
                                const canRole = canAssignRole(item);
                                const canPassword = canResetPassword(item);
                                const canWhatsapp = canManageWhatsapp && canEdit && !item.super_admin;
                                const hasActions = canEdit || canDelete || canRole || canPassword || canWhatsapp;
                                const menuOpen = hasActions && openMenuId === item.id;

                                return (
                                    <article
                                        key={item.id}
                                        className={`relative rounded-xl border border-slate-200 bg-white shadow-sm transition hover:border-[#79529b]/40 hover:shadow-md ${menuOpen ? 'z-20' : ''}`}
                                    >
                                        <button
                                            type="button"
                                            aria-label={`Consultar usuario ${item.name}`}
                                            onClick={() => openModal('view', item)}
                                            className="block h-full w-full rounded-xl p-5 text-left outline-none focus-visible:ring-2 focus-visible:ring-[#79529b]"
                                        >
                                            <span className={`flex items-start gap-3 ${hasActions ? 'pr-10' : ''}`}>
                                                <span className="flex h-12 w-12 shrink-0 items-center justify-center rounded-full bg-[#79529b]/10 text-sm font-bold text-[#79529b]">
                                                    {initials(item.name)}
                                                </span>

                                                <span className="min-w-0 flex-1">
                                                    <span className="flex flex-wrap items-center gap-2">
                                                        <span className="break-words text-sm font-bold text-[#152238]">
                                                            {item.name}
                                                        </span>
                                                        {item.id === user.id && (
                                                            <span className="rounded bg-slate-100 px-2 py-1 text-[9px] text-slate-500">
                                                                Tú
                                                            </span>
                                                        )}
                                                    </span>
                                                    <span className="mt-1 block break-all text-xs text-slate-500">
                                                        {item.email}
                                                    </span>
                                                </span>
                                            </span>

                                            <span className="mt-5 flex flex-wrap items-center gap-2">
                                                <span
                                                    className={`rounded-md px-2.5 py-1.5 text-[10px] font-semibold ${item.role_names ? 'bg-[#79529b]/10 text-[#79529b]' : 'bg-slate-100 text-slate-500'}`}
                                                >
                                                    {item.role_names || 'Sin rol asignado'}
                                                </span>
                                                <span className="text-[10px] font-medium text-slate-400">
                                                    #{item.id}
                                                </span>
                                                <span className="rounded-md bg-slate-100 px-2.5 py-1.5 text-[10px] font-semibold text-slate-600">
                                                    {turnoLabel(item.turno)}
                                                </span>
                                                {canWhatsapp && (
                                                    <span className="text-[10px] font-medium text-slate-600">
                                                        {item.whatsapp_phone
                                                            ? 'WhatsApp configurado'
                                                            : 'Sin teléfono autorizado'}
                                                    </span>
                                                )}
                                            </span>

                                            <span className="block mt-5 border-t border-slate-100 pt-4">
                                                <span className="block text-[10px] font-medium uppercase tracking-wide text-slate-400">
                                                    Fecha de registro
                                                </span>
                                                <span className="mt-1 block text-xs font-semibold text-slate-600">
                                                    {formatDate(item.created_at)}
                                                </span>
                                            </span>
                                        </button>

                                        {hasActions && (
                                            <div data-user-actions className="absolute right-3 top-3">
                                                <button
                                                    id={`user-actions-${item.id}`}
                                                    type="button"
                                                    aria-label={`Opciones de ${item.name}`}
                                                    aria-expanded={menuOpen}
                                                    aria-controls={menuOpen ? `user-menu-${item.id}` : undefined}
                                                    onClick={() => setOpenMenuId(menuOpen ? null : item.id)}
                                                    className="flex h-9 w-9 items-center justify-center rounded-lg text-slate-500 transition hover:bg-[#79529b]/10 hover:text-[#79529b] focus-visible:ring-2 focus-visible:ring-[#79529b]"
                                                >
                                                    <svg
                                                        viewBox="0 0 24 24"
                                                        fill="currentColor"
                                                        className="h-5 w-5"
                                                        aria-hidden="true"
                                                    >
                                                        <circle cx="12" cy="5" r="1.7" />
                                                        <circle cx="12" cy="12" r="1.7" />
                                                        <circle cx="12" cy="19" r="1.7" />
                                                    </svg>
                                                </button>

                                                {menuOpen && (
                                                    <div
                                                        id={`user-menu-${item.id}`}
                                                        className="absolute right-0 top-full mt-1 w-56 rounded-xl border border-slate-200 bg-white p-1 shadow-lg"
                                                    >
                                                        {canEdit && (
                                                            <button
                                                                type="button"
                                                                onClick={() => openModal('edit', item)}
                                                                className="flex w-full items-center gap-3 rounded-lg px-3 py-2.5 text-left text-xs font-semibold text-slate-700 hover:bg-[#79529b]/10 hover:text-[#79529b]"
                                                            >
                                                                <svg
                                                                    viewBox="0 0 24 24"
                                                                    fill="none"
                                                                    stroke="currentColor"
                                                                    strokeWidth="1.6"
                                                                    className="h-4 w-4"
                                                                    aria-hidden="true"
                                                                >
                                                                    <path d="M4 16l-1 5 5-1L21 7l-4-4L4 16zM14 6l4 4" />
                                                                </svg>
                                                                Editar
                                                            </button>
                                                        )}
                                                        {canWhatsapp && (
                                                            <button
                                                                type="button"
                                                                onClick={() => openModal('whatsapp', item)}
                                                                className="flex w-full items-center gap-3 rounded-lg px-3 py-2.5 text-left text-xs font-semibold text-slate-700 hover:bg-[#79529b]/10 hover:text-[#79529b]"
                                                            >
                                                                WhatsApp institucional
                                                            </button>
                                                        )}
                                                        {canRole && (
                                                            <button
                                                                type="button"
                                                                onClick={() => openModal('role', item)}
                                                                className="flex w-full items-center gap-3 rounded-lg px-3 py-2.5 text-left text-xs font-semibold text-slate-700 hover:bg-[#79529b]/10 hover:text-[#79529b]"
                                                            >
                                                                <Icon name="shield" className="h-4 w-4" />
                                                                Cambiar rol
                                                            </button>
                                                        )}
                                                        {canPassword && (
                                                            <button
                                                                type="button"
                                                                onClick={() => openModal('password', item)}
                                                                className="flex w-full items-center gap-3 rounded-lg px-3 py-2.5 text-left text-xs font-semibold text-slate-700 hover:bg-[#79529b]/10 hover:text-[#79529b]"
                                                            >
                                                                <Icon name="lock" className="h-4 w-4" />
                                                                Restablecer contraseña
                                                            </button>
                                                        )}
                                                        {canDelete && (
                                                            <button
                                                                type="button"
                                                                onClick={() => openModal('delete', item)}
                                                                className="flex w-full items-center gap-3 rounded-lg px-3 py-2.5 text-left text-xs font-semibold text-red-600 hover:bg-red-50"
                                                            >
                                                                <svg
                                                                    viewBox="0 0 24 24"
                                                                    fill="none"
                                                                    stroke="currentColor"
                                                                    strokeWidth="1.6"
                                                                    className="h-4 w-4"
                                                                    aria-hidden="true"
                                                                >
                                                                    <path d="M3 6h18M9 6V3h6v3M5 6l1 15h12l1-15M10 10v7M14 10v7" />
                                                                </svg>
                                                                Eliminar
                                                            </button>
                                                        )}
                                                    </div>
                                                )}
                                            </div>
                                        )}
                                    </article>
                                );
                            })}
                        </div>

                        {visibleUsers.length === 0 && (
                            <div className="px-6 py-16 text-center">
                                <div className="mx-auto flex h-16 w-16 items-center justify-center rounded-full bg-[#79529b]/10">
                                    <Icon name="users" className="h-8 w-8 text-[#79529b]" />
                                </div>
                                <h3 className="mt-5 text-lg font-bold">No se encontraron usuarios</h3>
                                <p className="mt-2 text-sm text-slate-500">
                                    {canCreateUsers
                                        ? 'Modifique los filtros o registre un nuevo usuario.'
                                        : 'Modifique los filtros de búsqueda.'}
                                </p>
                            </div>
                        )}
                    </div>

                    <div className="flex flex-wrap items-center justify-between gap-4 border-t border-slate-200 px-6 py-5">
                        <p className="text-xs text-slate-500">
                            Mostrando {filteredUsers.length === 0 ? 0 : (currentPage - 1) * pageSize + 1} a{' '}
                            {Math.min(currentPage * pageSize, filteredUsers.length)} de {filteredUsers.length} usuarios
                        </p>

                        <div className="flex items-center gap-2">
                            <button
                                type="button"
                                disabled={currentPage === 1}
                                onClick={() => setPage(currentPage - 1)}
                                className="rounded-lg border border-slate-200 px-4 py-2 text-xs font-semibold disabled:opacity-40"
                            >
                                Anterior
                            </button>

                            <span className="rounded-lg bg-[#79529b] px-4 py-2 text-xs font-bold text-white">
                                {currentPage} / {totalPages}
                            </span>

                            <button
                                type="button"
                                disabled={currentPage >= totalPages}
                                onClick={() => setPage(currentPage + 1)}
                                className="rounded-lg border border-slate-200 px-4 py-2 text-xs font-semibold disabled:opacity-40"
                            >
                                Siguiente
                            </button>
                        </div>
                    </div>
                </section>

                <div className="mt-6 flex items-start gap-3 rounded-xl border border-[#79529b]/10 bg-[#79529b]/5 p-5">
                    <Icon name="shield" className="h-6 w-6 shrink-0 text-[#79529b]" />

                    <div>
                        <h3 className="text-sm font-bold">Protección de cuentas institucionales</h3>

                        <p className="mt-2 text-xs leading-6 text-slate-500">
                            Las operaciones de creación, modificación y eliminación se registran en la auditoría del
                            sistema y están sujetas a las facultades autorizadas de cada usuario.
                        </p>
                    </div>
                </div>
            </div>

            {modal && canOpenModal(modal.mode, modal.target) && (
                <div className="fixed inset-0 z-[100] flex items-center justify-center overflow-y-auto bg-[#101c30]/60 p-4 backdrop-blur-sm">
                    <div
                        role="dialog"
                        aria-modal="true"
                        aria-labelledby="user-modal-title"
                        className="my-auto w-full max-w-xl overflow-hidden rounded-2xl bg-white shadow-2xl"
                    >
                        <div className="flex items-center justify-between bg-[#152238] px-6 py-6 text-white">
                            <div>
                                <p className="text-[10px] font-semibold uppercase tracking-widest text-[#c4a9e0]">
                                    Administración institucional
                                </p>

                                <h2 id="user-modal-title" className="mt-2 text-xl font-bold">
                                    {modalTitles[modal.mode]}
                                </h2>
                            </div>

                            <button
                                type="button"
                                aria-label="Cerrar ventana"
                                disabled={form.processing}
                                onClick={closeModal}
                                className="rounded-lg p-2 hover:bg-white/10"
                            >
                                <Icon name="close" />
                            </button>
                        </div>

                        <form onSubmit={submit}>
                            <div className="max-h-[65vh] overflow-y-auto p-6">
                                {modal.mode === 'view' && modal.target && (
                                    <div>
                                        <div className="flex items-center gap-4 rounded-xl bg-slate-50 p-5">
                                            <div className="flex h-16 w-16 items-center justify-center rounded-full bg-[#79529b] text-xl font-bold text-white">
                                                {initials(modal.target.name)}
                                            </div>

                                            <div>
                                                <h3 className="text-lg font-bold">{modal.target.name}</h3>

                                                <p className="mt-1 break-all text-xs text-slate-500">
                                                    {modal.target.email}
                                                </p>
                                            </div>
                                        </div>

                                        <div className="mt-6 grid gap-5 sm:grid-cols-2">
                                            {[
                                                {
                                                    label: 'Identificador',
                                                    value: `#${modal.target.id}`,
                                                },
                                                {
                                                    label: 'Rol asignado',
                                                    value: modal.target.role_names || 'Sin rol',
                                                },
                                                {
                                                    label: 'Turno',
                                                    value: turnoLabel(modal.target.turno),
                                                },
                                                {
                                                    label: 'Fecha de registro',
                                                    value: formatDate(modal.target.created_at),
                                                },
                                                {
                                                    label: 'Última modificación',
                                                    value: formatDate(modal.target.updated_at),
                                                },
                                            ].map((item) => (
                                                <div key={item.label}>
                                                    <p className="text-xs text-slate-500">{item.label}</p>

                                                    <p className="mt-2 text-sm font-semibold">{item.value}</p>
                                                </div>
                                            ))}
                                        </div>
                                    </div>
                                )}

                                {['create', 'edit', 'role', 'password', 'whatsapp'].includes(modal.mode) && (
                                    <div className="space-y-5">
                                        {modal.mode === 'whatsapp' && (
                                            <div className="space-y-3">
                                                <p className="text-sm text-slate-600">
                                                    Autoriza un número para abrir el menú institucional de{' '}
                                                    {modal.target?.name}. El rol debe incluir whatsapp.consultar. Las
                                                    consultas privadas requieren iniciar sesión.
                                                </p>
                                                <label className="block text-xs font-semibold">
                                                    Número autorizado
                                                    <input
                                                        autoFocus
                                                        type="tel"
                                                        maxLength={32}
                                                        className={inputClass}
                                                        placeholder="+52 443 000 0000"
                                                        value={form.data.whatsapp_phone}
                                                        onChange={(e) => form.setData('whatsapp_phone', e.target.value)}
                                                    />
                                                </label>
                                                <p className="text-xs text-slate-500">
                                                    Deja el campo vacío y guarda para revocar el acceso.
                                                </p>
                                            </div>
                                        )}
                                        {(modal.mode === 'create' || modal.mode === 'edit') && (
                                            <>
                                                <div>
                                                    <label className="text-xs font-semibold">Nombre completo</label>

                                                    <input
                                                        autoFocus
                                                        required
                                                        maxLength={255}
                                                        value={form.data.name}
                                                        onChange={(event) => form.setData('name', event.target.value)}
                                                        placeholder="Nombre del personal"
                                                        className={inputClass}
                                                    />
                                                </div>

                                                <div>
                                                    <label className="text-xs font-semibold">Correo electrónico</label>

                                                    <input
                                                        required
                                                        type="email"
                                                        maxLength={255}
                                                        value={form.data.email}
                                                        onChange={(event) => form.setData('email', event.target.value)}
                                                        placeholder="usuario@correo.com"
                                                        className={inputClass}
                                                    />
                                                </div>

                                                <div>
                                                    <label className="text-xs font-semibold">Turno</label>

                                                    <select
                                                        value={form.data.turno}
                                                        onChange={(event) => form.setData('turno', event.target.value)}
                                                        className={inputClass}
                                                    >
                                                        <option value="">Sin turno</option>
                                                        <option value="TURNO A">Turno A</option>
                                                        <option value="TURNO B">Turno B</option>
                                                    </select>
                                                    <p className="mt-2 text-[11px] leading-5 text-slate-400">
                                                        Los comandantes solo podrán consultar y editar actividades de
                                                        usuarios con el mismo turno.
                                                    </p>
                                                </div>
                                            </>
                                        )}

                                        {(modal.mode === 'create' || modal.mode === 'role') && (
                                            <div>
                                                <label htmlFor="user-role" className="text-xs font-semibold">
                                                    Rol institucional
                                                </label>

                                                <select
                                                    id="user-role"
                                                    required
                                                    value={form.data.role_id || ''}
                                                    onChange={(event) =>
                                                        form.setData('role_id', Number(event.target.value))
                                                    }
                                                    className={`${inputClass} disabled:opacity-60`}
                                                >
                                                    <option value="" disabled>
                                                        Seleccione un rol
                                                    </option>

                                                    {roles
                                                        .filter(
                                                            (role) =>
                                                                role.is_active &&
                                                                (modal.mode !== 'role' ||
                                                                    role.id !== modal.target?.role_id),
                                                        )
                                                        .map((role) => (
                                                            <option
                                                                key={role.id}
                                                                value={role.id}
                                                                disabled={
                                                                    !role.is_active && role.id !== modal.target?.role_id
                                                                }
                                                            >
                                                                {role.display_name}
                                                                {!role.is_active && ' (Inactivo)'}
                                                            </option>
                                                        ))}
                                                </select>

                                                <p className="mt-2 text-[11px] leading-5 text-slate-400">
                                                    El usuario heredará los permisos del único rol seleccionado.
                                                </p>

                                                {!roles.some((role) => role.is_active) && (
                                                    <p className="mt-2 text-xs text-slate-500">
                                                        No hay roles activos disponibles para nuevas asignaciones.{' '}
                                                        <Link
                                                            href="/settings/roles"
                                                            className="font-semibold text-[#79529b] hover:underline"
                                                        >
                                                            Administrar roles
                                                        </Link>
                                                    </p>
                                                )}
                                            </div>
                                        )}

                                        {(modal.mode === 'create' || modal.mode === 'password') && (
                                            <div>
                                                <label className="text-xs font-semibold">
                                                    {modal.mode === 'create' ? 'Contraseña' : 'Nueva contraseña'}
                                                </label>

                                                <div className="relative">
                                                    <input
                                                        type={showPassword ? 'text' : 'password'}
                                                        required
                                                        autoComplete="new-password"
                                                        value={form.data.password}
                                                        onChange={(event) =>
                                                            form.setData('password', event.target.value)
                                                        }
                                                        placeholder="Contraseña de acceso"
                                                        className={`${inputClass} pr-24`}
                                                    />

                                                    <button
                                                        type="button"
                                                        onClick={() => setShowPassword(!showPassword)}
                                                        className="absolute right-4 top-1/2 mt-1 -translate-y-1/2 text-xs font-semibold text-[#79529b]"
                                                    >
                                                        {showPassword ? 'Ocultar' : 'Mostrar'}
                                                    </button>
                                                </div>

                                                <p className="mt-2 text-[11px] leading-5 text-slate-400">
                                                    Utilice una contraseña de al menos 12 caracteres. Si modifica una
                                                    contraseña, se revocarán las sesiones registradas de esa cuenta.
                                                </p>
                                            </div>
                                        )}
                                    </div>
                                )}

                                {modal.mode === 'delete' && modal.target && (
                                    <div>
                                        <div className="flex h-14 w-14 items-center justify-center rounded-full bg-red-100 text-red-600">
                                            <Icon name="info" className="h-7 w-7" />
                                        </div>

                                        <h3 className="mt-5 text-lg font-bold">¿Eliminar esta cuenta?</h3>

                                        <p className="mt-3 text-sm leading-7 text-slate-600">
                                            Está a punto de eliminar permanentemente al usuario{' '}
                                            <strong>{modal.target.name}</strong>, incluyendo sus sesiones y la
                                            asignación de su rol.
                                        </p>

                                        <p className="mt-3 text-xs font-semibold text-red-600">
                                            Esta acción no se puede deshacer.
                                        </p>
                                    </div>
                                )}

                                {Object.keys(form.errors).length > 0 && (
                                    <div
                                        role="alert"
                                        className="mt-5 space-y-2 rounded-lg border border-red-200 bg-red-50 p-4"
                                    >
                                        {Object.entries(form.errors).map(([key, message]) => (
                                            <p key={key} className="text-xs font-medium text-red-700">
                                                {String(message)}
                                            </p>
                                        ))}
                                    </div>
                                )}
                            </div>

                            <div className="flex justify-end gap-3 border-t border-slate-200 bg-slate-50 p-5">
                                <button
                                    type="button"
                                    disabled={form.processing}
                                    onClick={closeModal}
                                    className="rounded-lg border border-slate-200 bg-white px-5 py-3 text-xs font-semibold text-slate-600"
                                >
                                    {modal.mode === 'view' ? 'Cerrar' : 'Cancelar'}
                                </button>

                                {modal.mode !== 'view' && (
                                    <button
                                        type="submit"
                                        disabled={form.processing}
                                        className={`rounded-lg px-6 py-3 text-xs font-semibold text-white transition disabled:opacity-50 ${
                                            modal.mode === 'delete'
                                                ? 'bg-red-600 hover:bg-red-700'
                                                : 'bg-[#79529b] hover:bg-[#654384]'
                                        }`}
                                    >
                                        {form.processing
                                            ? 'Procesando...'
                                            : modal.mode === 'delete'
                                              ? 'Eliminar definitivamente'
                                              : 'Guardar usuario'}
                                    </button>
                                )}
                            </div>
                        </form>
                    </div>
                </div>
            )}
        </AppLayout>
    );
}
