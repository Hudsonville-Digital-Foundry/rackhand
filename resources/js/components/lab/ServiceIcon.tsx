import { useState } from 'react';

import { cn } from '@/lib/utils';

/**
 * A service's icon: an image address as is, a file name such as grafana.png from the
 * dashboard-icons set Homepage uses, a Material Design icon such as mdi-server (drawn in the
 * theme's colour, as Homepage does), or the first letter of its name.
 */
export default function ServiceIcon({
    icon,
    name,
    className,
}: {
    icon: string | null;
    name: string;
    className?: string;
}) {
    const [failed, setFailed] = useState(false);
    const src = iconSource(icon);
    const mdi = icon ? /^mdi-([a-z0-9-]+)$/i.exec(icon) : null;

    if (mdi) {
        const url = `url(https://cdn.jsdelivr.net/npm/@mdi/svg@7/svg/${mdi[1].toLowerCase()}.svg)`;
        return (
            <span
                aria-hidden
                style={{ maskImage: url, WebkitMaskImage: url }}
                className={cn(
                    'size-8 shrink-0 bg-primary [mask-position:center] [mask-repeat:no-repeat] [mask-size:contain]',
                    className,
                )}
            />
        );
    }

    if (src && !failed) {
        return (
            <img
                src={src}
                alt=""
                loading="lazy"
                referrerPolicy="no-referrer"
                onError={() => setFailed(true)}
                className={cn('size-8 shrink-0 object-contain', className)}
            />
        );
    }

    return (
        <span
            aria-hidden
            className={cn(
                'flex size-8 shrink-0 items-center justify-center rounded-md bg-primary/10 text-sm font-semibold text-primary',
                className,
            )}
        >
            {name.charAt(0).toUpperCase()}
        </span>
    );
}

function iconSource(icon: string | null): string | null {
    if (!icon) return null;
    if (/^https?:\/\//.test(icon) || icon.startsWith('/')) return icon;
    const file = /^[a-z0-9-]+\.(png|svg|webp)$/i.exec(icon);
    if (file)
        return `https://cdn.jsdelivr.net/gh/homarr-labs/dashboard-icons/${file[1].toLowerCase()}/${icon.toLowerCase()}`;

    return null;
}
