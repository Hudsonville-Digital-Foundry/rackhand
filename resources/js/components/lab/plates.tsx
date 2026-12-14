import type { ReactNode } from 'react';

import type { PortView } from '@/lib/wiring';
import { cableColor, portKindLabels } from '@/lib/wiring';

/**
 * Faceplates: devices drawn the way they look on the rails, in millimeters, so they scale to any
 * zoom. Each is an original drawing of a common look (cloud-managed network gear, enterprise
 * servers with mesh or slatted bezels, patch and brush panels); none carries a maker's logo or name.
 * Colors come from the --plate-* theme tokens, and devices without a faceplate use the --device ones.
 */

/** One rack unit, 1.75 inches. */
export const U_MM = 44.45;

/** The width of a panel between the outside of its ears. */
export function panelWidth(width: string): number {
    return width === '10' ? 254 : 482.6;
}

const C = {
    white: 'var(--plate-white)',
    silver: 'var(--plate-silver)',
    graphite: 'var(--plate-graphite)',
    black: 'var(--plate-black)',
    port: 'var(--plate-port)',
    label: 'var(--plate-label)',
    screen: 'var(--plate-screen)',
    glow: 'var(--plate-glow)',
    led: 'var(--plate-led)',
    warn: 'var(--plate-led-warn)',
    device: 'var(--device)',
    edge: 'var(--device-edge)',
    detail: 'var(--device-detail)',
};

/** The colors a drawing is made of: a faceplate's own, or the theme's device colors. */
type Material = { body: string; ear: string; detail: string; trim: string; light: boolean };

const materials = {
    cloud: { body: C.white, ear: C.white, detail: C.port, trim: C.silver, light: true },
    graphite: { body: C.graphite, ear: C.graphite, detail: C.port, trim: C.silver, light: false },
    black: { body: C.black, ear: C.black, detail: C.port, trim: C.silver, light: false },
    steel: { body: C.silver, ear: C.graphite, detail: C.port, trim: C.white, light: true },
    device: { body: C.device, ear: C.edge, detail: C.detail, trim: C.edge, light: false },
} satisfies Record<string, Material>;

export type PlateProps = {
    /** The faceplate key, or null to draw it by kind. */
    plate: string | null;
    kind: string;
    /** Which side of the device faces the viewer. */
    side: 'front' | 'rear';
    W: number;
    units: number;
    ports: PortView[];
    /** Pixels per millimeter, to leave out detail too small to see. */
    scale: number;
    selectedPort?: string | null;
    onPort?: (port: PortView) => void;
};

type Ctx = PlateProps & { H: number; E: number; m: Material };

/** A device's face as an SVG that fills its box. */
export function PlateArt(props: PlateProps) {
    const H = props.units * U_MM;
    const E = props.W > 300 ? 16 : 10;
    const ctx: Ctx = { ...props, H, E, m: materialFor(props.plate, props.kind) };

    return (
        <svg
            viewBox={`0 0 ${props.W} ${H}`}
            width="100%"
            height="100%"
            preserveAspectRatio="none"
            className="block"
            aria-hidden={!props.onPort}
        >
            {props.side === 'rear' ? <Rear {...ctx} /> : <Front {...ctx} />}
        </svg>
    );
}

/** Patterns the drawings share. Render once on any page that draws faceplates. */
export function PlateDefs() {
    return (
        <svg width="0" height="0" className="absolute" aria-hidden focusable="false">
            <defs>
                <linearGradient id="rh-sheen" x1="0" y1="0" x2="0" y2="1">
                    <stop offset="0" stopColor="#fff" stopOpacity="0.32" />
                    <stop offset="0.35" stopColor="#fff" stopOpacity="0.06" />
                    <stop offset="1" stopColor="#000" stopOpacity="0.14" />
                </linearGradient>
                <linearGradient id="rh-metal" x1="0" y1="0" x2="0" y2="1">
                    <stop offset="0" stopColor="#fff" stopOpacity="0.55" />
                    <stop offset="0.5" stopColor="#fff" stopOpacity="0.1" />
                    <stop offset="1" stopColor="#000" stopOpacity="0.2" />
                </linearGradient>
                <pattern id="rh-hex" width="6" height="10.392" patternUnits="userSpaceOnUse">
                    <path
                        d="M3 0 L6 1.732 L6 5.196 L3 6.928 L0 5.196 L0 1.732 Z M0 8.66 L3 10.392 M6 8.66 L3 10.392 M3 6.928 L3 10.392"
                        fill="none"
                        stroke="#fff"
                        strokeOpacity="0.13"
                        strokeWidth="0.5"
                    />
                </pattern>
                <pattern id="rh-perf" width="2.4" height="2.4" patternUnits="userSpaceOnUse">
                    <circle cx="1.2" cy="1.2" r="0.62" fill="#000" fillOpacity="0.55" />
                </pattern>
                <pattern id="rh-slots" width="3.2" height="10" patternUnits="userSpaceOnUse">
                    <rect x="0.6" y="1" width="1.4" height="8" rx="0.7" fill="#000" fillOpacity="0.45" />
                </pattern>
                <pattern id="rh-bristle" width="1.4" height="10" patternUnits="userSpaceOnUse">
                    <rect x="0.2" y="0" width="0.55" height="10" fill="#9aa1ab" fillOpacity="0.55" />
                </pattern>
                <pattern id="rh-brush" width="40" height="0.9" patternUnits="userSpaceOnUse">
                    <rect width="40" height="0.35" fill="#000" fillOpacity="0.035" />
                </pattern>
            </defs>
        </svg>
    );
}

function materialFor(plate: string | null, kind: string): Material {
    if (!plate) return materials.device;
    if (plate.startsWith('cloud-')) return materials.cloud;
    if (plate.startsWith('switch-') || plate === 'kvm-1u') return materials.graphite;
    if (plate.startsWith('server-slat')) return materials.steel;
    if (kind === 'shelf') return materials.black;

    return materials.black;
}

/* Fronts */

function Front(c: Ctx) {
    const art = frontArt(c);

    return (
        <>
            {art}
            <Ears {...c} />
        </>
    );
}

