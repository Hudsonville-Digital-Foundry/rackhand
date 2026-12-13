import { useState } from 'react';

import { cn } from '@/lib/utils';

/**
 * A service's icon: an image address as is, a file name such as grafana.png from the
 * dashboard-icons set Homepage uses, or the first letter of its name.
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
