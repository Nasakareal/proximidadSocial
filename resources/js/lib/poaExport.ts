import { dateStyle, poaParts, timeStyle } from './poaTemplate';

type PoaActivity = {
    id: number;
    legacy_poa_folio?: number | null;
    activity_at: string;
    municipality: string;
    place: string;
    liaison: string | null;
    sector_name: string;
    activity_type_name: string;
    description: string;
    attendees: number | null;
    children: number | null;
    students: number | null;
    agreements: string | null;
    contact?: string | null;
};

const localFormatter = new Intl.DateTimeFormat('en-CA', {
    timeZone: 'America/Mexico_City', year: 'numeric', month: '2-digit', day: '2-digit',
    hour: '2-digit', minute: '2-digit', second: '2-digit', hourCycle: 'h23',
});

function localParts(value: string) {
    const date = new Date(value);
    if (Number.isNaN(date.getTime())) return null;
    const parts = Object.fromEntries(localFormatter.formatToParts(date).map(part => [part.type, part.value]));
    return { day: `${parts.year}-${parts.month}-${parts.day}`, year: Number(parts.year), month: Number(parts.month), date: Number(parts.day), hour: Number(parts.hour), minute: Number(parts.minute), second: Number(parts.second) };
}

export function activityDay(value: string): string {
    return localParts(value)?.day ?? '';
}

const encoder = new TextEncoder();
const crcTable = Uint32Array.from({ length: 256 }, (_, index) => {
    let value = index;
    for (let i = 0; i < 8; i++) value = (value >>> 1) ^ ((value & 1) ? 0xedb88320 : 0);
    return value >>> 0;
});

function crc32(bytes: Uint8Array): number {
    let crc = 0xffffffff;
    for (const byte of bytes) crc = (crc >>> 8) ^ crcTable[(crc ^ byte) & 255];
    return (crc ^ 0xffffffff) >>> 0;
}

function zip(parts: Record<string, string>): Uint8Array<ArrayBuffer> {
    const files = Object.entries(parts).map(([name, value]) => ({ name: encoder.encode(name), data: encoder.encode(value) }));
    const localSize = files.reduce((total, f) => total + 30 + f.name.length + f.data.length, 0);
    const centralSize = files.reduce((total, f) => total + 46 + f.name.length, 0);
    if (localSize + centralSize + 22 > 0xffffffff) throw new Error('El archivo supera el tamaño permitido. Aplica un filtro de fechas.');
    const result = new Uint8Array(localSize + centralSize + 22);
    const view = new DataView(result.buffer);
    const u16 = (at: number, value: number) => view.setUint16(at, value, true);
    const u32 = (at: number, value: number) => view.setUint32(at, value, true);
    let offset = 0;
    let central = localSize;
    for (const file of files) {
        const crc = crc32(file.data);
        u32(offset, 0x04034b50); u16(offset + 4, 20); u16(offset + 6, 0x0800); u16(offset + 12, 33);
        u32(offset + 14, crc); u32(offset + 18, file.data.length); u32(offset + 22, file.data.length); u16(offset + 26, file.name.length);
        result.set(file.name, offset + 30); result.set(file.data, offset + 30 + file.name.length);
        u32(central, 0x02014b50); u16(central + 4, 20); u16(central + 6, 20); u16(central + 8, 0x0800); u16(central + 14, 33);
        u32(central + 16, crc); u32(central + 20, file.data.length); u32(central + 24, file.data.length); u16(central + 28, file.name.length); u32(central + 42, offset);
        result.set(file.name, central + 46);
        offset += 30 + file.name.length + file.data.length;
        central += 46 + file.name.length;
    }
    u32(central, 0x06054b50); u16(central + 8, files.length); u16(central + 10, files.length); u32(central + 12, centralSize); u32(central + 16, localSize);
    return result;
}

function escapeXml(value: string): string {
    return value.replace(/[^\u0009\u000a\u000d\u0020-\ud7ff\ue000-\ufffd\u{10000}-\u{10ffff}]/gu, '').replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;');
}

function cell(column: number, row: number, value: string | number | null | undefined, style: number): string {
    const ref = `${String.fromCharCode(65 + column)}${row}`;
    if (value === null || value === undefined || value === '') return `<c r="${ref}" s="${style}"/>`;
    if (typeof value === 'number' && Number.isFinite(value)) return `<c r="${ref}" s="${style}"><v>${value}</v></c>`;
    return `<c r="${ref}" s="${style}" t="inlineStr"><is><t xml:space="preserve">${escapeXml(String(value))}</t></is></c>`;
}