function frontArt(c: Ctx): ReactNode {
    switch (c.plate) {
        case 'cloud-switch-16':
        case 'cloud-switch-24':
        case 'cloud-switch-24-poe':
        case 'cloud-switch-48':
            return <CloudSwitch {...c} />;
        case 'cloud-aggregation':
            return <CloudSwitch {...c} />;
        case 'cloud-gateway':
            return <CloudGateway {...c} />;
        case 'cloud-nvr':
            return <CloudRecorder {...c} />;
        case 'switch-24':
        case 'switch-48':
        case 'switch-sfp-24':
            return <Switch {...c} />;
        case 'firewall-1u':
            return <Firewall {...c} />;
        case 'patch-24':
        case 'patch-48':
        case 'patch-fiber-12':
            return <PatchPanel {...c} />;
        case 'brush-1u':
            return <BrushPanel {...c} />;
        case 'cable-manager-1u':
            return <RingPanel {...c} />;
        case 'blank-1u':
            return <BlankPanel {...c} />;
        case 'vent-1u':
            return <BlankPanel {...c} vented />;
        case 'server-mesh-1u':
        case 'server-mesh-2u':
            return <MeshServer {...c} />;
        case 'server-slat-1u':
        case 'server-slat-2u':
            return <SlatServer {...c} />;
        case 'server-bays-1u':
            return <BayServer {...c} small={10} />;
        case 'server-bays-2u':
        case 'storage-4u':
        case 'nas-1u':
            return <BayServer {...c} />;
        case 'mini-pc-shelf':
            return <Shelf {...c} boxes={3} />;
        case 'ups-1u':
        case 'ups-2u':
            return <Ups {...c} />;
        case 'pdu-1u':
            return <Pdu {...c} />;
        case 'kvm-1u':
            return <Console {...c} />;
        case 'shelf-1u':
            return <Shelf {...c} boxes={0} />;
    }

    switch (c.kind) {
        case 'switch':
            return <Switch {...c} />;
        case 'router':
        case 'firewall':
            return <Firewall {...c} />;
        case 'patch-panel':
            return <PatchPanel {...c} />;
        case 'cable-manager':
            return <BrushPanel {...c} />;
        case 'blank':
            return <BlankPanel {...c} vented />;
        case 'server':
            return c.units === 1 ? <BayServer {...c} small={8} /> : <BayServer {...c} />;
        case 'storage':
            return <BayServer {...c} />;
        case 'ups':
            return <Ups {...c} />;
        case 'pdu':
            return <Pdu {...c} />;
        case 'kvm':
            return <Console {...c} />;
        case 'shelf':
            return <Shelf {...c} boxes={0} />;
        case 'mini-pc':
        case 'sbc':
            return <Shelf {...c} boxes={c.kind === 'sbc' ? 2 : 1} />;
        default:
            return <Generic {...c} />;
    }
}

function Body({ c, fill, inset = 0 }: { c: Ctx; fill?: string; inset?: number }) {
    const { E, W, H, m } = c;

    return (
        <>
            <rect
                x={E - 0.5 + inset}
                y={0.5}
                width={W - 2 * E + 1 - inset * 2}
                height={H - 1}
                rx={1.4}
                style={{ fill: fill ?? m.body }}
            />
            {m.light && <rect x={E} y={0.5} width={W - 2 * E} height={H - 1} fill="url(#rh-brush)" />}
            <rect
                x={E - 0.5 + inset}
                y={0.5}
                width={W - 2 * E + 1 - inset * 2}
                height={H - 1}
                rx={1.4}
                fill="url(#rh-sheen)"
            />
        </>
    );
}

/** Rack ears with a screw in each unit. */
function Ears(c: Ctx & { tone?: string }) {
    const { E, W, H, m, units } = c;
    const ear = (x: number) => (
        <g key={x}>
            <rect x={x} y={0.4} width={E} height={H - 0.8} rx={1.2} style={{ fill: c.tone ?? m.ear }} />
            <rect x={x} y={0.4} width={E} height={H - 0.8} rx={1.2} fill="url(#rh-sheen)" />
            {Array.from({ length: units }, (_, u) => {
                const cy = u * U_MM + U_MM / 2;
                const cx = x + E / 2;
                return (
                    <g key={u}>
                        <circle cx={cx} cy={cy} r={2.9} fill="#000" fillOpacity={0.35} />
                        <circle cx={cx} cy={cy} r={2.4} style={{ fill: C.silver }} />
                        <path
                            d={`M${cx - 1.4} ${cy} H${cx + 1.4} M${cx} ${cy - 1.4} V${cy + 1.4}`}
                            stroke="#000"
                            strokeOpacity={0.45}
                            strokeWidth={0.6}
                        />
                    </g>
                );
            })}
        </g>
    );

    return (
        <>
            {ear(0)}
            {ear(W - E)}
        </>
    );
}

function Led({
    x,
    y,
    on = true,
    color = C.led,
    r = 0.9,
}: {
    x: number;
    y: number;
    on?: boolean;
    color?: string;
    r?: number;
}) {
    return <circle cx={x} cy={y} r={r} style={{ fill: on ? color : '#111' }} opacity={on ? 0.95 : 0.6} />;
}

function Screen({ x, y, w, h, lines = 2 }: { x: number; y: number; w: number; h: number; lines?: number }) {
    return (
        <g>
            <rect x={x} y={y} width={w} height={h} rx={1.6} style={{ fill: C.screen }} />
            <rect
                x={x}
                y={y}
                width={w}
                height={h}
                rx={1.6}
                fill="none"
                stroke="#000"
                strokeOpacity={0.4}
                strokeWidth={0.5}
            />
            {Array.from({ length: lines }, (_, i) => (
                <rect
                    key={i}
                    x={x + w * 0.16}
                    y={y + h * (0.3 + (i * 0.4) / Math.max(1, lines - 1 || 1))}
                    width={w * (i === 0 ? 0.55 : 0.35)}
                    height={Math.max(0.8, h * 0.09)}
                    rx={0.4}
                    style={{ fill: C.glow }}
                    opacity={i === 0 ? 0.85 : 0.45}
                />
            ))}
        </g>
    );
}

