/** A device kind or cable kind as words: access-point is Access point, ups is UPS. */
export function kindLabel(kind: string): string {
    const special: Record<string, string> = {
        ups: 'UPS',
        pdu: 'PDU',
        kvm: 'KVM',
        sbc: 'Single-board computer',
        'mini-pc': 'Mini PC',
        dac: 'DAC',
        usb: 'USB',
        hdmi: 'HDMI',
    };
    if (special[kind]) return special[kind];
    const words = kind.replace(/-/g, ' ');

    return words.charAt(0).toUpperCase() + words.slice(1);
}

/** A time as "3 min ago", for when something was last checked. */
export function ago(at: string | null): string {
    if (!at) return 'never';
    const seconds = Math.max(0, Math.round((Date.now() - new Date(at).getTime()) / 1000));
    if (seconds < 60) return 'just now';
    const minutes = Math.round(seconds / 60);
    if (minutes < 60) return `${minutes} min ago`;
    const hours = Math.round(minutes / 60);
    if (hours < 24) return `${hours} h ago`;

    return new Date(at).toLocaleDateString('en-US', { month: 'short', day: 'numeric' });
}

/** A date and time as Mar 3, 4:05 PM. */
export function dateTime(at: string): string {
    return new Date(at).toLocaleString('en-US', { month: 'short', day: 'numeric', hour: 'numeric', minute: '2-digit' });
}

/** A field left blank as null, otherwise its trimmed text. */
export function blankNull(value: string): string | null {
    return value.trim() === '' ? null : value.trim();
}

/** A number field as a whole number, or null when blank. */
export function numberOrNull(value: string): number | null {
    if (value.trim() === '') return null;
    const n = Number(value);

    return Number.isFinite(n) ? Math.round(n) : null;
}

/** A unit range as U12, or U12 to U14. */
export function unitRange(position: number | null, height: number): string {
    if (position === null) return 'Not mounted';

    return height <= 1 ? `U${position}` : `U${position} to U${position + height - 1}`;
}

/** A size in bytes as GB or TB: 71.0 GB, 128 GB, 3.6 TB. */
export function bytes(n: number): string {
    if (n <= 0) return '0 GB';
    const gb = n / 1024 ** 3;
    if (gb >= 1024) return `${(gb / 1024).toFixed(1)} TB`;

    return gb >= 100 ? `${Math.round(gb)} GB` : `${gb.toFixed(1)} GB`;
}

/** How long something has been up, as 41 d, 3 h or 5 min. */
export function uptime(seconds: number): string {
    if (seconds <= 0) return '';
    const days = Math.floor(seconds / 86400);
    if (days > 0) return `${days} d`;
    const hours = Math.floor(seconds / 3600);
    if (hours > 0) return `${hours} h`;

    return `${Math.max(1, Math.floor(seconds / 60))} min`;
}
