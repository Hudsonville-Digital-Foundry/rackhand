/** The Rackhand mark: a rack with three units, each with a status light, as in public/favicon.svg and brand/. */
export default function Logo({ className = 'size-6' }: { className?: string }) {
    return (
        <svg viewBox="0 0 32 32" aria-hidden="true" className={className}>
            <rect width="32" height="32" rx="7" className="fill-primary" />
            <g className="stroke-primary-foreground" fill="none" strokeWidth="2.2" strokeLinecap="round">
                <path d="M8 7v18M24 7v18" />
                <path d="M11.5 11h6M11.5 16h6M11.5 21h6" />
            </g>
            <g className="fill-primary-foreground">
                <circle cx="20.5" cy="11" r="1.4" />
                <circle cx="20.5" cy="16" r="1.4" />
                <circle cx="20.5" cy="21" r="1.4" />
            </g>
        </svg>
    );
}