function Vents({ x, y, w, h, pattern = 'rh-slots' }: { x: number; y: number; w: number; h: number; pattern?: string }) {
    if (w <= 0 || h <= 0) return null;

    return <rect x={x} y={y} width={w} height={h} rx={1} fill={`url(#${pattern})`} />;
}

function CloudSwitch(c: Ctx) {
    const { E, W, H } = c;
    const copper = c.ports.filter((p) => p.face === 'front' && p.kind === 'rj45');
    const fiber = c.ports.filter((p) => p.face === 'front' && p.kind !== 'rj45' && p.kind !== 'console');
    const left = E + 44;
    const fiberWidth = fiber.length > 0 && copper.length > 0 ? Math.ceil(fiber.length / 2) * 16 + 8 : 0;

    return (
        <>
            <Body c={c} />
            <Screen x={E + 7} y={H / 2 - 7.5} w={22} h={15} />
            <circle
                cx={E + 36}
                cy={H / 2}
                r={2.1}
                fill="none"
                style={{ stroke: C.glow }}
                strokeWidth={0.7}
                opacity={0.9}
            />
            <rect
                x={E + 3}
                y={H - 3}
                width={W - 2 * E - 6}
                height={0.8}
                rx={0.4}
                style={{ fill: C.glow }}
                opacity={0.35}
            />
            <Ports
                c={c}
                ports={copper}
                x={left}
                y={4}
                w={W - E - 10 - fiberWidth - left}
                h={H - 8}
                rows={2}
                group={copper.length > 24 ? 12 : 8}
                spread
            />
            <Ports
                c={c}
                ports={fiber}
                x={copper.length > 0 ? W - E - 6 - fiberWidth : left}
                y={4}
                w={copper.length > 0 ? fiberWidth : W - E - 10 - left}
                h={H - 8}
                rows={copper.length > 0 ? 2 : 1}
                group={copper.length > 0 ? 0 : 4}
            />
        </>
    );
}

function CloudGateway(c: Ctx) {
    const { E, W, H } = c;
    const front = c.ports.filter((p) => p.face === 'front');
    const lan = front.filter((p) => p.kind === 'rj45').slice(0, 8);
    const wan = front.filter((p) => p.kind === 'rj45').slice(8);
    const fiber = front.filter((p) => p.kind !== 'rj45');

    return (
        <>
            <Body c={c} />
            <Screen x={E + 7} y={H / 2 - 9} w={30} h={18} lines={3} />
            <g>
                <rect x={E + 46} y={6} width={150} height={H - 12} rx={2} style={{ fill: C.silver }} opacity={0.75} />
                <rect x={E + 46} y={6} width={150} height={H - 12} rx={2} fill="url(#rh-metal)" />
                <Vents x={E + 52} y={10} w={110} h={H - 20} pattern="rh-perf" />
                <rect x={E + 170} y={H / 2 - 6} width={20} height={12} rx={1.5} fill="#000" fillOpacity={0.25} />
            </g>
            <Ports c={c} ports={lan} x={E + 210} y={4} w={W - E - 210 - 96} h={H - 8} rows={2} />
            <Ports c={c} ports={wan} x={W - E - 92} y={4} w={18} h={H - 8} rows={1} />
            <Ports c={c} ports={fiber} x={W - E - 66} y={4} w={22} h={H - 8} rows={2} />
            <rect
                x={E + 3}
                y={H - 3}
                width={W - 2 * E - 6}
                height={0.8}
                rx={0.4}
                style={{ fill: C.glow }}
                opacity={0.35}
            />
        </>
    );
}

function CloudRecorder(c: Ctx) {
    const { E, W, H } = c;
    const front = c.ports.filter((p) => p.face === 'front');
    const bays = 4;
    const bayW = 62;

    return (
        <>
            <Body c={c} />
            <Screen x={E + 7} y={H / 2 - 9} w={30} h={18} lines={3} />
            {Array.from({ length: bays }, (_, i) => {
                const x = E + 48 + i * (bayW + 4);
                return (
                    <g key={i}>
                        <rect
                            x={x}
                            y={6}
                            width={bayW}
                            height={H - 12}
                            rx={2}
                            style={{ fill: C.silver }}
                            opacity={0.7}
                        />
                        <rect x={x} y={6} width={bayW} height={H - 12} rx={2} fill="url(#rh-metal)" />
                        <Vents x={x + 4} y={10} w={bayW - 18} h={H - 20} pattern="rh-perf" />
                        <rect
                            x={x + bayW - 10}
                            y={H / 2 - 7}
                            width={5}
                            height={14}
                            rx={1.5}
                            fill="#000"
                            fillOpacity={0.3}
                        />
                        <Led x={x + bayW - 7.5} y={10} />
                    </g>
                );
            })}
            <Ports c={c} ports={front} x={W - E - 80} y={4} w={66} h={H - 8} rows={1} />
            <rect
                x={E + 3}
                y={H - 3}
                width={W - 2 * E - 6}
                height={0.8}
                rx={0.4}
                style={{ fill: C.glow }}
                opacity={0.35}
            />
        </>
    );
}

