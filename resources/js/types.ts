export interface AuthUser {
    id: number;
    name: string;
    email: string;
}

export interface Site {
    id: number;
    name: string;
    location: string | null;
    notes: string | null;
}

export interface NavItem {
    label: string;
    href: string;
    icon: string;
}

export interface SharedProps {
    [key: string]: unknown;
    /** The title the theme gives the app. */
    name: string;
    auth: { user: AuthUser | null };
    status: string | null;
    sites?: Site[];
    current_site?: number;
    module_navigation?: NavItem[];
}

export type Width = '19' | '10';
export type Face = 'front' | 'rear';

export interface Rack {
    id: number;
    site_id: number;
    name: string;
    units: number;
    width: Width;
    depth_mm: number | null;
    planned: boolean;
    notes: string | null;
}

export interface Device {
    id: number;
    site_id: number;
    rack_id: number | null;
    name: string;
    kind: string;
    make: string | null;
    model: string | null;
    /** The lowest unit the device takes, counted from 1 at the bottom, or null off the rails. */
    position: number | null;
    height: number;
    face: Face;
    full_depth: boolean;
    power_watts: number | null;
    ports: number;
    /** The faceplate it's drawn with, a key from the catalog, or null to draw it by kind. */
    faceplate: string | null;
    address: string | null;
    planned: boolean;
    notes: string | null;
}

export interface Cable {
    id: number;
    site_id: number;
    from_device_id: number;
    from_port: string | null;
    to_device_id: number;
    to_port: string | null;
    kind: string;
    color: string | null;
    length_cm: number | null;
    label: string | null;
    planned: boolean;
}

export interface Port {
    id: number;
    device_id: number;
    name: string;
    kind: string;
    face: Face;
    speed: string | null;
    poe: boolean;
    position: number;
    notes: string | null;
}

export interface PortSpec {
    name: string;
    kind: string;
    face: Face;
    speed: string | null;
    poe: boolean;
}

export interface Faceplate {
    key: string;
    label: string;
    group: string;
    kind: string;
    height: number;
    full_depth: boolean;
    ports: PortSpec[];
}

export type ServiceStatus = 'up' | 'down' | 'unknown';

export interface Service {
    id: number;
    name: string;
    group_name: string;
    url: string | null;
    icon: string | null;
    description: string | null;
    device_id: number | null;
    position: number;
    check_enabled: boolean;
    status: ServiceStatus;
    status_code: number | null;
    latency_ms: number | null;
    checked_at: string | null;
}

export interface LabOptions {
    widths: Width[];
    kinds: string[];
    faces: Face[];
    cable_kinds: string[];
    port_kinds: string[];
    faceplates: Faceplate[];
}

export interface ModuleField {
    key: string;
    label: string;
    help: string;
    placeholder: string;
    secret: boolean;
    required: boolean;
    kind: 'text' | 'url' | 'number' | 'boolean' | 'textarea' | '';
}

export interface ModuleStatus {
    id: string;
    name: string;
    description: string;
    icon: string;
    enabled: boolean;
    fields: ModuleField[];
    values: Record<string, string>;
    saved: Record<string, boolean>;
    /** The module's own page, if it has one. */
    href?: string;
}

export interface AuditEvent {
    id: number;
    user_id: number | null;
    user_name: string;
    via: string;
    action: string;
    subject: string;
    details: string | null;
    created_at: string;
}

/** Something a module wants on Home: an offline node, a firing alert. */
/** What a module knows about one service, such as the pods that serve it. */
export interface Fact {
    module: string;
    level: 'ok' | 'warning' | 'critical';
    text: string;
    href?: string;
    device_ids?: number[];
}

export interface Notice {
    module: string;
    level: 'critical' | 'warning' | 'info';
    title: string;
    detail?: string;
    href?: string;
}
