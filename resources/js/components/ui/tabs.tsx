import { Link } from '@inertiajs/react';

import { cn } from '@/lib/utils';

export interface PageTab {
    key: string;
    label: string;
    /** A tab that's its own page links there; the others switch in place through onChange. */
    href?: string;
}

/**
 * A row of tabs under a page header. It scrolls sideways on a phone rather than wrapping, so the
 * row keeps one line however many tabs there are.
 */
export function PageTabs({
    tabs,
    value,
    onChange,
    label,
}: {
    tabs: PageTab[];
    value: string;
    onChange?: (key: string) => void;
    label: string;
}) {
    return (
        <nav aria-label={label} className="-mx-4 mb-6 overflow-x-auto border-b px-4 sm:mx-0 sm:px-0">
            <ul className="flex gap-1">
                {tabs.map((tab) => {
                    const active = tab.key === value;
                    const className = cn(
                        '-mb-px block border-b-2 px-3 py-2 text-sm whitespace-nowrap transition-colors',
                        active
                            ? 'border-primary font-medium text-foreground'
                            : 'border-transparent text-muted-foreground hover:text-foreground',
                    );

                    return (
                        <li key={tab.key}>
                            {tab.href && !active ? (
                                <Link href={tab.href} className={className}>
                                    {tab.label}
                                </Link>
                            ) : (
                                <button
                                    type="button"
                                    aria-current={active ? 'page' : undefined}
                                    className={className}
                                    onClick={() => onChange?.(tab.key)}
                                >
                                    {tab.label}
                                </button>
                            )}
                        </li>
                    );
                })}
            </ul>
        </nav>
    );
}