function Switch(c: Ctx) {
    const { E, W, H } = c;
    const front = c.ports.filter((p) => p.face === 'front');
    const copper = front.filter((p) => p.kind === 'rj45');
    const fast = front.filter((p) => p.kind === 'qsfp');
    const fiber = front.filter((p) => p.kind !== 'rj45' && p.kind !== 'qsfp' && p.kind !== 'console');
    const rows = c.units > 1 && Math.max(copper.length, fiber.length) > 48 ? 4 : 2;
    const main = copper.length > 0 ? copper : fiber;
    const uplinks = copper.length > 0 ? fiber : fast;
    const tail = copper.length > 0 ? fast : [];
    const upW = uplinks.length > 0 ? Math.ceil(uplinks.length / 2) * (uplinks[0].kind === 'qsfp' ? 22 : 16) + 6 : 0;
    const left = E + 30;

    return (
        <>
            <Body c={c} />
            <Vents x={E + 5} y={6} w={12} h={H - 12} />
            <Led x={E + 22} y={H / 2 - 5} />
            <Led x={E + 22} y={H / 2} color={C.glow} />
            <Led x={E + 22} y={H / 2 + 5} on={false} />
            <Ports
                c={c}
                ports={main}
                x={left}
                y={4}
                w={W - E - 8 - upW - left}
                h={H - 8}
                rows={main.length > 12 ? rows : 1}
                group={main.length > 24 ? 12 : 6}
                spread
            />
            <Ports
                c={c}
                ports={[...uplinks, ...tail]}
                x={W - E - 4 - upW}
                y={4}
                w={upW}
                h={H - 8}
                rows={uplinks.length > 1 ? 2 : 1}
            />
            <rect
                x={E + 2}
                y={H - 2.2}
                width={W - 2 * E - 4}
                height={0.6}
                style={{ fill: C.glow }}
                opacity={c.m === materials.device ? 0 : 0.25}
            />
        </>
    );
}

function Firewall(c: Ctx) {
    const { E, W, H } = c;
    const front = c.ports.filter((p) => p.face === 'front');
    const left = E + 46;

    return (
        <>
            <Body c={c} />
            <Screen x={E + 6} y={H / 2 - 6} w={30} h={12} />
            <Ports
                c={c}
                ports={front}
                x={left}
                y={4}
                w={Math.min(W - E - 70 - left, front.length * 15 + 20)}
                h={H - 8}
                rows={front.length > 12 ? 2 : 1}
                group={6}
            />
            <Vents x={W - E - 64} y={6} w={56} h={H - 12} />
            <Led x={E + 40} y={H / 2} />
        </>
    );
}

function PatchPanel(c: Ctx) {
    const { E, W, H, units } = c;
    const front = c.ports.filter((p) => p.face === 'front');
    const perRow = Math.max(12, Math.ceil(front.length / units / 1) > 24 ? 48 : 24);
    const rows = Math.max(1, Math.ceil(front.length / perRow));
    const rowH = H / rows;
    const fiber = front.some((p) => p.kind === 'lc');

    return (
        <>
            <Body c={c} />
            {Array.from({ length: rows }, (_, r) => {
                const slice = front.slice(r * perRow, (r + 1) * perRow);
                const y = r * rowH;
                return (
                    <g key={r}>
                        <rect
                            x={E + 22}
                            y={y + rowH - 10}
                            width={W - 2 * E - 44}
                            height={5}
                            rx={0.6}
                            style={{ fill: C.label }}
                            opacity={0.85}
                        />
                        <Ports
                            c={c}
                            ports={slice}
                            x={E + 22}
                            y={y + 5}
                            w={W - 2 * E - 44}
                            h={rowH - 17}
                            rows={1}
                            group={fiber ? 6 : 6}
                            numbers
                            spread
                        />
                    </g>
                );
            })}
        </>
    );
}

function BrushPanel(c: Ctx) {
    const { E, W, H } = c;
    const slotY = H / 2 - 6;

    return (
        <>
            <Body c={c} />
            <rect x={E + 14} y={slotY} width={W - 2 * E - 28} height={12} rx={6} style={{ fill: C.port }} />
            <rect x={E + 18} y={slotY + 0.6} width={W - 2 * E - 36} height={5.2} fill="url(#rh-bristle)" />
            <rect x={E + 18} y={slotY + 6.2} width={W - 2 * E - 36} height={5.2} fill="url(#rh-bristle)" />
            <rect
                x={E + 14}
                y={slotY}
                width={W - 2 * E - 28}
                height={12}
                rx={6}
                fill="none"
                stroke="#fff"
                strokeOpacity={0.08}
            />
        </>
    );
}

function RingPanel(c: Ctx) {
    const { E, W, H } = c;
    const rings = W > 300 ? 5 : 3;
    const span = W - 2 * E - 40;

    return (
        <>
            <Body c={c} />
            {Array.from({ length: rings }, (_, i) => {
                const x = E + 20 + (span / (rings - 1)) * i - 14;
                return (
                    <g key={i}>
                        <rect x={x - 2} y={4} width={32} height={H - 8} rx={4} fill="#000" fillOpacity={0.25} />
                        <rect
                            x={x}
                            y={6}
                            width={28}
                            height={H - 12}
                            rx={8}
                            fill="none"
                            style={{ stroke: C.silver }}
                            strokeWidth={3}
                            opacity={0.6}
                        />
                    </g>
                );
            })}
        </>
    );
}

function BlankPanel(c: Ctx & { vented?: boolean }) {
    const { E, W, H } = c;

    return (
        <>
            <Body c={c} />
            {c.vented ? (
                <Vents x={E + 20} y={8} w={W - 2 * E - 40} h={H - 16} pattern="rh-perf" />
            ) : (
                <>
                    <rect x={E + 10} y={H / 2 - 4} width={W - 2 * E - 20} height={1} fill="#fff" fillOpacity={0.06} />
                    <rect x={E + 10} y={H / 2 + 3} width={W - 2 * E - 20} height={1} fill="#000" fillOpacity={0.2} />
                </>
            )}
        </>
    );
}

