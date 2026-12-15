import { Link, usePage } from '@inertiajs/react';
import { useEffect, useState } from 'react';
import type { ReactNode } from 'react';

export interface User {
    id: number;
    name: string;
    email: string;
}

const icons = {
    home: 'M3 10l9-8 9 8v11h-6v-7H9v7H3z',
    menu: 'M4 6h16 M4 12h16 M4 18h16',
    close: 'M6 6l12 12 M18 6L6 18',
    users: 'M16 21v-2a4 4 0 0 0-4-4H6a4 4 0 0 0-4 4v2 M13 7a4 4 0 1 1-8 0 4 4 0 0 1 8 0 M22 21v-2a4 4 0 0 0-3-3.87 M16 3a4 4 0 0 1 0 8',
    shield: 'M12 22s8-4 8-11V5l-8-3-8 3v6c0 7 8 11 8 11z M9 12l2 2 4-4',
    presentation: 'M3 4h18v12H3z M12 16v5 M8 21h8',
    clipboard: 'M8 4H5v17h14V4h-3 M8 2h8v5H8z M8 12h8 M8 16h8',
    map: 'M20 10c0 5-8 11-8 11S4 15 4 10a8 8 0 1 1 16 0z M15 10a3 3 0 1 1-6 0 3 3 0 0 1 6 0',
    chart: 'M3 3v18h18 M8 16v-5 M13 16V7 M18 16V4',
    files: 'M14 2H6v20h12V8z M14 2v6h6 M8 13h8 M8 17h8',
    catalog: 'M4 4h16v16H4z M4 9h16 M10 9v11',
    lock: 'M3 11h18v11H3z M7 11V7a5 5 0 0 1 10 0v4 M12 15v3',
    settings: 'M12 2v4 M12 18v4 M2 12h4 M18 12h4 M5 5l3 3 M16 16l3 3 M5 19l3-3 M16 8l3-3 M17 12a5 5 0 1 1-10 0 5 5 0 0 1 10 0',
    logout: 'M10 17l5-5-5-5 M15 12H3 M15 3h6v18h-6',
    chevron: 'M9 18l6-6-6-6',
    down: 'M6 9l6 6 6-6',
    user: 'M20 21v-2a7 7 0 0 0-7-7h-2a7 7 0 0 0-7 7v2 M16 6a4 4 0 1 1-8 0 4 4 0 0 1 8 0',
    bell: 'M18 8a6 6 0 0 0-12 0c0 7-3 7-3 9h18c0-2-3-2-3-9 M10 21h4',
    image: 'M3 3h18v18H3z M3 17l6-6 5 5 3-3 4 4 M16 7h.01',
    message: 'M21 11a9 9 0 0 1-9 9 10 10 0 0 1-4-.8L3 21l1.8-5A9 9 0 1 1 21 11z',
    like: 'M7 10v11H3V10z M7 10l5-8 2 2v6h6l1 3-3 8H7',
    bookmark: 'M6 3h12v19l-6-4-6 4z',
    calendar: 'M3 5h18v16H3z M7 2v6 M17 2v6 M3 10h18 M7 14h2 M12 14h2 M17 14h1',
    clock: 'M22 12a10 10 0 1 1-20 0 10 10 0 0 1 20 0 M12 6v6l4 2',
    search: 'M21 21l-6-6 M17 10a7 7 0 1 1-14 0 7 7 0 0 1 14 0',
    plus: 'M12 5v14 M5 12h14',
    globe: 'M22 12a10 10 0 1 1-20 0 10 10 0 0 1 20 0 M2 12h20 M12 2a15 15 0 0 1 0 20 M12 2a15 15 0 0 0 0 20',
    info: 'M22 12a10 10 0 1 1-20 0 10 10 0 0 1 20 0 M12 11v5 M12 7h.01',
} as const;

export type IconName = keyof typeof icons;

export function Icon({
    name,
    className = 'h-5 w-5',
}: {
    name: IconName;
    className?: string;
}) {
    return (
        <svg
            viewBox="0 0 24 24"
            fill="none"
            stroke="currentColor"
            strokeWidth="1.6"
            strokeLinecap="round"
            strokeLinejoin="round"
            className={className}
            aria-hidden="true"
        >
            <path d={icons[name]} />
        </svg>
    );
}

