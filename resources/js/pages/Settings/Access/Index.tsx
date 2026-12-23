import { Head, Link, useForm } from '@inertiajs/react';
import { useState } from 'react';
import type { FormEvent } from 'react';
import AppLayout, { Icon } from '../../../layouts/AppLayout';
import type { User } from '../../../layouts/AppLayout';

interface AccessRow {
    id: number;
    name: string;
    display_name: string;
    description: string | null;
    module: string;
    is_active: boolean;
    assigned_count: number;
    can_assign: boolean;
}

interface Assignment {
    role_id: number;
    permission_id: number;
}

interface Props {
    user: User;
    kind: 'roles' | 'permissions';
    records: AccessRow[];
    permissions: AccessRow[];
    assignments: Assignment[];
    canManageSettings: boolean;
    status?: string;
}

type Mode = 'create' | 'view' | 'edit' | 'delete';

interface Modal {
    mode: Mode;
    target: AccessRow | null;
}

function normalize(value: string) {
    return value
        .normalize('NFD')
        .replace(/[\u0300-\u036f]/g, '')
        .toLowerCase();
}

function moduleLabel(value: string) {
    return value.replace(/_/g, ' ').replace(/^./, (character) => character.toUpperCase());
}

export default function Index({
    user,
    kind,
    records = [],
    permissions = [],
    assignments = [],
    canManageSettings,
    status,
}: Props) {
    const isRoles = kind === 'roles';
    const singular = isRoles ? 'rol' : 'permiso';
    const plural = isRoles ? 'roles' : 'permisos';
    const baseUrl = `/settings/${kind}`;

    const [search, setSearch] = useState('');
    const [filter, setFilter] = useState('all');
    const [page, setPage] = useState(1);
    const [modal, setModal] = useState<Modal | null>(null);
    const [permissionSearch, setPermissionSearch] = useState('');

    const pageSize = 10;

    const form = useForm({
        name: '',
        display_name: '',
        description: '',
        is_active: true,
        permission_ids: [] as number[],
    });

    const activeCount = records.filter((record) => record.is_active).length;

    const modules = Array.from(new Set(permissions.map((permission) => permission.module))).sort();

    const filtered = records.filter((record) => {
        const matchesSearch = normalize(
            `${record.name} ${record.display_name} ${record.module} ${record.description ?? ''}`,
        ).includes(normalize(search.trim()));

        const matchesStatus =
            filter === 'all' ||
            (filter === 'active' && record.is_active) ||
            (filter === 'inactive' && !record.is_active);

        return matchesSearch && matchesStatus;
    });

    const totalPages = Math.max(1, Math.ceil(filtered.length / pageSize));

    const currentPage = Math.min(page, totalPages);

    const visible = filtered.slice((currentPage - 1) * pageSize, currentPage * pageSize);

    const groupedPermissions = modules
        .map((module) => ({
            module,
            items: permissions.filter(
                (permission) =>
                    permission.module === module &&
                    normalize(`${permission.name} ${permission.display_name} ${permission.description ?? ''}`).includes(
                        normalize(permissionSearch.trim()),
                    ),
            ),
        }))
        .filter((group) => group.items.length > 0);

    function rolePermissions(roleId: number) {
        return assignments
            .filter((assignment) => assignment.role_id === roleId)
            .map((assignment) => assignment.permission_id);
    }

    function protectedRecord(record: AccessRow) {
        return isRoles && record.name === 'super_admin';
    }

    function openModal(mode: Mode, target: AccessRow | null = null) {
        form.clearErrors();

        form.setData({
            name: target?.name ?? '',
            display_name: target?.display_name ?? '',
            description: target?.description ?? '',
            is_active: target?.is_active ?? true,
            permission_ids: target && isRoles ? rolePermissions(target.id) : [],
        });

        setPermissionSearch('');
        setModal({ mode, target });
    }

    function closeModal() {
        if (form.processing) return;

        setModal(null);
        form.reset();
        form.clearErrors();
    }

    function togglePermission(id: number) {
        if (!permissions.some((permission) => permission.id === id && permission.can_assign)) return;

        const current = form.data.permission_ids;

        form.setData(
            'permission_ids',
            current.includes(id) ? current.filter((value) => value !== id) : [...current, id],
        );
    }

    function toggleGroup(ids: number[]) {
        ids = ids.filter((id) => permissions.some((permission) => permission.id === id && permission.can_assign));

        const current = form.data.permission_ids;

        const allSelected = ids.every((id) => current.includes(id));

        form.setData(
            'permission_ids',
            allSelected ? current.filter((id) => !ids.includes(id)) : Array.from(new Set([...current, ...ids])),
        );
    }

    function submit(event: FormEvent<HTMLFormElement>) {
        event.preventDefault();

        if (!modal || form.processing) return;

        const options = {
            preserveScroll: true,
            onSuccess: () => {
                setModal(null);
                form.reset();
                form.clearErrors();
            },
        };

        if (modal.mode === 'create') {
            form.post(baseUrl, options);
        }

        if (modal.mode === 'edit' && modal.target) {
            form.put(`${baseUrl}/${modal.target.id}`, options);
        }

        if (modal.mode === 'delete' && modal.target) {
            form.delete(`${baseUrl}/${modal.target.id}`, options);
        }
    }

    const inputClass =
        'mt-2 w-full rounded-lg border border-slate-200 bg-slate-50 px-4 py-3 text-sm outline-none focus:border-[#79529b] focus:ring-2 focus:ring-[#79529b]/10';

    const modalTitle = modal
        ? {
              create: `Crear ${singular}`,
              view: `Información del ${singular}`,
              edit: `Editar ${singular}`,
              delete: `Eliminar ${singular}`,
          }[modal.mode]
        : '';

    return (
        <AppLayout user={user} title={`Administración de ${plural}`} canManageSettings={canManageSettings}>
            <Head title={`Administración de ${plural}`} />

            <div className="mx-auto max-w-[1440px] px-4 py-8 sm:px-6 lg:px-10">
                <Link
                    href="/settings"
                    className="mb-6 inline-flex items-center gap-2 text-xs font-semibold text-[#79529b]"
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

                            <h1 className="mt-3 text-3xl font-bold">Administración de {plural}</h1>

                            <p className="mt-3 max-w-xl text-sm leading-7 text-slate-300">
                                {isRoles
                                    ? 'Gestione los perfiles institucionales y sus facultades dentro del sistema.'
                                    : 'Defina las acciones y facultades autorizadas dentro de cada módulo.'}
                            </p>
                        </div>

                        <div className="hidden h-24 w-24 items-center justify-center rounded-2xl border border-white/10 bg-white/5 sm:flex">
                            <Icon name={isRoles ? 'shield' : 'lock'} className="h-12 w-12 text-[#c4a9e0]" />
                        </div>
                    </div>
                </section>

                <div className="mt-6 grid gap-4 md:grid-cols-3">
                    {[
                        {
                            label: 'Registrados',
                            value: records.length,
                            icon: 'catalog' as const,
                        },
                        {
                            label: 'Activos',
                            value: activeCount,
                            icon: 'shield' as const,
                        },
                        {
                            label: 'Inactivos',
                            value: records.length - activeCount,
                            icon: 'lock' as const,
                        },
                    ].map((item) => (
                        <div
                            key={item.label}
                            className="flex items-center gap-4 rounded-xl border border-slate-200 bg-white p-6 shadow-sm"
                        >
                            <div className="flex h-14 w-14 items-center justify-center rounded-xl bg-[#79529b]/10 text-[#79529b]">
                                <Icon name={item.icon} className="h-7 w-7" />
                            </div>

                            <div>
                                <p className="text-xs text-slate-500">{item.label}</p>

                                <p className="mt-1 text-3xl font-bold">{item.value}</p>
                            </div>
                        </div>
                    ))}
                </div>

                <div className="mt-6 flex flex-wrap gap-3">
                    <Link
                        href="/settings/users"
                        className="rounded-lg border border-slate-200 bg-white px-5 py-3 text-xs font-semibold text-slate-600"
                    >
                        Usuarios
                    </Link>

                    <Link
                        href="/settings/roles"
                        className={`rounded-lg border px-5 py-3 text-xs font-semibold ${
                            isRoles
                                ? 'border-[#79529b] bg-[#79529b] text-white'
                                : 'border-slate-200 bg-white text-slate-600'
                        }`}
                    >
                        Roles
                    </Link>

                    <Link
                        href="/settings/permissions"
                        className={`rounded-lg border px-5 py-3 text-xs font-semibold ${
                            !isRoles
                                ? 'border-[#79529b] bg-[#79529b] text-white'
                                : 'border-slate-200 bg-white text-slate-600'
                        }`}
                    >
                        Permisos
                    </Link>
                </div>

                {status && (
                    <div
                        role="status"
                        className="mt-6 rounded-lg border border-emerald-200 bg-emerald-50 p-4 text-sm text-emerald-800"
                    >
                        {status}
                    </div>
                )}

                <section className="mt-6 overflow-hidden rounded-xl border border-slate-200 bg-white shadow-sm">
                    <div className="border-b border-slate-100 p-6">
                        <div className="flex flex-wrap items-center justify-between gap-4">
                            <div>
                                <h2 className="text-lg font-bold">Listado de {plural}</h2>

                                <p className="mt-1 text-xs text-slate-500">{filtered.length} registros encontrados</p>
                            </div>

                            <button
                                type="button"
                                onClick={() => openModal('create')}
                                className="flex items-center gap-2 rounded-lg bg-[#79529b] px-5 py-3 text-sm font-semibold text-white hover:bg-[#654384]"
                            >
                                <Icon name="plus" />
                                Nuevo {singular}
                            </button>
                        </div>

                        <div className="mt-6 grid gap-3 md:grid-cols-[1fr_220px]">
                            <div className="relative">
                                <Icon
                                    name="search"
                                    className="absolute left-4 top-1/2 h-5 w-5 -translate-y-1/2 text-slate-400"
                                />

                                <input
                                    type="search"
                                    aria-label={`Buscar ${plural}`}
                                    value={search}
                                    onChange={(event) => {
                                        setSearch(event.target.value);
                                        setPage(1);
                                    }}
                                    placeholder={`Buscar ${plural}...`}
                                    className="w-full rounded-lg border border-slate-200 bg-slate-50 py-3 pl-12 pr-4 text-sm outline-none focus:border-[#79529b]"
                                />
                            </div>

                            <select
                                aria-label="Filtrar por estado"
                                value={filter}
                                onChange={(event) => {
                                    setFilter(event.target.value);
                                    setPage(1);
                                }}
                                className="rounded-lg border border-slate-200 bg-slate-50 px-4 py-3 text-sm"
                            >
                                <option value="all">Todos los registros</option>
                                <option value="active">Activos</option>
                                <option value="inactive">Inactivos</option>
                            </select>
                        </div>
                    </div>

                    <div className="overflow-x-auto">
                        <table className="w-full min-w-[800px] text-left">
                            <thead className="border-b border-slate-200 bg-slate-50">
                                <tr>
                                    {[
                                        'Nombre',
                                        isRoles ? 'Permisos' : 'Módulo',
                                        isRoles ? 'Usuarios' : 'Roles',
                                        'Estado',
                                        'Acciones',
                                    ].map((column) => (
                                        <th
                                            key={column}
                                            className="px-6 py-4 text-[10px] font-bold uppercase tracking-wider text-slate-500"
                                        >
                                            {column}
                                        </th>
                                    ))}
                                </tr>
                            </thead>

                            <tbody className="divide-y divide-slate-100">
                                {visible.map((record) => (
                                    <tr key={record.id} className="hover:bg-slate-50">
                                        <td className="px-6 py-5">
                                            <div className="flex items-center gap-3">
                                                <div className="flex h-11 w-11 items-center justify-center rounded-lg bg-[#79529b]/10 text-[#79529b]">
                                                    <Icon name={isRoles ? 'shield' : 'lock'} />
                                                </div>

                                                <div>
                                                    <p className="text-sm font-bold">{record.display_name}</p>

                                                    <p className="mt-1 font-mono text-xs text-slate-500">
                                                        {record.name}
                                                    </p>
                                                </div>
                                            </div>
                                        </td>

                                        <td className="px-6 py-5 text-xs font-medium text-slate-600">
                                            {isRoles
                                                ? protectedRecord(record)
                                                    ? 'Acceso total por rol'
                                                    : `${rolePermissions(record.id).length} asignados`
                                                : moduleLabel(record.module)}
                                        </td>

                                        <td className="px-6 py-5 text-sm font-semibold">{record.assigned_count}</td>

                                        <td className="px-6 py-5">
                                            <span
                                                className={`rounded-md px-3 py-1.5 text-[10px] font-semibold ${
                                                    record.is_active
                                                        ? 'bg-emerald-50 text-emerald-700'
                                                        : 'bg-slate-100 text-slate-500'
                                                }`}
                                            >
                                                {record.is_active ? 'Activo' : 'Inactivo'}
                                            </span>
                                        </td>

                                        <td className="px-6 py-5">
                                            <div className="flex items-center gap-2">
                                                <button
                                                    type="button"
                                                    onClick={() => openModal('view', record)}
                                                    className="rounded-lg border border-slate-200 px-3 py-2 text-xs font-medium hover:border-[#79529b]"
                                                >
                                                    Ver
                                                </button>

                                                <button
                                                    type="button"
                                                    disabled={protectedRecord(record)}
                                                    onClick={() => openModal('edit', record)}
                                                    className="rounded-lg border border-[#79529b]/20 bg-[#79529b]/5 px-3 py-2 text-xs font-semibold text-[#79529b] disabled:opacity-30"
                                                >
                                                    Editar
                                                </button>

                                                <button
                                                    type="button"
                                                    disabled={protectedRecord(record) || record.assigned_count > 0}
                                                    onClick={() => openModal('delete', record)}
                                                    title={
                                                        protectedRecord(record)
                                                            ? 'Registro protegido'
                                                            : record.assigned_count > 0
                                                              ? 'Tiene asignaciones'
                                                              : 'Eliminar'
                                                    }
                                                    className="rounded-lg border border-red-100 bg-red-50 px-3 py-2 text-xs font-semibold text-red-600 disabled:opacity-30"
                                                >
                                                    Borrar
                                                </button>
                                            </div>
                                        </td>
                                    </tr>
                                ))}

                                {visible.length === 0 && (
                                    <tr>
                                        <td colSpan={5} className="px-6 py-16 text-center">
                                            <Icon
                                                name={isRoles ? 'shield' : 'lock'}
                                                className="mx-auto h-12 w-12 text-[#79529b]"
                                            />

                                            <h3 className="mt-5 font-bold">No se encontraron {plural}</h3>

                                            <p className="mt-2 text-sm text-slate-500">
                                                Registre un nuevo {singular} o modifique la búsqueda.
                                            </p>
                                        </td>
                                    </tr>
                                )}
                            </tbody>
                        </table>
                    </div>

                    <div className="flex flex-wrap items-center justify-between gap-4 border-t border-slate-100 p-6">
                        <p className="text-xs text-slate-500">{filtered.length} registros</p>

                        <div className="flex items-center gap-2">
                            <button
                                type="button"
                                disabled={currentPage === 1}
                                onClick={() => setPage(currentPage - 1)}
                                className="rounded-lg border px-4 py-2 text-xs disabled:opacity-30"
                            >
                                Anterior
                            </button>

                            <span className="rounded-lg bg-[#79529b] px-4 py-2 text-xs font-bold text-white">
                                {currentPage} / {totalPages}
                            </span>

                            <button
                                type="button"
                                disabled={currentPage === totalPages}
                                onClick={() => setPage(currentPage + 1)}
                                className="rounded-lg border px-4 py-2 text-xs disabled:opacity-30"
                            >
                                Siguiente
                            </button>
                        </div>
                    </div>
                </section>
            </div>

            {modal && (
                <div className="fixed inset-0 z-[100] flex items-center justify-center overflow-y-auto bg-[#101c30]/60 p-4 backdrop-blur-sm">
                    <div
                        role="dialog"
                        aria-modal="true"
                        aria-labelledby="access-modal-title"
                        className={`my-auto w-full overflow-hidden rounded-2xl bg-white shadow-2xl ${
                            isRoles && modal.mode !== 'delete' ? 'max-w-4xl' : 'max-w-xl'
                        }`}
                    >
                        <div className="flex items-center justify-between bg-[#152238] px-6 py-6 text-white">
                            <div>
                                <p className="text-[10px] font-semibold uppercase tracking-widest text-[#c4a9e0]">
                                    Control de acceso
                                </p>

                                <h2 id="access-modal-title" className="mt-2 text-xl font-bold">
                                    {modalTitle}
                                </h2>
                            </div>

                            <button
                                type="button"
                                disabled={form.processing}
                                onClick={closeModal}
                                aria-label="Cerrar"
                                className="rounded-lg p-2 hover:bg-white/10"
                            >
                                <Icon name="close" />
                            </button>
                        </div>

                        <form onSubmit={submit}>
                            <div className="max-h-[68vh] overflow-y-auto p-6">
                                {modal.mode === 'view' && modal.target && (
                                    <div className="space-y-5">
                                        <div className="rounded-xl bg-slate-50 p-5">
                                            <h3 className="text-xl font-bold">{modal.target.display_name}</h3>

                                            <p className="mt-2 font-mono text-xs text-[#79529b]">{modal.target.name}</p>

                                            <p className="mt-4 text-sm leading-6 text-slate-500">
                                                {modal.target.description || 'Sin descripción'}
                                            </p>
                                        </div>

                                        <div className="grid grid-cols-2 gap-4">
                                            <div>
                                                <p className="text-xs text-slate-500">Estado</p>
                                                <p className="mt-1 font-semibold">
                                                    {modal.target.is_active ? 'Activo' : 'Inactivo'}
                                                </p>
                                            </div>

                                            <div>
                                                <p className="text-xs text-slate-500">
                                                    {isRoles ? 'Usuarios asignados' : 'Roles asignados'}
                                                </p>
                                                <p className="mt-1 font-semibold">{modal.target.assigned_count}</p>
                                            </div>
                                        </div>

                                        {isRoles && (
                                            <section>
                                                <h3 className="font-bold">Permisos asignados</h3>

                                                {protectedRecord(modal.target) ? (
                                                    <p className="mt-3 rounded-lg bg-[#79529b]/5 p-4 text-sm text-[#79529b]">
                                                        Superadministrador con acceso global.
                                                    </p>
                                                ) : (
                                                    <div className="mt-4 flex flex-wrap gap-2">
                                                        {permissions
                                                            .filter((permission) =>
                                                                form.data.permission_ids.includes(permission.id),
                                                            )
                                                            .map((permission) => (
                                                                <span
                                                                    key={permission.id}
                                                                    className="rounded-lg bg-[#79529b]/10 px-3 py-2 text-xs text-[#79529b]"
                                                                >
                                                                    {permission.name}
                                                                    {!permission.is_active && ' (inactivo)'}
                                                                </span>
                                                            ))}

                                                        {form.data.permission_ids.length === 0 && (
                                                            <p className="text-sm text-slate-500">
                                                                Sin permisos asignados.
                                                            </p>
                                                        )}
                                                    </div>
                                                )}
                                            </section>
                                        )}
                                    </div>
                                )}

                                {(modal.mode === 'create' || modal.mode === 'edit') && (
                                    <div className="space-y-5">
                                        <div className="grid gap-5 sm:grid-cols-2">
                                            <div>
                                                <label htmlFor="display-name" className="text-xs font-semibold">
                                                    Nombre visible
                                                </label>

                                                <input
                                                    id="display-name"
                                                    required
                                                    maxLength={150}
                                                    value={form.data.display_name}
                                                    onChange={(event) =>
                                                        form.setData('display_name', event.target.value)
                                                    }
                                                    placeholder={
                                                        isRoles ? 'Supervisor operativo' : 'Consultar usuarios'
                                                    }
                                                    className={inputClass}
                                                />
                                            </div>

                                            <div>
                                                <label htmlFor="technical-name" className="text-xs font-semibold">
                                                    Identificador técnico
                                                </label>

                                                <input
                                                    id="technical-name"
                                                    required
                                                    readOnly={modal.mode === 'edit'}
                                                    maxLength={isRoles ? 100 : 150}
                                                    value={form.data.name}
                                                    onChange={(event) =>
                                                        form.setData(
                                                            'name',
                                                            event.target.value.toLowerCase().replace(/\s+/g, '_'),
                                                        )
                                                    }
                                                    placeholder={isRoles ? 'supervisor_operativo' : 'usuarios.ver'}
                                                    className={`${inputClass} font-mono`}
                                                />

                                                <p className="mt-2 text-[10px] text-slate-400">
                                                    No podrá modificarse después del registro.
                                                </p>
                                            </div>
                                        </div>

                                        <div>
                                            <label htmlFor="description" className="text-xs font-semibold">
                                                Descripción
                                            </label>

                                            <textarea
                                                id="description"
                                                rows={3}
                                                maxLength={2000}
                                                value={form.data.description}
                                                onChange={(event) => form.setData('description', event.target.value)}
                                                placeholder="Descripción de las facultades institucionales..."
                                                className={inputClass}
                                            />
                                        </div>

                                        <label className="flex cursor-pointer items-center justify-between rounded-lg border border-slate-200 p-4">
                                            <div>
                                                <p className="text-sm font-semibold">Registro activo</p>

                                                <p className="mt-1 text-xs text-slate-500">
                                                    Habilitar para el sistema de autorización.
                                                </p>
                                            </div>

                                            <input
                                                type="checkbox"
                                                checked={form.data.is_active}
                                                onChange={(event) => form.setData('is_active', event.target.checked)}
                                                className="h-5 w-5 accent-[#79529b]"
                                            />
                                        </label>

                                        {isRoles && (
                                            <section className="border-t border-slate-200 pt-6">
                                                <div className="flex flex-wrap items-center justify-between gap-3">
                                                    <div>
                                                        <h3 className="text-lg font-bold">Asignación de permisos</h3>

                                                        <p className="mt-1 text-xs text-slate-500">
                                                            {form.data.permission_ids.length} de {permissions.length}{' '}
                                                            seleccionados
                                                        </p>
                                                    </div>

                                                    <div className="flex gap-2">
                                                        <button
                                                            type="button"
                                                            onClick={() =>
                                                                form.setData(
                                                                    'permission_ids',
                                                                    permissions
                                                                        .filter((permission) => permission.can_assign)
                                                                        .map((permission) => permission.id),
                                                                )
                                                            }
                                                            className="rounded-lg border border-[#79529b]/20 px-3 py-2 text-xs font-semibold text-[#79529b]"
                                                        >
                                                            Todos los activos
                                                        </button>

                                                        <button
                                                            type="button"
                                                            onClick={() => form.setData('permission_ids', [])}
                                                            className="rounded-lg border border-slate-200 px-3 py-2 text-xs font-semibold text-slate-500"
                                                        >
                                                            Limpiar
                                                        </button>
                                                    </div>
                                                </div>

                                                <input
                                                    type="search"
                                                    aria-label="Buscar permisos"
                                                    value={permissionSearch}
                                                    onChange={(event) => setPermissionSearch(event.target.value)}
                                                    placeholder="Buscar permiso..."
                                                    className={inputClass}
                                                />

                                                <div className="mt-5 space-y-4">
                                                    {groupedPermissions.map((group) => (
                                                        <div
                                                            key={group.module}
                                                            className="overflow-hidden rounded-xl border border-slate-200"
                                                        >
                                                            <div className="flex items-center justify-between bg-[#152238] px-5 py-4 text-white">
                                                                <div className="flex items-center gap-3">
                                                                    <Icon
                                                                        name="lock"
                                                                        className="h-4 w-4 text-[#c4a9e0]"
                                                                    />
                                                                    <h4 className="text-sm font-semibold">
                                                                        {moduleLabel(group.module)}
                                                                    </h4>
                                                                </div>

                                                                <button
                                                                    type="button"
                                                                    onClick={() =>
                                                                        toggleGroup(
                                                                            group.items
                                                                                .filter((item) => item.can_assign)
                                                                                .map((item) => item.id),
                                                                        )
                                                                    }
                                                                    className="rounded-md bg-white/10 px-3 py-2 text-[10px] font-semibold hover:bg-white/20"
                                                                >
                                                                    {group.items
                                                                        .filter((item) => item.can_assign)
                                                                        .every((item) =>
                                                                            form.data.permission_ids.includes(item.id),
                                                                        )
                                                                        ? 'Deseleccionar grupo'
                                                                        : 'Seleccionar grupo'}
                                                                </button>
                                                            </div>

                                                            <div className="grid gap-3 p-4 sm:grid-cols-2">
                                                                {group.items.map((permission) => {
                                                                    const selected = form.data.permission_ids.includes(
                                                                        permission.id,
                                                                    );
                                                                    const assignable = permission.can_assign;

                                                                    return (
                                                                        <label
                                                                            key={permission.id}
                                                                            className={`flex items-start gap-3 rounded-lg border p-4 transition ${assignable ? 'cursor-pointer' : 'cursor-not-allowed opacity-60'} ${
                                                                                selected
                                                                                    ? 'border-[#79529b]/40 bg-[#79529b]/5'
                                                                                    : 'border-slate-200 hover:border-[#79529b]/30'
                                                                            }`}
                                                                        >
                                                                            <input
                                                                                type="checkbox"
                                                                                checked={selected}
                                                                                disabled={!assignable}
                                                                                onChange={() =>
                                                                                    togglePermission(permission.id)
                                                                                }
                                                                                className="mt-1 h-4 w-4 shrink-0 accent-[#79529b]"
                                                                            />

                                                                            <div className="min-w-0">
                                                                                <p className="text-xs font-semibold">
                                                                                    {permission.display_name}
                                                                                </p>

                                                                                <p className="mt-1 break-all font-mono text-[10px] text-[#79529b]">
                                                                                    {permission.name}
                                                                                </p>

                                                                                {!permission.is_active && (
                                                                                    <p className="mt-2 text-[10px] text-slate-400">
                                                                                        Permiso inactivo
                                                                                    </p>
                                                                                )}

                                                                                {!assignable &&
                                                                                    permission.is_active && (
                                                                                        <p className="mt-2 text-[10px] text-slate-400">
                                                                                            Reservado al rol
                                                                                            superadministrador
                                                                                        </p>
                                                                                    )}

                                                                                {permission.description && (
                                                                                    <p className="mt-2 text-[11px] leading-5 text-slate-500">
                                                                                        {permission.description}
                                                                                    </p>
                                                                                )}
                                                                            </div>
                                                                        </label>
                                                                    );
                                                                })}
                                                            </div>
                                                        </div>
                                                    ))}

                                                    {groupedPermissions.length === 0 && (
                                                        <div className="rounded-lg border border-dashed border-slate-200 p-8 text-center">
                                                            <p className="text-sm text-slate-500">
                                                                No hay permisos disponibles para esta búsqueda.
                                                            </p>

                                                            <Link
                                                                href="/settings/permissions"
                                                                className="mt-4 inline-block text-xs font-semibold text-[#79529b]"
                                                            >
                                                                Administrar permisos
                                                            </Link>
                                                        </div>
                                                    )}
                                                </div>
                                            </section>
                                        )}
                                    </div>
                                )}

                                {modal.mode === 'delete' && modal.target && (
                                    <div>
                                        <div className="flex h-14 w-14 items-center justify-center rounded-full bg-red-100 text-red-600">
                                            <Icon name="info" className="h-7 w-7" />
                                        </div>

                                        <h3 className="mt-5 text-lg font-bold">¿Eliminar {singular}?</h3>

                                        <p className="mt-3 text-sm leading-7 text-slate-600">
                                            Está a punto de eliminar permanentemente
                                            <strong> {modal.target.display_name}</strong>.
                                        </p>

                                        <p className="mt-4 text-xs font-semibold text-red-600">
                                            Esta acción no se puede deshacer.
                                        </p>
                                    </div>
                                )}

                                {Object.keys(form.errors).length > 0 && (
                                    <div
                                        role="alert"
                                        className="mt-5 space-y-2 rounded-lg border border-red-200 bg-red-50 p-4"
                                    >
                                        {Object.entries(form.errors).map(([key, value]) => (
                                            <p key={key} className="text-xs text-red-700">
                                                {String(value)}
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
                                        className={`rounded-lg px-6 py-3 text-xs font-semibold text-white disabled:opacity-40 ${
                                            modal.mode === 'delete' ? 'bg-red-600' : 'bg-[#79529b]'
                                        }`}
                                    >
                                        {form.processing
                                            ? 'Procesando...'
                                            : modal.mode === 'delete'
                                              ? 'Eliminar definitivamente'
                                              : `Guardar ${singular}`}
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
