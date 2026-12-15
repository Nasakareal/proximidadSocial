import { Head, Link } from '@inertiajs/react';
import { useState } from 'react';
import AppLayout, { Icon } from '../../layouts/AppLayout';
import type { User, IconName } from '../../layouts/AppLayout';

interface Props {
    user: User;
    canManageSettings?: boolean;
    canViewSettings?: boolean;
    canViewUsers?: boolean;
    canViewRoles?: boolean;
    canViewActivityCatalogs?: boolean;
    canViewPersonal?: boolean;
    canViewPatrullas?: boolean;
    canViewArmamentos?: boolean;
    canManageBetaTesters?: boolean;
}

interface SettingItem {
    title: string;
    description: string;
    icon: IconName;
    href: string;
    permission: 'users' | 'roles' | 'activityCatalogs' | 'betaTesters' | 'personal' | 'patrullas' | 'armamentos';
}

interface SettingGroup {
    title: string;
    description: string;
    items: SettingItem[];
}

const groups: SettingGroup[] = [
    {
        title: 'Control de acceso',
        description: 'Administración de cuentas, roles y facultades dentro de la plataforma.',
        items: [
            {
                title: 'Usuarios',
                description: 'Consulta y administración de cuentas institucionales.',
                icon: 'users',
                href: '/settings/users',
                permission: 'users',
            },
            {
                title: 'Roles',
                description: 'Administración de roles y asignación de permisos y facultades.',
                icon: 'shield',
                href: '/settings/roles',
                permission: 'roles',
            },
            {
                title: 'Evaluadores de aplicación',
                description: 'Cuentas aisladas para revisores de Google Play y Apple.',
                icon: 'shield',
                href: '/settings/beta-testers',
                permission: 'betaTesters',
            },
        ],
    },
    {
        title: 'Recursos institucionales',
        description: 'Administración y control de los recursos de la subdirección.',
        items: [
            {
                title: 'Personal',
                description: 'Directorio, expedientes, asignaciones, documentos e incidencias del personal.',
                icon: 'users',
                href: '/settings/personal',
                permission: 'personal',
            },
            {
                title: 'Patrullas',
                description: 'Inventario vehicular, fotografías y resguardos de la subdirección.',
                icon: 'catalog',
                href: '/settings/patrullas',
                permission: 'patrullas',
            },
            { title: 'Armamento', description: 'Registro administrativo y control de inventario institucional.', icon: 'shield', href: '/settings/armamentos', permission: 'armamentos' },
        ],
    },
    {
        title: 'Catálogos de actividades',
        description: 'Administración de las opciones de clasificación de actividades.',
        items: [
            {
                title: 'Sectores y tipos de actividad',
                description: 'Consulta y administración de los sectores y tipos de actividad disponibles para el personal.',
                icon: 'catalog',
                href: '/settings/activity-catalogs',
                permission: 'activityCatalogs',
            },
        ],
    },
];

function normalize(value: string) {
    return value
        .normalize('NFD')
        .replace(/[\u0300-\u036f]/g, '')
        .toLowerCase();
}

function SettingCard({ item }: { item: SettingItem }) {
    return (
        <Link
            href={item.href}
            className="flex min-h-[220px] flex-col rounded-xl border border-slate-200 bg-white p-6 text-left shadow-sm transition hover:-translate-y-1 hover:border-[#79529b]/40 hover:shadow-lg"
        >
            <div className="flex h-12 w-12 items-center justify-center rounded-xl border border-[#79529b]/10 bg-[#79529b]/10">
                <Icon name={item.icon} className="h-6 w-6 text-[#79529b]" />
            </div>

            <h3 className="mt-5 text-base font-bold text-[#152238]">
                {item.title}
            </h3>

            <p className="mt-2 flex-1 text-xs leading-6 text-slate-500">
                {item.description}
            </p>

            <div className="mt-6 flex items-center justify-between border-t border-slate-100 pt-4">
                <span className="text-xs font-semibold text-[#79529b]">
                    Abrir módulo
                </span>
                <Icon name="chevron" className="h-4 w-4 text-[#79529b]" />
            </div>
        </Link>
    );
}