interface NavigationItem {
    name: string;
    icon: IconName;
    href: string;
    children?: NavigationItem[];
    permission?: string;
}

const navigation: {
    title: string;
    items: NavigationItem[];
}[] = [
        {
            title: 'General',
            items: [
                { name: 'Inicio', icon: 'home', href: '/dashboard' },
            ],
        },
        {
            title: 'Operación',
            items: [
                {
                    name: 'Actividades',
                    icon: 'clipboard',
                    href: '/activities',
                    children: [
                        { name: 'Agenda de actividades', icon: 'calendar', href: '/activities/agenda', permission: 'agenda.ver' },
                        { name: 'Listado de actividades', icon: 'clipboard', href: '/activities' },
                        { name: 'Mapa de actividades', icon: 'map', href: '/activities/map', permission: 'actividades.mapa_ver' },
                        { name: 'Estadísticas de actividades', icon: 'chart', href: '/activities/statistics', permission: 'actividades.estadisticas_ver' },
                        { name: 'Metas y cumplimiento del POA', icon: 'chart', href: '/activities/goals', permission: 'metas_poa.ver' },
                    ],
                },
                { name: 'Atención ciudadana', icon: 'message', href: '/citizen-attention', permission: 'atencion_ciudadana.ver' },
                { name: 'Atención a la violencia de género', icon: 'shield', href: '/gender-cases', permission: 'violencia_genero.ver' },
            ],
        },
        {
            title: 'Administración',
            items: [
                {
                    name: 'Configuración',
                    icon: 'settings',
                    href: '/settings',
                },
            ],
        },
    ];

interface Props {
    user: User;
    title: string;
    children: ReactNode;
    canManageSettings?: boolean;
    canViewSettings?: boolean;
}