const monthNames = ['ENERO', 'FEBRERO', 'MARZO', 'ABRIL', 'MAYO', 'JUNIO', 'JULIO', 'AGOSTO', 'SEPTIEMBRE', 'OCTUBRE', 'NOVIEMBRE', 'DICIEMBRE'];
const monthStyles = [10, 9, 9, 10, 10, 9, 9, 10, 12, 9, 12, 9, 13, 13];
const rowStyles = [9, dateStyle, timeStyle, 1, 1, 1, 1, 1, 3, 1, 3, 1, 3, 3];

export function buildPoa(activities: readonly PoaActivity[], canViewContact: boolean): Uint8Array<ArrayBuffer> {
    const sorted = [...activities].sort((a, b) => a.activity_at.localeCompare(b.activity_at) || a.id - b.id);
    let rowNumber = 13;
    let currentMonth = '';
    const rows: string[] = [];
    const years = new Set<number>();
    for (const activity of sorted) {
        const parts = localParts(activity.activity_at);
        const month = parts ? `${parts.year}-${parts.month}` : 'unknown';
        if (parts) years.add(parts.year);
        if (month !== currentMonth) {
            currentMonth = month;
            const label = parts ? `MES DE ${monthNames[parts.month - 1]} ${parts.year}` : 'SIN FECHA';
            rows.push(`<row r="${rowNumber}" ht="33" customHeight="1">${monthStyles.map((style, i) => cell(i, rowNumber, i === 0 ? label : null, style)).join('')}</row>`);
            rowNumber++;
        }
        const date = parts ? Date.UTC(parts.year, parts.month - 1, parts.date) / 86400000 + 25569 : null;
        const time = parts ? (parts.hour * 3600 + parts.minute * 60 + parts.second) / 86400 : null;
        const values = [activity.legacy_poa_folio ?? `SIS-${activity.id}`, date, time, activity.municipality, activity.place, activity.liaison, activity.sector_name, activity.activity_type_name, activity.description, activity.attendees, activity.children, activity.students, activity.agreements, canViewContact ? activity.contact : null];
        const textLength = Math.max(activity.description.length / 110, (activity.agreements?.length ?? 0) / 85, activity.place.length / 23, (canViewContact ? activity.contact?.length ?? 0 : 0) / 110);
        const height = Math.min(409, Math.max(45, Math.ceil(textLength) * 17));
        rows.push(`<row r="${rowNumber}" ht="${height}" customHeight="1">${values.map((value, i) => cell(i, rowNumber, value, rowStyles[i])).join('')}</row>`);
        rowNumber++;
    }
    if (rowNumber > 1048577) throw new Error('Demasiadas actividades para una hoja de Excel. Aplica un filtro.');
    const yearLabel = [...years].sort((a, b) => a - b).join(' - ');
    const title = yearLabel ? `PROGRAMA OPERATIVO ANUAL (POA) ${yearLabel}.` : 'PROGRAMA OPERATIVO ANUAL (POA).';
    const parts = { ...poaParts };
    parts['xl/worksheets/sheet1.xml'] = parts['xl/worksheets/sheet1.xml'].replaceAll('__LAST__', String(rowNumber - 1)).replace('PROGRAMA OPERATIVO ANUAL (POA) 2026.', title).replace('__ROWS__', () => rows.join(''));
    parts['xl/workbook.xml'] = parts['xl/workbook.xml'].replace('POA 2026 PROXIMIDAD SOCIAL', years.size === 1 ? `POA ${yearLabel} PROXIMIDAD SOCIAL` : 'POA PROXIMIDAD SOCIAL');
    return zip(parts);
}

export function downloadPoa(activities: readonly PoaActivity[], canViewContact: boolean, scope: 'filtradas' | 'todas') {
    const bytes = buildPoa(activities, canViewContact);
    const url = URL.createObjectURL(new Blob([bytes], { type: 'application/vnd.openxmlformats-officedocument.spreadsheetml.sheet' }));
    const anchor = document.createElement('a');
    anchor.href = url;
    anchor.download = `POA-Actividades-${scope}-${activityDay(new Date().toISOString())}.xlsx`;
    document.body.appendChild(anchor);
    anchor.click();
    anchor.remove();
    window.setTimeout(() => URL.revokeObjectURL(url), 1000);
}