/** A server behind a black bezel with a fine mesh and a plain badge, a control panel on each ear. */
function MeshServer(c: Ctx) {
    const { E, W, H, units } = c;
    const inner = { x: E + 3, y: 3, w: W - 2 * E - 6, h: H - 6 };

    return (
        <>
            <Body c={c} fill={C.black} />
            <rect x={inner.x} y={inner.y} width={inner.w} height={inner.h} rx={2} style={{ fill: C.black }} />
            <rect x={inner.x} y={inner.y} width={inner.w} height={inner.h} rx={2} fill="url(#rh-hex)" />
            <rect
                x={inner.x}
                y={inner.y}
                width={inner.w}
                height={inner.h}
                rx={2}
                fill="none"
                style={{ stroke: C.silver }}
                strokeOpacity={0.55}
                strokeWidth={0.8}
            />
            <rect
                x={inner.x + 6}
                y={H / 2 - 0.6}
                width={inner.w - 12}
                height={1.2}
                style={{ fill: C.silver }}
                opacity={0.18}
            />
            <rect
                x={W / 2 - 34}
                y={H / 2 - Math.min(7, H * 0.16)}
                width={68}
                height={Math.min(14, H * 0.32)}
                rx={Math.min(7, H * 0.16)}
                style={{ fill: C.silver }}
            />
            <rect
                x={W / 2 - 34}
                y={H / 2 - Math.min(7, H * 0.16)}
                width={68}
                height={Math.min(14, H * 0.32)}
                rx={Math.min(7, H * 0.16)}
                fill="url(#rh-metal)"
            />
            <circle cx={W - E - 14} cy={H / 2} r={3.4} style={{ fill: C.silver }} />
            <rect x={W - E - 14.5} y={H / 2 - 2} width={1} height={4} fill="#000" fillOpacity={0.6} />
            <Ears {...c} tone={C.black} />
            {units > 1 ? (
                <Screen x={2.5} y={8} w={E - 5} h={22} lines={2} />
            ) : (
                <Led x={E / 2} y={H - 7} color={C.glow} r={1.6} />
            )}
            <Led x={E / 2} y={units > 1 ? 36 : 7} />
            <circle
                cx={W - E / 2}
                cy={units > 1 ? 14 : 8}
                r={2.6}
                fill="none"
                style={{ stroke: C.led }}
                strokeWidth={0.8}
            />
            <rect x={W - E / 2 - 2.4} y={H - 9} width={4.8} height={2.6} rx={0.4} style={{ fill: C.port }} />
        </>
    );
}

/** A server behind a light steel bezel with horizontal slats and an angled pull tab. */
function SlatServer(c: Ctx) {
    const { E, W, H, units } = c;
    const slats = Math.max(3, Math.floor((H - 10) / 4.6));
    const left = E + 46;
    const right = W - E - 74;

    return (
        <>
            <Body c={c} fill={C.silver} />
            <rect x={E + 4} y={4} width={36} height={H - 8} rx={2} style={{ fill: C.graphite }} opacity={0.85} />
            <rect x={E + 10} y={H / 2 - 3} width={24} height={6} rx={1} style={{ fill: C.silver }} opacity={0.5} />
            {Array.from({ length: slats }, (_, i) => (
                <rect
                    key={i}
                    x={left}
                    y={5 + i * ((H - 10) / slats) + 0.8}
                    width={right - left}
                    height={2.2}
                    rx={1.1}
                    fill="#000"
                    fillOpacity={0.3}
                />
            ))}
            <path
                d={`M${right + 6} 3 L${W - E - 4} 3 L${W - E - 4} ${H - 3} L${right + 18} ${H - 3} Z`}
                style={{ fill: C.graphite }}
            />
            <path
                d={`M${right + 6} 3 L${W - E - 4} 3 L${W - E - 4} ${H - 3} L${right + 18} ${H - 3} Z`}
                fill="url(#rh-sheen)"
            />
            <rect x={W - E - 30} y={H / 2 - 7} width={16} height={14} rx={2} fill="#000" fillOpacity={0.35} />
            <Ears {...c} tone={C.graphite} />
            <rect x={2.5} y={4} width={E - 5} height={H - 8} rx={1.5} fill="#000" fillOpacity={0.25} />
            <rect x={W - E + 2.5} y={4} width={E - 5} height={H - 8} rx={1.5} fill="#000" fillOpacity={0.25} />
            <Led x={E / 2} y={units > 1 ? 12 : 9} r={1.3} />
            <Led x={E / 2} y={units > 1 ? 18 : 14} r={1.1} color={C.glow} on={false} />
            <circle
                cx={W - E / 2}
                cy={units > 1 ? 12 : 9}
                r={2.4}
                fill="none"
                style={{ stroke: C.led }}
                strokeWidth={0.8}
            />
            <rect
                x={W - E / 2 - 1.6}
                y={units > 1 ? 18 : 14}
                width={3.2}
                height={3.2}
                rx={0.6}
                style={{ fill: C.glow }}
                opacity={0.8}
            />
        </>
    );
}

/** A server or storage box with its drive bays showing: 2.5-inch bays standing up, or 3.5-inch ones on their side. */
function BayServer(c: Ctx & { small?: number }) {
    const { E, W, H, units, m } = c;
    const left = E + 30;
    const right = W - E - 26;
    const span = right - left;

    const bays: { x: number; y: number; w: number; h: number }[] = [];
    if (c.small) {
        const n = W > 300 ? c.small : Math.ceil(c.small / 2);
        const bw = Math.min(18.5, (span - (n - 1) * 1.4) / n);
        for (let i = 0; i < n; i++) bays.push({ x: left + i * (bw + 1.4), y: 3.5, w: bw, h: H - 7 });
    } else {
        const rows = Math.max(1, Math.round((H - 8) / 28));
        const cols = W > 300 ? 4 : 2;
        const bw = (span - (cols - 1) * 2) / cols;
        const bh = (H - 6 - (rows - 1) * 2) / rows;
        for (let r = 0; r < rows; r++)
            for (let i = 0; i < cols; i++) bays.push({ x: left + i * (bw + 2), y: 3 + r * (bh + 2), w: bw, h: bh });
    }

    return (
        <>
            <Body c={c} />
            <Vents x={E + 5} y={5} w={18} h={H - 10} pattern="rh-perf" />
            {bays.map((b, i) => (
                <g key={i}>
                    <rect
                        x={b.x}
                        y={b.y}
                        width={b.w}
                        height={b.h}
                        rx={0.8}
                        style={{ fill: m === materials.device ? C.edge : C.graphite }}
                    />
                    {c.small ? (
                        <>
                            <Vents x={b.x + 2} y={b.y + 3} w={b.w - 4} h={b.h * 0.55} pattern="rh-perf" />
                            <rect
                                x={b.x + 1.5}
                                y={b.y + b.h - 8}
                                width={b.w - 3}
                                height={5}
                                rx={1}
                                style={{ fill: C.silver }}
                                opacity={0.85}
                            />
                            <Led x={b.x + 3} y={b.y + b.h * 0.65} r={0.7} />
                            <Led x={b.x + b.w - 3} y={b.y + b.h * 0.65} r={0.7} on={false} />
                        </>
                    ) : (
                        <>
                            <Vents x={b.x + 2.5} y={b.y + 2.5} w={b.w * 0.68} h={b.h - 5} pattern="rh-perf" />
                            <rect
                                x={b.x + b.w * 0.74}
                                y={b.y + 2.5}
                                width={b.w * 0.22}
                                height={b.h - 5}
                                rx={1}
                                style={{ fill: C.silver }}
                                opacity={0.85}
                            />
                            <Led x={b.x + b.w * 0.71} y={b.y + 3.5} r={0.7} />
                        </>
                    )}
                </g>
            ))}
            <circle
                cx={right + 13}
                cy={units > 1 ? 10 : H / 2 - 6}
                r={2.6}
                fill="none"
                style={{ stroke: C.led }}
                strokeWidth={0.8}
            />
            <rect x={right + 9} y={units > 1 ? 18 : H / 2} width={8} height={3.6} rx={0.6} style={{ fill: C.port }} />
        </>
    );
}

