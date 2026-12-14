import type { Cable, Device, Face, Faceplate, Port } from '@/types';

/** Cable colors people write, as the color to draw. Anything else falls back to the cable's kind. */
const named: Record<string, string> = {
    blue: '#3b82f6',
    red: '#ef4444',
    yellow: '#eab308',
    green: '#22c55e',
    orange: '#f97316',
    purple: '#a855f7',
    violet: '#8b5cf6',
    pink: '#ec4899',
    white: '#e5e7eb',
    grey: '#9ca3af',
    gray: '#9ca3af',
    black: '#3f444c',
    cyan: '#06b6d4',
    teal: '#14b8a6',
    aqua: '#22d3ee',
    brown: '#a16207',
    beige: '#d6c7a1',
};

const byKind: Record<string, string> = {
    ethernet: '#60a5fa',
    fiber: '#22d3ee',
    dac: '#94a3b8',
    power: '#4b5563',
    usb: '#a3a3a3',
    hdmi: '#525252',
    serial: '#38bdf8',
    other: '#a1a1aa',
};

/** The color to draw a cable in: its own color when it's one we know, else one for its kind. */
export function cableColor(cable: Pick<Cable, 'color' | 'kind'>): string {
    const color = cable.color?.trim().toLowerCase();
    if (color && named[color]) return named[color];
    if (color && /^#[0-9a-f]{3,8}$/.test(color)) return color;

    return byKind[cable.kind] ?? byKind.other;
}

export const portKindLabels: Record<string, string> = {
    rj45: 'RJ45',
    sfp: 'SFP',
    'sfp-plus': 'SFP+',
    sfp28: 'SFP28',
    qsfp: 'QSFP',
    lc: 'LC fiber',
    'power-in': 'Power in',
    'power-out': 'Power outlet',
    usb: 'USB',
    console: 'Console',
    hdmi: 'HDMI',
    other: 'Other',
};

/** The cable kind that usually goes with a port kind, to start a new cable with. */
export function cableKindFor(portKind: string | undefined): string {
    switch (portKind) {
        case 'sfp':
        case 'sfp-plus':
        case 'sfp28':
        case 'qsfp':
            return 'dac';
        case 'lc':
            return 'fiber';
        case 'power-in':
        case 'power-out':
            return 'power';
        case 'usb':
            return 'usb';
        case 'hdmi':
            return 'hdmi';
        case 'console':
            return 'serial';
        default:
            return 'ethernet';
    }
}

export type CableEnd = { cable: Cable; here: string | null; device: number; port: string | null };

/** Finds the cable in a port by device and port name. */
export function cableIndex(cables: Cable[]) {
    const ends = new Map<string, CableEnd>();
    cables.forEach((cable) => {
        if (cable.from_port)
            ends.set(`${cable.from_device_id}:${cable.from_port}`, {
                cable,
                here: cable.from_port,
                device: cable.to_device_id,
                port: cable.to_port,
            });
        if (cable.to_port)
            ends.set(`${cable.to_device_id}:${cable.to_port}`, {
                cable,
                here: cable.to_port,
                device: cable.from_device_id,
                port: cable.from_port,
            });
    });

    return (deviceId: number, port: string) => ends.get(`${deviceId}:${port}`) ?? null;
}

/** A port as the faceplate draws it: recorded, or a stand-in when the device has none recorded. */
export type PortView = {
    name: string;
    kind: string;
    face: Face;
    poe: boolean;
    cable: Cable | null;
    /** Drawn to show what the device looks like; there's no recorded port to click. */
    standIn: boolean;
};

/**
 * The ports to draw on a device: its recorded ports, or, with none recorded, the ones its faceplate
 * comes with, or its port count as numbered RJ45 ports.
 */
export function portViews(device: Device, ports: Port[], cables: Cable[], plate: Faceplate | undefined): PortView[] {
    const find = cableIndex(cables);
    const own = ports.filter((p) => p.device_id === device.id).sort((a, b) => a.position - b.position || a.id - b.id);
    if (own.length > 0) {
        return own.map((p) => ({
            name: p.name,
            kind: p.kind,
            face: p.face,
            poe: p.poe,
            cable: find(device.id, p.name)?.cable ?? null,
            standIn: false,
        }));
    }
    if (plate && plate.ports.length > 0) {
        return plate.ports.map((p) => ({ ...p, cable: null, standIn: true }));
    }

    return Array.from({ length: Math.min(device.ports, 96) }, (_, i) => ({
        name: String(i + 1),
        kind: 'rj45',
        face: 'front' as Face,
        poe: false,
        cable: find(device.id, String(i + 1))?.cable ?? null,
        standIn: true,
    }));
}