export default function AppLayout({
    user,
    title,
    children,
    canManageSettings = false,
    canViewSettings = canManageSettings,
}: Props) {
    const { url, props } = usePage();
    const grants = (props.operationPermissions ?? {}) as Record<string, boolean>;
    const canViewActivities = grants['actividades.ver'] === true || grants['actividades.ver_todas'] === true;
    const canViewCitizenAttention = grants['atencion_ciudadana.ver'] === true && grants['atencion_ciudadana.datos_sensibles'] === true;
    const canViewOperation = canViewCitizenAttention || canViewActivities || grants['metas_poa.ver'] === true || grants['violencia_genero.ver'] === true;
    const showChild = (child: NavigationItem) => child.permission === 'metas_poa.ver' ? grants[child.permission] === true : canViewActivities && (!child.permission || grants[child.permission] === true);
    const currentPath = url.split(/[?#]/)[0].replace(/\/+$/, '') || '/';
    const activitiesActive = currentPath === '/activities' || currentPath.startsWith('/activities/');

    const [hoverOpen, setHoverOpen] = useState(false);
    const [manualOpen, setManualOpen] = useState(false);
    const [accountOpen, setAccountOpen] = useState(false);
    const [activitiesOpen, setActivitiesOpen] = useState(activitiesActive);

    useEffect(() => {
        setActivitiesOpen(activitiesActive);
    }, [currentPath, activitiesActive]);

    const sidebarOpen = hoverOpen || manualOpen;

    const initials = user.name
        .trim()
        .split(/\s+/)
        .slice(0, 2)
        .map(word => word.charAt(0))
        .join('')
        .toUpperCase();

    useEffect(() => {
        function handleEscape(event: KeyboardEvent) {
            if (event.key === 'Escape') {
                setHoverOpen(false);
                setManualOpen(false);
                setAccountOpen(false);
            }
        }

        window.addEventListener('keydown', handleEscape);

        return () => window.removeEventListener('keydown', handleEscape);
    }, []);

    function isActive(href: string) {

        if (href === '/activities') {
            return activitiesActive && !['/activities/map', '/activities/statistics', '/activities/agenda', '/activities/goals'].some(path =>
                currentPath === path || currentPath.startsWith(`${path}/`)
            );
        }
        return currentPath === href || currentPath.startsWith(`${href}/`);
    }

    function closeMenus() {
        setHoverOpen(false);
        setManualOpen(false);
        setAccountOpen(false);
    }

    return (
        <div className="min-h-screen bg-[#f0f2f5] text-[#152238]">

            <header className="fixed inset-x-0 top-0 z-40 border-b border-white/10 bg-[#101c30] text-white shadow-sm">

                <div className="flex h-[76px] items-center justify-between gap-4 px-4 sm:px-8">

                    <div className="flex min-w-0 items-center gap-4">

                        <button
                            type="button"
                            aria-label="Abrir menú principal"
                            aria-expanded={sidebarOpen}
                            onClick={() => {
                                setAccountOpen(false);
                                setManualOpen(!sidebarOpen);
                                setHoverOpen(false);
                            }}
                            className="rounded-lg p-2.5 text-slate-300 transition hover:bg-white/10 hover:text-white"
                        >
                            <Icon name="menu" className="h-6 w-6" />
                        </button>

                        <div className="hidden h-9 w-px bg-white/15 sm:block" />

                        <Link
                            href="/dashboard"
                            className="flex min-w-0 items-center gap-3"
                        >
                            <img
                                src="/img/proximidad_social_sin_fondo.png?v=3"
                                alt="Escudo institucional"
                                className="h-12 w-12 shrink-0 object-contain"
                            />

                            <div className="hidden min-w-0 md:block">
                                <p className="text-xs font-bold uppercase tracking-[0.15em]">
                                    Proximidad Social
                                </p>

                                <p className="mt-1 text-[10px] text-[#c4a9e0]">
                                    Atención a la Violencia de Género Contra la Mujer
                                </p>
                            </div>
                        </Link>

                    </div>

                    <div className="hidden text-center xl:block">
                        <p className="text-[10px] font-semibold uppercase tracking-[0.24em] text-slate-400">
                            Secretaría de Seguridad Pública
                        </p>

                        <p className="mt-1 text-xs font-bold tracking-widest">
                            GUARDIA CIVIL · MICHOACÁN
                        </p>
                    </div>

                    <div className="flex items-center gap-3">

                        <button
                            type="button"
                            aria-label="Abrir menú de usuario"
                            aria-expanded={accountOpen}
                            onClick={() => {
                                setHoverOpen(false);
                                setManualOpen(false);
                                setAccountOpen(!accountOpen);
                            }}
                            className="flex items-center gap-3 rounded-lg p-1.5 transition hover:bg-white/10"
                        >

                            <div className="flex h-10 w-10 items-center justify-center rounded-full border border-white/15 bg-[#79529b] text-sm font-bold">
                                {initials}
                            </div>

                            <div className="hidden text-left sm:block">
                                <p className="max-w-[160px] truncate text-sm font-semibold">
                                    {user.name}
                                </p>

                                <p className="text-[10px] text-slate-400">
                                    Cuenta institucional
                                </p>
                            </div>

                            <Icon name="down" className="h-4 w-4 text-slate-400" />

                        </button>

                    </div>

                </div>

            </header>

            {(sidebarOpen || accountOpen) && (
                <button
                    type="button"
                    aria-label="Cerrar paneles"
                    onClick={closeMenus}
                    className="fixed inset-0 top-[76px] z-40 cursor-default bg-[#101c30]/20 backdrop-blur-[1px]"
                />
            )}

            <div
                onMouseEnter={() => {
                    if (window.matchMedia('(hover: hover) and (pointer: fine)').matches) {
                        setAccountOpen(false);
                        setHoverOpen(true);
                    }
                }}
                onMouseLeave={() => setHoverOpen(false)}
                className={`fixed bottom-0 left-0 top-[76px] z-50 transition-[width] duration-300 ${sidebarOpen
                    ? 'w-[min(300px,90vw)]'
                    : 'pointer-events-none w-0 lg:pointer-events-auto lg:w-[18px]'
                    }`}
            >

                {!sidebarOpen && (
                    <div className="absolute left-0 top-1/2 hidden h-20 w-[18px] -translate-y-1/2 items-center justify-center rounded-r-lg bg-[#152238] text-white shadow-lg lg:flex">
                        <Icon name="chevron" className="h-3 w-3" />
                    </div>
                )}

                <aside
                    aria-hidden={!sidebarOpen}
                    inert={!sidebarOpen}
                    className={`flex h-full w-[min(300px,90vw)] flex-col bg-[#152238] text-white shadow-2xl transition-transform duration-300 ${sidebarOpen ? 'translate-x-0' : '-translate-x-full'
                        }`}
                >

                    <div className="border-b border-white/10 px-5 py-6">

                        <div className="flex items-center justify-between">
                            <p className="text-[10px] font-bold uppercase tracking-[0.2em] text-[#c4a9e0]">
                                Menú institucional
                            </p>

                            <button
                                type="button"
                                aria-label="Cerrar menú"
                                onClick={closeMenus}
                                className="rounded-md p-2 text-slate-400 hover:bg-white/10 hover:text-white"
                            >
                                <Icon name="close" className="h-4 w-4" />
                            </button>
                        </div>

                        <p className="mt-2 text-lg font-bold">
                            Panel de control
                        </p>

                    </div>

                    <nav className="flex-1 overflow-y-auto px-4 py-5">

                        {navigation.filter(group => {
                            if (group.title === 'Administración') return canViewSettings;
                            if (group.title === 'Operación') return canViewOperation;
                            return true;
                        }).map(group => (
                            <section key={group.title} className="mb-7">

                                <h2 className="mb-3 px-3 text-[10px] font-bold uppercase tracking-[0.18em] text-slate-400">
                                    {group.title}
                                </h2>

                                <div className="space-y-1">

                                    {group.items.map(item => {
                                        if (item.href === '/citizen-attention' && !canViewCitizenAttention) return null;
                                        if (item.permission && grants[item.permission] !== true) return null;
                                        if (item.children) {
                                            if (!item.children.some(showChild)) return null;
                                            return (
                                                <div key={item.name}>
                                                    <button
                                                        type="button"
                                                        aria-expanded={activitiesOpen}
                                                        aria-controls="activities-submenu"
                                                        onClick={() => setActivitiesOpen(open => !open)}
                                                        className={`flex w-full items-center gap-3 rounded-lg px-3 py-3 text-left transition ${activitiesActive
                                                            ? 'bg-[#79529b]/25 text-white'
                                                            : 'text-slate-300 hover:bg-white/10 hover:text-white'
                                                            }`}
                                                    >
                                                        <Icon name={item.icon} className="h-5 w-5 shrink-0" />
                                                        <span className="flex-1 text-[13px] font-medium">{item.name}</span>
                                                        <Icon name="down" className={`h-4 w-4 shrink-0 transition-transform ${activitiesOpen ? 'rotate-180' : ''}`} />
                                                    </button>
                                                    <div
                                                        id="activities-submenu"
                                                        hidden={!activitiesOpen}
                                                        className="ml-5 mt-1 space-y-1 border-l border-white/15 pl-2"
                                                    >
                                                        {item.children.filter(showChild).map(child => {
                                                            const active = isActive(child.href);
                                                            return (
                                                                <Link
                                                                    key={child.href}
                                                                    href={child.href}
                                                                    onClick={closeMenus}
                                                                    aria-current={active ? 'page' : undefined}
                                                                    className={`flex items-center gap-2.5 rounded-lg px-2.5 py-3 transition ${active
                                                                        ? 'bg-[#79529b] text-white'
                                                                        : 'text-slate-300 hover:bg-white/10 hover:text-white'
                                                                        }`}
                                                                >
                                                                    <Icon name={child.icon} className="h-4 w-4 shrink-0" />
                                                                    <span className="flex-1 text-left text-[12px] font-medium">{child.name}</span>
                                                                    {active && <span className="h-2 w-2 shrink-0 rounded-full bg-white" />}
                                                                </Link>
                                                            );
                                                        })}
                                                    </div>
                                                </div>
                                            );
                                        }

                                        const active = isActive(item.href);

                                        return (
                                            <Link
                                                key={item.name}
                                                href={item.href}
                                                onClick={closeMenus}
                                                aria-current={active ? 'page' : undefined}
                                                className={`flex items-center gap-3 rounded-lg px-3 py-3 transition ${active
                                                    ? 'bg-[#79529b] text-white'
                                                    : 'text-slate-300 hover:bg-white/10 hover:text-white'
                                                    }`}
                                            >
                                                <Icon name={item.icon} className="h-5 w-5 shrink-0" />
                                                <span className="flex-1 text-left text-[13px] font-medium">
                                                    {item.name}
                                                </span>
                                                {active && (
                                                    <div className="h-2 w-2 rounded-full bg-white" />
                                                )}
                                            </Link>
                                        );
                                    })}

                                </div>

                            </section>
                        ))}

                    </nav>

                    <div className="border-t border-white/10 p-5">
                        <div className="flex items-center gap-3">
                            <Icon name="shield" className="h-6 w-6 text-[#c4a9e0]" />

                            <div>
                                <p className="text-xs font-semibold">
                                    Guardia Civil
                                </p>

                                <p className="mt-1 text-[10px] text-slate-400">
                                    Uso exclusivamente institucional
                                </p>
                            </div>
                        </div>
                    </div>

                </aside>

            </div>

            <aside
                aria-hidden={!accountOpen}
                inert={!accountOpen}
                className={`fixed bottom-0 right-0 top-[76px] z-50 flex w-[min(350px,95vw)] flex-col border-l border-slate-200 bg-white shadow-2xl transition-transform duration-300 ${accountOpen ? 'translate-x-0' : 'translate-x-full'
                    }`}
            >

                <div className="relative overflow-hidden bg-[#152238] px-6 pb-14 pt-5 text-white">

                    <div className="absolute -right-14 -top-20 h-64 w-64 rounded-full border border-white/10" />

                    <div className="relative flex items-center justify-between">

                        <p className="text-xs font-semibold uppercase tracking-widest">
                            Mi cuenta
                        </p>

                        <button
                            type="button"
                            aria-label="Cerrar perfil"
                            onClick={() => setAccountOpen(false)}
                            className="rounded-lg p-2 hover:bg-white/10"
                        >
                            <Icon name="close" />
                        </button>

                    </div>

                </div>

                <div className="relative -mt-10 px-6">

                    <div className="flex h-20 w-20 items-center justify-center rounded-full border-4 border-white bg-[#79529b] text-2xl font-bold text-white shadow-md">
                        {initials}
                    </div>

                    <h2 className="mt-4 text-xl font-bold">
                        {user.name}
                    </h2>

                    <p className="mt-1 break-all text-sm text-slate-500">
                        {user.email}
                    </p>

                    <p className="mt-4 inline-flex rounded-md bg-[#79529b]/10 px-3 py-1.5 text-xs font-semibold text-[#79529b]">
                        Personal institucional
                    </p>

                </div>

                <div className="flex-1" />

                <div className="border-t border-slate-200 p-5">

                    <Link
                        href="/logout"
                        method="post"
                        as="button"
                        className="flex w-full items-center justify-center gap-3 rounded-lg border border-red-200 bg-red-50 px-4 py-3.5 text-sm font-semibold text-red-700 transition hover:bg-red-100"
                    >
                        <Icon name="logout" />
                        Cerrar sesión
                    </Link>

                </div>

            </aside>

            <main className="min-h-screen pt-[76px]">

                <div className="border-b border-slate-200 bg-white">

                    <div className="mx-auto flex max-w-[1440px] items-center gap-2 px-6 py-4 text-xs text-slate-500">

                        <Icon name="home" className="h-4 w-4" />

                        <Link href="/dashboard">
                            Inicio
                        </Link>

                        <Icon name="chevron" className="h-3 w-3" />

                        <span className="font-semibold text-[#79529b]">
                            {title}
                        </span>

                    </div>

                </div>

                {children}

            </main>

            <footer className="border-t border-slate-200 bg-white px-6 py-5 text-center text-[11px] text-slate-400">
                © {new Date().getFullYear()} Secretaría de Seguridad Pública · Guardia Civil · Michoacán
            </footer>

        </div>
    );
}