function Ups(c: Ctx) {
    const { E, W, H, units } = c;
    const sh = Math.min(H - 14, 20);

    return (
        <>
            <Body c={c} />
            {units > 1 && (
                <rect
                    x={E + 4}
                    y={4}
                    width={W - 2 * E - 8}
                    height={H - 8}
                    rx={2}
                    fill="none"
                    stroke="#fff"
                    strokeOpacity={0.07}
                />
            )}
            <Screen x={E + 10} y={H / 2 - sh / 2} w={40} h={sh} lines={3} />
            {[0, 1, 2].map((i) => (
                <circle
                    key={i}
                    cx={E + 60 + i * 8}
                    cy={H / 2}
                    r={2.4}
                    style={{ fill: C.graphite }}
                    stroke="#000"
                    strokeOpacity={0.4}
                    strokeWidth={0.4}
                />
            ))}
            <Led x={E + 60} y={H / 2 - 6} />
            <Vents x={E + 92} y={6} w={W - 2 * E - 104} h={H - 12} />
        </>
    );
}

function Pdu(c: Ctx) {
    const { E, W, H } = c;
    const outlets = c.ports.filter((p) => p.face === (c.side === 'rear' ? 'rear' : 'front') && p.kind === 'power-out');

    return (
        <>
            <Body c={c} />
            <rect x={E + 6} y={H / 2 - 6} width={20} height={12} rx={1.5} style={{ fill: C.screen }} />
            {[0, 1, 2].map((i) => (
                <rect
                    key={i}
                    x={E + 9 + i * 5}
                    y={H / 2 - 3}
                    width={3.4}
                    height={6}
                    rx={0.4}
                    style={{ fill: C.warn }}
                    opacity={0.8}
                />
            ))}
            <rect x={E + 32} y={H / 2 - 5} width={10} height={10} rx={1} fill="#000" fillOpacity={0.4} />
            <rect x={E + 34} y={H / 2 - 3} width={6} height={4} rx={0.6} style={{ fill: C.silver }} />
            <Ports c={c} ports={outlets} x={E + 52} y={5} w={W - 2 * E - 62} h={H - 10} rows={1} spread />
        </>
    );
}

function Console(c: Ctx) {
    const { E, W, H } = c;

    return (
        <>
            <Body c={c} />
            <rect x={E + 40} y={H / 2 - 4} width={W - 2 * E - 80} height={8} rx={4} fill="#000" fillOpacity={0.3} />
            <rect x={E + 42} y={H / 2 - 2.6} width={W - 2 * E - 84} height={5.2} rx={2.6} style={{ fill: C.silver }} />
            <rect x={E + 42} y={H / 2 - 2.6} width={W - 2 * E - 84} height={5.2} rx={2.6} fill="url(#rh-metal)" />
            <Led x={E + 12} y={H / 2} />
            <Led x={E + 18} y={H / 2} color={C.glow} />
        </>
    );
}

function Shelf(c: Ctx & { boxes: number }) {
    const { E, W, H } = c;
    const span = W - 2 * E - 24;
    const bw = c.boxes > 0 ? Math.min(110, (span - (c.boxes - 1) * 8) / c.boxes) : 0;

    return (
        <>
            <rect x={E - 0.5} y={H - 5} width={W - 2 * E + 1} height={4.5} rx={1} style={{ fill: c.m.body }} />
            <rect x={E - 0.5} y={H - 5} width={W - 2 * E + 1} height={4.5} rx={1} fill="url(#rh-sheen)" />
            <rect x={E + 2} y={H - 6} width={W - 2 * E - 4} height={1} fill="#000" fillOpacity={0.25} />
            {Array.from({ length: c.boxes }, (_, i) => {
                const x = E + 12 + i * (bw + 8);
                const h = Math.min(H - 10, 36);
                return (
                    <g key={i}>
                        <rect
                            x={x}
                            y={H - 5 - h}
                            width={bw}
                            height={h}
                            rx={3}
                            style={{ fill: c.m === materials.device ? C.device : C.graphite }}
                        />
                        <rect x={x} y={H - 5 - h} width={bw} height={h} rx={3} fill="url(#rh-sheen)" />
                        <Led x={x + 6} y={H - 5 - h / 2} color={C.glow} />
                        <rect
                            x={x + bw - 22}
                            y={H - 5 - h / 2 - 1.5}
                            width={7}
                            height={3}
                            rx={0.5}
                            style={{ fill: C.port }}
                        />
                        <rect
                            x={x + bw - 13}
                            y={H - 5 - h / 2 - 1.5}
                            width={7}
                            height={3}
                            rx={0.5}
                            style={{ fill: C.port }}
                        />
                    </g>
                );
            })}
        </>
    );
}

