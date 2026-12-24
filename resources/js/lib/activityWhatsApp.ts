export type ShareableActivity = {
    id: number;
    activity_at: string;
    activity_type_name: string;
    municipality: string;
    operational_cell: string | null;
    official_unit: string | null;
    description: string;
    attendees: number | null;
    children: number | null;
    students: number | null;
    attendance_notes: string | null;
    agreements: string | null;
    liaison: string | null;
    contact?: string | null;
};

const bold = (value: string) => `*${value}*`;

function activityDate(value: string): string {
    const date = new Date(value);
    if (Number.isNaN(date.getTime())) return 'FECHA Y HORA NO REGISTRADAS.';

    const day = new Intl.DateTimeFormat('es-MX', {
        day: '2-digit',
        month: 'long',
        year: 'numeric',
        timeZone: 'America/Mexico_City',
    }).format(date);
    const time = new Intl.DateTimeFormat('es-MX', {
        hour: '2-digit',
        minute: '2-digit',
        hour12: false,
        timeZone: 'America/Mexico_City',
    }).format(date);

    return `${day.replace(/ de /gi, ' DE ').toUpperCase()}, SIENDO LAS ${time} HORAS.`;
}

function impact(activity: ShareableActivity): string | null {
    if (activity.attendees === null) return null;

    const breakdown = [
        activity.children !== null ? `${activity.children} niñas y niños` : '',
        activity.students !== null ? `${activity.students} alumnos` : '',
    ].filter(Boolean);
    const detail = breakdown.length ? ` (${breakdown.join(' y ')})` : '';

    return `Cabe mencionar que se logró un impacto total de ${activity.attendees} personas${detail}.`;
}

export function activityWhatsAppText(activity: ShareableActivity): string {
    const lines = [
        bold('SUBSECRETARÍA DE OPERACIÓN POLICIAL.'),
        bold('COORDINACIÓN DE AGRUPAMIENTOS.'),
        bold('AGRUPAMIENTO DE PROXIMIDAD SOCIAL Y VIOLENCIA DE GÉNERO CONTRA LA MUJER.'),
        bold(`MUNICIPIO: ${activity.municipality.toUpperCase()}.`),
        bold(activityDate(activity.activity_at)),
        bold('“PLAN MICHOACÁN POR LA PAZ Y LA JUSTICIA”.'),
        activity.operational_cell ? bold(`CÉLULA: ${activity.operational_cell.toUpperCase()}.`) : '',
        activity.official_unit ? bold(`UNIDAD OFICIAL: ${activity.official_unit.toUpperCase()}.`) : '',
        bold(`ACTIVIDAD ${String(activity.id).padStart(2, '0')}: ${activity.activity_type_name.toUpperCase()}.`),
        `${bold('GUARDIA CIVIL INFORMA:')} ${activity.description.trim()}`,
        activity.attendance_notes?.trim() ?? '',
        impact(activity) ?? '',
        activity.agreements?.trim() ? `${bold('ACUERDOS:')}\n${activity.agreements.trim()}` : '',
        activity.liaison?.trim() ? `${bold('ENLACE DE VINCULACIÓN:')}\n${activity.liaison.trim()}` : '',
        activity.contact?.trim() ? `${bold('CONTACTO:')}\n${activity.contact.trim()}` : '',
        bold('SIENDO TODO LO QUE SE TIENE QUE INFORMAR.'),
        bold('RESPETUOSAMENTE.'),
    ];

    return lines.filter((line) => line.trim() !== '').join('\n\n');
}

export async function shareActivityOnWhatsApp(activity: ShareableActivity): Promise<void> {
    const text = activityWhatsAppText(activity);

    if (navigator.share) {
        try {
            await navigator.share({ text });
            return;
        } catch (error) {
            if (error instanceof DOMException && error.name === 'AbortError') return;
        }
    }

    window.open(`https://wa.me/?text=${encodeURIComponent(text)}`, '_blank', 'noopener,noreferrer');
}