export default function Index({
    user,
    canManageSettings = false,
    canViewSettings = false,
    canViewUsers = false,
    canViewRoles = false,
    canViewActivityCatalogs = false,
    canViewPersonal = false,
    canViewPatrullas = false,
    canViewArmamentos = false,
    canManageBetaTesters = false,
}: Props) {
    const [search, setSearch] = useState('');

    const access = {
        users: canViewSettings && canViewUsers,
        roles: canViewSettings && canViewRoles,
        activityCatalogs: canViewSettings && canViewActivityCatalogs,
        betaTesters: canManageBetaTesters,
        personal: canViewSettings && canViewPersonal,
        patrullas: canViewSettings && canViewPatrullas,
        armamentos: canViewSettings && canViewArmamentos,
    };

    const authorizedGroups = groups
        .map(group => ({
            ...group,
            items: group.items.filter(item => access[item.permission]),
        }))
        .filter(group => group.items.length > 0);

    const filteredGroups = authorizedGroups
        .map(group => ({
            ...group,
            items: group.items.filter(item =>
                normalize(`${item.title} ${item.description} ${group.title}`)
                    .includes(normalize(search.trim()))
            ),
        }))
        .filter(group => group.items.length > 0);

    const total = authorizedGroups.reduce(
        (sum, group) => sum + group.items.length,
        0
    );

    const visibleTotal = filteredGroups.reduce(
        (sum, group) => sum + group.items.length,
        0
    );

    return (
        <AppLayout
            user={user}
            title="Configuración"
            canViewSettings={canViewSettings}
            canManageSettings={canManageSettings}
        >

            <Head title="Centro de configuración" />

            <div className="mx-auto max-w-[1440px] px-4 py-8 sm:px-6 lg:px-10">

                <section className="relative overflow-hidden rounded-xl bg-[#152238] px-6 py-9 text-white sm:px-10">

                    <div className="absolute -right-24 -top-48 h-[500px] w-[500px] rounded-full border border-white/10" />

                    <div className="absolute -right-10 -top-36 h-[390px] w-[390px] rounded-full border border-white/10" />

                    <div className="relative flex items-center justify-between gap-5">

                        <div>

                            <p className="text-[10px] font-semibold uppercase tracking-[0.25em] text-[#c4a9e0]">
                                Administración institucional
                            </p>

                            <h1 className="mt-3 text-3xl font-bold tracking-tight sm:text-4xl">
                                Centro de configuración
                            </h1>

                            <p className="mt-4 max-w-2xl text-sm leading-7 text-slate-300">
                                Administración, organización y control de los
                                recursos de la plataforma institucional de
                                Proximidad Social y Atención a la Violencia de Género Contra la Mujer.
                            </p>

                            <div className="mt-6 inline-flex items-center gap-2 rounded-md border border-white/10 bg-white/5 px-3 py-2 text-xs text-[#c4a9e0]">

                                <Icon name="shield" className="h-4 w-4" />

                                Área de administración restringida

                            </div>

                        </div>

                        <div className="hidden h-28 w-28 shrink-0 items-center justify-center rounded-2xl border border-white/10 bg-white/5 sm:flex">

                            <Icon
                                name="settings"
                                className="h-14 w-14 text-[#c4a9e0]"
                            />

                        </div>

                    </div>

                </section>

                <div className="mt-7 flex flex-col items-start justify-between gap-5 rounded-xl border border-slate-200 bg-white p-5 shadow-sm sm:flex-row sm:items-center">

                    <div>

                        <h2 className="text-sm font-bold">
                            Módulos de configuración
                        </h2>

                        <p className="mt-1 text-xs text-slate-500">
                            {visibleTotal} de {total} módulos
                        </p>

                    </div>

                    {total > 0 && (
                        <div className="relative w-full sm:max-w-sm">

                            <Icon
                                name="search"
                                className="absolute left-4 top-1/2 h-5 w-5 -translate-y-1/2 text-slate-400"
                            />

                            <input
                                type="search"
                                aria-label="Buscar configuración"
                                value={search}
                                onChange={event => setSearch(event.target.value)}
                                placeholder="Buscar configuración..."
                                className="w-full rounded-lg border border-slate-200 bg-[#f7f8fa] py-3 pl-12 pr-4 text-sm outline-none transition focus:border-[#79529b] focus:ring-2 focus:ring-[#79529b]/10"
                            />

                        </div>
                    )}

                </div>

                <div className="mt-10 space-y-12">

                    {filteredGroups.map(group => (
                        <section key={group.title}>

                            <div className="mb-5 flex items-start gap-4">

                                <div className="mt-1 h-10 w-1 rounded-full bg-[#79529b]" />

                                <div>

                                    <h2 className="text-xl font-bold tracking-tight text-[#152238]">
                                        {group.title}
                                    </h2>

                                    <p className="mt-1 text-xs leading-6 text-slate-500">
                                        {group.description}
                                    </p>

                                </div>

                            </div>

                            <div className="grid gap-5 sm:grid-cols-2">

                                {group.items.map(item => (
                                    <SettingCard
                                        key={item.title}
                                        item={item}
                                    />
                                ))}

                            </div>

                        </section>
                    ))}

                    {filteredGroups.length === 0 && (
                        <div className="rounded-xl border border-slate-200 bg-white px-6 py-16 text-center">

                            <div className="mx-auto flex h-16 w-16 items-center justify-center rounded-full bg-[#79529b]/10">

                                <Icon
                                    name={total === 0 ? "lock" : "search"}
                                    className="h-8 w-8 text-[#79529b]"
                                />

                            </div>

                            <h3 className="mt-5 text-lg font-bold">
                                {total === 0 ? "Sin módulos disponibles" : "No se encontraron configuraciones"}
                            </h3>

                            <p className="mt-2 text-sm text-slate-500">
                                {total === 0
                                    ? "Tu cuenta no tiene permisos para consultar los módulos de configuración."
                                    : "Intente realizar la búsqueda con otro término."}
                            </p>

                            {total > 0 && (
                                <button
                                    type="button"
                                    onClick={() => setSearch('')}
                                    className="mt-5 rounded-lg bg-[#152238] px-5 py-3 text-xs font-semibold text-white"
                                >
                                    Limpiar búsqueda
                                </button>
                            )}

                        </div>
                    )}

                </div>

                <div className="mt-12 flex items-start gap-4 rounded-xl border border-[#79529b]/15 bg-[#79529b]/5 p-6">

                    <Icon
                        name="shield"
                        className="h-7 w-7 shrink-0 text-[#79529b]"
                    />

                    <div>

                        <h3 className="text-sm font-bold text-[#152238]">
                            Responsabilidad administrativa
                        </h3>

                        <p className="mt-2 text-xs leading-6 text-slate-600">
                            Las funciones administrativas deberán utilizarse
                            exclusivamente conforme a las atribuciones autorizadas.
                        </p>

                    </div>

                </div>

            </div>

        </AppLayout>
    );
}