function Generic(c: Ctx) {
    const { E, W, H } = c;
    const front = c.ports.filter((p) => p.face === 'front');

    return (
        <>
            <Body c={c} />
            <Vents x={E + 8} y={6} w={Math.min(120, W * 0.25)} h={H - 12} />
            <Ports c={c} ports={front} x={W / 2} y={4} w={W / 2 - E - 16} h={H - 8} rows={front.length > 8 ? 2 : 1} />
            <Led x={W - E - 8} y={H / 2} />
        </>
    );
}

/* Rears */

function Rear(c: Ctx) {
    const { E, W, H, units } = c;
    if (c.plate === 'pdu-1u' && c.ports.some((p) => p.face === 'rear' && p.kind === 'power-out'))
        return <Front {...c} side="rear" />;

    const rear = c.ports.filter((p) => p.face === 'rear');
    const psus = rear.filter((p) => p.kind === 'power-in');
    const outlets = rear.filter((p) => p.kind === 'power-out');
    const rest = rear.filter((p) => p.kind !== 'power-in' && p.kind !== 'power-out');
    const psuW = W > 300 ? 54 : 38;
    const psuX = W - E - 4 - psus.length * (psuW + 3);
    const restW = Math.min(psuX - E - 60, Math.max(40, rest.length * 16));
    const big = ['server', 'storage'].includes(c.kind);

    return (
        <>
            <Body c={c} fill={c.m === materials.device ? C.edge : C.graphite} />
            {big && units > 1 && (
                <g>
                    {Array.from({ length: 3 }, (_, i) => (
                        <rect
                            key={i}
                            x={E + 8 + i * 13}
                            y={5}
                            width={10}
                            height={H - 10}
                            rx={1}
                            fill="#000"
                            fillOpacity={0.22}
                        />
                    ))}
                </g>
            )}
            <Vents
                x={E + (big && units > 1 ? 50 : 8)}
                y={6}
                w={Math.max(0, psuX - E - restW - (big && units > 1 ? 66 : 24))}
                h={H - 12}
            />
            <Ports c={c} ports={rest} x={psuX - restW - 8} y={4} w={restW} h={H - 8} rows={rest.length > 8 ? 2 : 1} />
            {outlets.length > 0 && (
                <Ports
                    c={c}
                    ports={outlets}
                    x={E + 60}
                    y={5}
                    w={Math.min(psuX - E - restW - 80, outlets.length * 18)}
                    h={H - 10}
                    rows={1}
                />
            )}
            {psus.map((p, i) => {
                const x = psuX + i * (psuW + 3);
                const h = Math.min(H - 6, 40);
                const y = H - 3 - h;
                return (
                    <g key={p.name}>
                        <rect x={x} y={y} width={psuW} height={h} rx={1.5} style={{ fill: C.black }} />
                        <rect x={x} y={y} width={psuW} height={h} rx={1.5} fill="url(#rh-sheen)" />
                        <circle
                            cx={x + psuW * 0.3}
                            cy={y + h / 2}
                            r={Math.min(h / 2 - 3, psuW * 0.22)}
                            fill="url(#rh-perf)"
                            stroke="#000"
                            strokeOpacity={0.4}
                            strokeWidth={0.5}
                        />
                        <rect
                            x={x + psuW - 6}
                            y={y + 3}
                            width={3}
                            height={h - 6}
                            rx={1.5}
                            style={{ fill: C.silver }}
                            opacity={0.7}
                        />
                        <Port c={c} port={p} x={x + psuW * 0.55} y={y + h / 2 - 4.5} w={12} h={9} />
                        <Led x={x + psuW * 0.55 + 6} y={y + 3} r={0.8} on={Boolean(p.cable)} />
                    </g>
                );
            })}
            <Ears {...c} tone={c.m === materials.device ? C.edge : C.graphite} />
        </>
    );
}

/* Ports */

const sizes: Record<string, { w: number; h: number }> = {
    rj45: { w: 11.4, h: 9.6 },
    console: { w: 11.4, h: 9.6 },
    sfp: { w: 13.4, h: 8.8 },
    'sfp-plus': { w: 13.4, h: 8.8 },
    sfp28: { w: 13.4, h: 8.8 },
    qsfp: { w: 18.4, h: 8.6 },
    lc: { w: 12.6, h: 7.4 },
    'power-in': { w: 12, h: 9 },
    'power-out': { w: 12, h: 9 },
    usb: { w: 12, h: 4.6 },
    hdmi: { w: 14, h: 4.8 },
    other: { w: 10, h: 8 },
};

/**
 * Lays ports out in a box: rows filled top then bottom per column (1 over 2, like a switch), or one
 * row left to right; with a wider gap every group ports. Shrinks them to fit when the box is small.
 */
function Ports({
    c,
    ports,
    x,
    y,
    w,
    h,
    rows,
    group = 0,
    numbers,
    spread,
}: {
    c: Ctx;
    ports: PortView[];
    x: number;
    y: number;
    w: number;
    h: number;
    rows: number;
    group?: number;
    numbers?: boolean;
    spread?: boolean;
}) {
    if (ports.length === 0 || w <= 0) return null;
    rows = Math.max(1, Math.min(rows, ports.length));
    const cols = Math.ceil(ports.length / rows);
    const size = sizes[ports[0].kind] ?? sizes.other;
    const gap = 1.6;
    const groupGap = 5;
    const groups = group > 0 ? Math.ceil(cols / group) - 1 : 0;
    const natural = cols * size.w + (cols - 1) * gap + groups * groupGap;
    const fit = Math.min(1, w / natural, (h - (rows - 1) * 2) / rows / size.h);
    const pw = size.w * fit;
    const ph = size.h * fit;
    let pitch = pw + gap * fit;
    let extra = groupGap * fit;
    if (spread && cols > 1) {
        extra = groupGap * fit * 1.6;
        const room = w - cols * pw - groups * extra;
        pitch = pw + Math.max(gap * fit, Math.min(room / (cols - 1), pw * 0.45));
    }
    const used = (cols - 1) * pitch + pw + groups * extra;
    const startX = spread ? x + (w - used) / 2 : x;
    const rowPitch = ph + 2 * fit;
    const startY = y + (h - (rows * ph + (rows - 1) * 2 * fit)) / 2;

    return (
        <g>
            {ports.map((port, i) => {
                const col = rows > 1 ? Math.floor(i / rows) : i;
                const row = rows > 1 ? i % rows : 0;
                const px = startX + col * pitch + (group > 0 ? Math.floor(col / group) * extra : 0);
                const py = startY + row * rowPitch;
                return (
                    <g key={port.name}>
                        <Port c={c} port={port} x={px} y={py} w={pw} h={ph} flip={rows > 1 && row % 2 === 1} />
                        {numbers && c.scale * 4.2 >= 5.5 && (
                            <text
                                x={px + pw / 2}
                                y={py - 1.2}
                                fontSize={3.6}
                                textAnchor="middle"
                                style={{ fill: c.m.light ? '#334155' : '#cbd5e1' }}
                                opacity={0.8}
                            >
                                {port.name}
                            </text>
                        )}
                    </g>
                );
            })}
        </g>
    );
}

