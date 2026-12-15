import { Head, Link } from '@inertiajs/react';
import type { ReactNode } from 'react';

const sections = [
    { id: 'responsable', label: 'Responsable' },
    { id: 'datos', label: 'Datos que tratamos' },
    { id: 'uso', label: 'Cómo los usamos' },
    { id: 'comparticion', label: 'Con quién se comparten' },
    { id: 'control', label: 'Tus opciones y derechos' },
    { id: 'seguridad', label: 'Seguridad y conservación' },
    { id: 'contacto', label: 'Contacto' },
];

function SectionTitle({ number, children }: { number: string; children: ReactNode }) {
    return (
        <div className="mb-5 flex items-start gap-4">
            <span className="flex h-9 w-9 shrink-0 items-center justify-center rounded-full bg-[#79529b]/10 text-sm font-bold text-[#79529b]">
                {number}
            </span>
            <h2 className="pt-1 text-xl font-bold tracking-tight text-[#152238] sm:text-2xl">{children}</h2>
        </div>
    );
}

export default function PrivacyPolicy() {
    return (
        <>
            <Head title="Política de Privacidad">
                <meta
                    name="description"
                    content="Política de Privacidad de la aplicación Proximidad Social y Atención a la Violencia de Género Contra la Mujer."
                />
            </Head>

            <div className="min-h-screen bg-[#f5f7fa] font-sans text-slate-700">
                <div className="h-1.5 bg-gradient-to-r from-[#14243d] via-[#79529b] to-[#14243d]" />

                <header className="border-b border-slate-200 bg-white">
                    <div className="mx-auto flex max-w-6xl items-center justify-between gap-5 px-5 py-4 sm:px-8">
                        <Link href="/" className="flex items-center gap-3">
                            <img
                                src="/img/proximidad_social_sin_fondo.png?v=3"
                                alt="Proximidad Social"
                                className="h-14 w-14 object-contain"
                            />
                            <div>
                                <p className="text-xs font-bold uppercase tracking-[0.16em] text-[#79529b]">
                                    Guardia Civil
                                </p>
                                <p className="mt-1 hidden text-sm font-semibold text-[#152238] sm:block">
                                    Secretaría de Seguridad Pública
                                </p>
                            </div>
                        </Link>

                        <Link
                            href="/"
                            className="rounded-md border border-slate-300 px-4 py-2.5 text-sm font-semibold text-[#152238] transition hover:border-[#79529b] hover:text-[#79529b]"
                        >
                            Volver al inicio
                        </Link>
                    </div>
                </header>

                <main>
                    <section className="border-b border-slate-200 bg-[#101c30] text-white">
                        <div className="mx-auto max-w-6xl px-5 py-14 sm:px-8 sm:py-20">
                            <div className="max-w-3xl">
                                <p className="text-xs font-bold uppercase tracking-[0.24em] text-[#c3a7df]">
                                    Información para usuarios
                                </p>
                                <h1 className="mt-4 text-3xl font-bold tracking-tight sm:text-5xl">
                                    Política de Privacidad
                                </h1>
                                <p className="mt-5 max-w-2xl text-base leading-8 text-slate-300 sm:text-lg">
                                    Esta política explica de forma clara cómo la aplicación Proximidad Social y
                                    Atención a la Violencia de Género Contra la Mujer recopila, usa, protege y comparte información.
                                </p>
                                <div className="mt-7 flex flex-wrap gap-x-8 gap-y-2 text-sm text-slate-400">
                                    <p>
                                        <span className="font-semibold text-white">Vigente desde:</span> 10 de diciembre
                                        de 2026
                                    </p>
                                    <p>
                                        <span className="font-semibold text-white">Última actualización:</span> 10 de
                                        diciembre de 2026
                                    </p>
                                </div>
                            </div>
                        </div>
                    </section>

                    <div className="mx-auto grid max-w-6xl gap-8 px-5 py-10 sm:px-8 lg:grid-cols-[240px_minmax(0,1fr)] lg:py-14">
                        <aside className="lg:sticky lg:top-6 lg:self-start">
                            <nav
                                aria-label="Contenido de la política"
                                className="rounded-xl border border-slate-200 bg-white p-5 shadow-sm"
                            >
                                <p className="text-xs font-bold uppercase tracking-[0.18em] text-slate-400">
                                    Contenido
                                </p>
                                <ul className="mt-4 space-y-1">
                                    {sections.map((section) => (
                                        <li key={section.id}>
                                            <a
                                                href={`#${section.id}`}
                                                className="block rounded-md px-3 py-2 text-sm font-medium text-slate-600 transition hover:bg-[#79529b]/5 hover:text-[#79529b]"
                                            >
                                                {section.label}
                                            </a>
                                        </li>
                                    ))}
                                </ul>
                            </nav>
                        </aside>

                        <article className="overflow-hidden rounded-xl border border-slate-200 bg-white shadow-sm">
                            <div className="border-b border-[#79529b]/15 bg-[#79529b]/5 p-6 sm:p-8">
                                <p className="leading-7 text-slate-700">
                                    Esta política se aplica a la aplicación móvil, a la plataforma web y a los servicios
                                    asociados de este sistema institucional. El acceso está reservado a personal
                                    autorizado; la aplicación no muestra publicidad ni vende datos personales.
                                </p>
                            </div>

                            <div className="divide-y divide-slate-200">
                                <section id="responsable" className="scroll-mt-6 p-6 sm:p-8">
                                    <SectionTitle number="1">Responsable del tratamiento</SectionTitle>
                                    <div className="space-y-4 leading-7">
                                        <p>
                                            La{' '}
                                            <strong className="text-[#152238]">
                                                Secretaría de Seguridad Pública del Estado de Michoacán de Ocampo
                                            </strong>{' '}
                                            es responsable del tratamiento y protección de los datos personales
                                            utilizados por esta aplicación.
                                        </p>
                                        <div className="rounded-lg border border-slate-200 bg-slate-50 p-5 text-sm leading-6">
                                            <p className="font-semibold text-[#152238]">Domicilio institucional</p>
                                            <p className="mt-1">
                                                Teodoro Gamero núm. 165, colonia Sentimientos de la Nación, C.P. 58178,
                                                Morelia, Michoacán, México.
                                            </p>
                                        </div>
                                    </div>
                                </section>

                                <section id="datos" className="scroll-mt-6 p-6 sm:p-8">
                                    <SectionTitle number="2">Datos que recopilamos</SectionTitle>
                                    <div className="space-y-5 leading-7">
                                        <p>La información depende de las funciones que use el personal autorizado:</p>
                                        <ul className="grid gap-4 sm:grid-cols-2">
                                            <li className="rounded-lg border border-slate-200 p-5">
                                                <h3 className="font-bold text-[#152238]">Cuenta e identidad</h3>
                                                <p className="mt-2 text-sm leading-6">
                                                    Nombre, correo institucional, credenciales protegidas, rol y
                                                    permisos asignados.
                                                </p>
                                            </li>
                                            <li className="rounded-lg border border-slate-200 p-5">
                                                <h3 className="font-bold text-[#152238]">Dispositivo y acceso</h3>
                                                <p className="mt-2 text-sm leading-6">
                                                    Nombre e identificador del dispositivo, plataforma, versión de la
                                                    app, dirección IP, agente de usuario, sesión y registros de
                                                    auditoría.
                                                </p>
                                            </li>
                                            <li className="rounded-lg border border-slate-200 p-5">
                                                <h3 className="font-bold text-[#152238]">Ubicación precisa</h3>
                                                <p className="mt-2 text-sm leading-6">
                                                    Coordenadas, precisión aproximada y origen GPS o manual cuando se
                                                    registra la ubicación de una actividad. La app no necesita recopilar
                                                    ubicación continuamente en segundo plano.
                                                </p>
                                            </li>
                                            <li className="rounded-lg border border-slate-200 p-5">
                                                <h3 className="font-bold text-[#152238]">Actividades y contenido</h3>
                                                <p className="mt-2 text-sm leading-6">
                                                    Fecha, municipio, domicilio, lugar, descripción, enlace o contacto,
                                                    asistencia, acuerdos y fotografías de evidencia aportadas por el
                                                    usuario.
                                                </p>
                                            </li>
                                        </ul>
                                        <p className="text-sm leading-6 text-slate-600">
                                            La aplicación también utiliza cookies o identificadores de sesión
                                            estrictamente necesarios para autenticar al usuario, mantener la seguridad y
                                            operar la plataforma. No se usan para publicidad.
                                        </p>
                                    </div>
                                </section>

                                <section id="uso" className="scroll-mt-6 p-6 sm:p-8">
                                    <SectionTitle number="3">Cómo usamos la información</SectionTitle>
                                    <ul className="list-disc space-y-3 pl-6 leading-7 marker:text-[#79529b]">
                                        <li>
                                            Autenticar a los usuarios y administrar cuentas, roles, permisos y sesiones.
                                        </li>
                                        <li>
                                            Registrar, coordinar, consultar y dar seguimiento a actividades
                                            institucionales de proximidad social y prevención de la violencia de género.
                                        </li>
                                        <li>
                                            Ubicar las actividades en el mapa, sugerir un domicilio a partir de
                                            coordenadas y conservar evidencia fotográfica.
                                        </li>
                                        <li>Generar indicadores operativos, conteos y reportes institucionales.</li>
                                        <li>
                                            Prevenir accesos no autorizados, investigar incidentes y mantener registros
                                            de auditoría.
                                        </li>
                                        <li>
                                            Cumplir obligaciones legales, administrativas, de transparencia y archivo
                                            aplicables.
                                        </li>
                                    </ul>
                                    <div className="mt-6 rounded-lg border-l-4 border-[#79529b] bg-[#79529b]/5 p-5 text-sm leading-6">
                                        Los permisos de ubicación, cámara o galería se solicitan únicamente cuando son
                                        necesarios para la función elegida. El usuario puede rechazarlos desde el
                                        sistema operativo, aunque esa función específica podría no estar disponible.
                                    </div>
                                </section>

                                <section id="comparticion" className="scroll-mt-6 p-6 sm:p-8">
                                    <SectionTitle number="4">Con quién se comparte</SectionTitle>
                                    <div className="space-y-4 leading-7">
                                        <p>
                                            <strong className="text-[#152238]">
                                                No vendemos, rentamos ni comercializamos datos personales.
                                            </strong>{' '}
                                            El acceso interno se limita al personal autorizado según su rol.
                                        </p>
                                        <p>
                                            La información puede comunicarse a autoridades competentes cuando exista una
                                            solicitud debidamente fundada, una obligación legal o una finalidad jurídica
                                            o administrativa permitida.
                                        </p>
                                        <p>
                                            Para prestar funciones técnicas pueden intervenir proveedores de
                                            infraestructura o servicios sujetos a medidas de seguridad y
                                            confidencialidad:
                                        </p>
                                        <ul className="list-disc space-y-3 pl-6 marker:text-[#79529b]">
                                            <li>
                                                Al solicitar una dirección a partir de la ubicación, las coordenadas se
                                                envían al servicio de geocodificación configurado, que puede ser
                                                OpenStreetMap/Nominatim.
                                            </li>
                                            <li>
                                                Al mostrar el mapa, el proveedor de mapas base puede recibir datos
                                                técnicos de la solicitud, como la dirección IP.
                                            </li>
                                            <li>
                                                Si el usuario elige abrir una ubicación en Google Maps, abandona la
                                                aplicación y las coordenadas se envían a Google bajo su propia política
                                                de privacidad.
                                            </li>
                                        </ul>
                                    </div>
                                </section>

                                <section id="control" className="scroll-mt-6 p-6 sm:p-8">
                                    <SectionTitle number="5">Tus opciones y derechos</SectionTitle>
                                    <div className="space-y-4 leading-7">
                                        <p>
                                            El titular puede solicitar el{' '}
                                            <strong className="text-[#152238]">
                                                acceso, rectificación, cancelación u oposición
                                            </strong>{' '}
                                            al tratamiento de sus datos personales (derechos ARCO), así como revocar su
                                            consentimiento cuando proceda.
                                        </p>
                                        <p>
                                            La solicitud puede presentarse ante la Secretaría de Seguridad Pública o
                                            mediante la Plataforma Nacional de Transparencia. Algunas solicitudes de
                                            cancelación pueden estar limitadas por obligaciones legales,
                                            administrativas, de seguridad pública o de conservación documental.
                                        </p>
                                        <a
                                            href="https://www.plataformadetransparencia.org.mx/"
                                            target="_blank"
                                            rel="noreferrer"
                                            className="inline-flex items-center gap-2 rounded-md bg-[#152238] px-5 py-3 text-sm font-semibold text-white transition hover:bg-[#79529b]"
                                        >
                                            Ir a la Plataforma Nacional de Transparencia{' '}
                                            <span aria-hidden="true">↗</span>
                                        </a>
                                    </div>
                                </section>

                                <section id="seguridad" className="scroll-mt-6 p-6 sm:p-8">
                                    <SectionTitle number="6">Seguridad y conservación</SectionTitle>
                                    <div className="space-y-4 leading-7">
                                        <p>
                                            Aplicamos medidas administrativas y técnicas para limitar el acceso,
                                            proteger las credenciales, controlar permisos, registrar operaciones y
                                            reducir el riesgo de pérdida, alteración o divulgación no autorizada.
                                        </p>
                                        <p>
                                            Los datos se conservan durante el tiempo necesario para operar el sistema y
                                            cumplir las obligaciones legales, administrativas y archivísticas
                                            aplicables. Las sesiones y tokens de acceso pueden vencer o revocarse; los
                                            registros institucionales se eliminan o bloquean conforme a las reglas de
                                            conservación autorizadas.
                                        </p>
                                        <p>
                                            La aplicación está dirigida exclusivamente a personal autorizado y no está
                                            diseñada para que niñas, niños o adolescentes creen cuentas. Los conteos
                                            agregados de asistentes menores de edad no pretenden identificarlos.
                                        </p>
                                    </div>
                                </section>

                                <section id="contacto" className="scroll-mt-6 p-6 sm:p-8">
                                    <SectionTitle number="7">Contacto y cambios a esta política</SectionTitle>
                                    <div className="space-y-5 leading-7">
                                        <p>
                                            Para dudas sobre privacidad o para ejercer derechos, puede acudir a la
                                            Secretaría de Seguridad Pública en el domicilio indicado, de lunes a viernes
                                            de 9:00 a 18:00 horas.
                                        </p>
                                        <div className="flex flex-wrap gap-3">
                                            <a
                                                href="https://ssp.michoacan.gob.mx/aviso-de-privacidad-integral/"
                                                target="_blank"
                                                rel="noreferrer"
                                                className="inline-flex items-center gap-2 rounded-md border border-[#79529b] px-5 py-3 text-sm font-semibold text-[#79529b] transition hover:bg-[#79529b] hover:text-white"
                                            >
                                                Aviso integral de la SSP <span aria-hidden="true">↗</span>
                                            </a>
                                            <a
                                                href="https://ssp.michoacan.gob.mx/"
                                                target="_blank"
                                                rel="noreferrer"
                                                className="inline-flex items-center gap-2 rounded-md border border-slate-300 px-5 py-3 text-sm font-semibold text-[#152238] transition hover:border-[#152238]"
                                            >
                                                Portal institucional <span aria-hidden="true">↗</span>
                                            </a>
                                        </div>
                                        <p>
                                            Podemos actualizar esta política cuando cambien las funciones, proveedores o
                                            disposiciones aplicables. La versión vigente y su fecha de actualización
                                            estarán siempre disponibles en esta misma URL pública.
                                        </p>
                                    </div>
                                </section>
                            </div>
                        </article>
                    </div>
                </main>

                <footer className="border-t border-white/10 bg-[#101c30] text-slate-300">
                    <div className="mx-auto flex max-w-6xl flex-col justify-between gap-4 px-5 py-8 text-sm sm:flex-row sm:items-center sm:px-8">
                        <p>© 2026 Secretaría de Seguridad Pública · Gobierno de Michoacán</p>
                        <p className="text-xs text-slate-400">
                            Proximidad Social y Atención a la Violencia de Género Contra la Mujer
                        </p>
                    </div>
                </footer>
            </div>
        </>
    );
}