function Port({
    c,
    port,
    x,
    y,
    w,
    h,
    flip,
}: {
    c: Ctx;
    port: PortView;
    x: number;
    y: number;
    w: number;
    h: number;
    flip?: boolean;
}) {
    const color = port.cable ? cableColor(port.cable) : null;
    const planned = port.cable?.planned;
    const selected = c.selectedPort === port.name;
    const label = `${port.name}, ${portKindLabels[port.kind] ?? port.kind}${port.cable ? ', cabled' : ', free'}`;
    const metal = ['sfp', 'sfp-plus', 'sfp28', 'qsfp'].includes(port.kind);

    return (
        <g
            data-port={port.name}
            data-selected={selected || undefined}
            className={c.onPort ? 'cursor-pointer' : undefined}
            role={c.onPort ? 'button' : undefined}
            aria-label={c.onPort ? label : undefined}
            onClick={
                c.onPort
                    ? (event) => {
                          event.stopPropagation();
                          c.onPort!(port);
                      }
                    : undefined
            }
            onPointerDown={c.onPort ? (event) => event.stopPropagation() : undefined}
        >
            <title>{label}</title>
            {metal && <rect x={x - 0.5} y={y - 0.5} width={w + 1} height={h + 1} rx={0.8} style={{ fill: C.silver }} />}
            {port.kind === 'lc' ? (
                <>
                    <rect x={x} y={y} width={w} height={h} rx={0.8} style={{ fill: '#6b8fb5' }} opacity={0.85} />
                    <rect
                        x={x + w * 0.12}
                        y={y + h * 0.22}
                        width={w * 0.3}
                        height={h * 0.56}
                        rx={0.5}
                        style={{ fill: C.port }}
                    />
                    <rect
                        x={x + w * 0.58}
                        y={y + h * 0.22}
                        width={w * 0.3}
                        height={h * 0.56}
                        rx={0.5}
                        style={{ fill: C.port }}
                    />
                </>
            ) : (
                <rect
                    x={x}
                    y={y}
                    width={w}
                    height={h}
                    rx={port.kind.startsWith('power') ? 2 : 0.7}
                    style={{ fill: port.kind === 'console' ? '#1e3a5f' : C.port }}
                />
            )}
            {port.kind === 'rj45' && !color && (
                <rect
                    x={x + w * 0.32}
                    y={flip ? y + 0.4 : y + h - h * 0.24}
                    width={w * 0.36}
                    height={h * 0.2}
                    fill="#fff"
                    fillOpacity={0.12}
                />
            )}
            {port.kind === 'power-out' && !color && (
                <>
                    <rect
                        x={x + w * 0.2}
                        y={y + h * 0.3}
                        width={w * 0.12}
                        height={h * 0.3}
                        fill="#fff"
                        fillOpacity={0.25}
                    />
                    <rect
                        x={x + w * 0.68}
                        y={y + h * 0.3}
                        width={w * 0.12}
                        height={h * 0.3}
                        fill="#fff"
                        fillOpacity={0.25}
                    />
                    <rect
                        x={x + w * 0.44}
                        y={y + h * 0.62}
                        width={w * 0.12}
                        height={h * 0.22}
                        fill="#fff"
                        fillOpacity={0.25}
                    />
                </>
            )}
            {port.kind === 'rj45' && (
                <>
                    <rect
                        x={x + 0.5}
                        y={flip ? y + h - 1.4 : y + 0.5}
                        width={w * 0.2}
                        height={0.9}
                        style={{ fill: color && !planned ? C.led : '#2a2f36' }}
                    />
                    <rect
                        x={x + w - 0.5 - w * 0.2}
                        y={flip ? y + h - 1.4 : y + 0.5}
                        width={w * 0.2}
                        height={0.9}
                        style={{ fill: color && !planned ? (port.poe ? C.warn : C.led) : '#2a2f36' }}
                    />
                </>
            )}
            {color &&
                (planned ? (
                    <rect
                        x={x + 0.8}
                        y={y + 0.8}
                        width={w - 1.6}
                        height={h - 1.6}
                        rx={1}
                        fill="none"
                        stroke={color}
                        strokeWidth={0.9}
                        strokeDasharray="1.6 1"
                    />
                ) : (
                    <>
                        <rect x={x + 0.9} y={y + 0.9} width={w - 1.8} height={h - 1.8} rx={1.2} fill={color} />
                        <rect x={x + 0.9} y={y + 0.9} width={w - 1.8} height={h - 1.8} rx={1.2} fill="url(#rh-sheen)" />
                        <circle cx={x + w / 2} cy={y + h / 2} r={Math.min(w, h) * 0.2} fill="#000" fillOpacity={0.35} />
                    </>
                ))}
            <rect
                data-ring
                x={x - 0.8}
                y={y - 0.8}
                width={w + 1.6}
                height={h + 1.6}
                rx={1.2}
                fill="transparent"
                stroke="transparent"
                strokeWidth={1}
            />
        </g>
    );
}
