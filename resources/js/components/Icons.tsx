interface IconProps {
    className?: string;
}

const baseProps = {
    viewBox: '0 0 24 24',
    fill: 'none',
    stroke: 'currentColor',
    strokeWidth: 2,
    strokeLinecap: 'round' as const,
    strokeLinejoin: 'round' as const,
    'aria-hidden': true as const,
};

export function IconDownload({ className = 'h-4 w-4 shrink-0' }: IconProps) {
    return (
        <svg {...baseProps} className={className}>
            <path d="M21 15v4a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-4" />
            <polyline points="7 10 12 15 17 10" />
            <line x1="12" x2="12" y1="15" y2="3" />
        </svg>
    );
}

export function IconTrash({ className = 'h-4 w-4 shrink-0' }: IconProps) {
    return (
        <svg {...baseProps} className={className}>
            <polyline points="3 6 5 6 21 6" />
            <path d="M19 6l-1 14a2 2 0 0 1-2 2H8a2 2 0 0 1-2-2L5 6" />
            <path d="M10 11v6" />
            <path d="M14 11v6" />
            <path d="M9 6V4a1 1 0 0 1 1-1h4a1 1 0 0 1 1 1v2" />
        </svg>
    );
}

export function IconRefresh({ className = 'h-4 w-4 shrink-0' }: IconProps) {
    return (
        <svg {...baseProps} className={className}>
            <polyline points="23 4 23 10 17 10" />
            <path d="M20.49 15a9 9 0 1 1-2.12-9.36L23 10" />
        </svg>
    );
}

export function IconEye({ className = 'h-4 w-4 shrink-0' }: IconProps) {
    return (
        <svg {...baseProps} className={className}>
            <path d="M1 12s4-8 11-8 11 8 11 8-4 8-11 8-11-8-11-8z" />
            <circle cx="12" cy="12" r="3" />
        </svg>
    );
}

export function IconClipboard({ className = 'h-4 w-4 shrink-0' }: IconProps) {
    return (
        <svg {...baseProps} className={className}>
            <rect width="8" height="4" x="8" y="2" rx="1" ry="1" />
            <path d="M16 4h2a2 2 0 0 1 2 2v14a2 2 0 0 1-2 2H6a2 2 0 0 1-2-2V6a2 2 0 0 1 2-2h2" />
        </svg>
    );
}

export function IconSearch({ className = 'h-4 w-4 shrink-0' }: IconProps) {
    return (
        <svg {...baseProps} className={className}>
            <circle cx="11" cy="11" r="8" />
            <line x1="21" x2="16.65" y1="21" y2="16.65" />
        </svg>
    );
}

export function IconPlus({ className = 'h-4 w-4 shrink-0' }: IconProps) {
    return (
        <svg {...baseProps} className={className}>
            <line x1="12" x2="12" y1="5" y2="19" />
            <line x1="5" x2="19" y1="12" y2="12" />
        </svg>
    );
}

export function IconCheck({ className = 'h-4 w-4 shrink-0' }: IconProps) {
    return (
        <svg {...baseProps} className={className}>
            <polyline points="20 6 9 17 4 12" />
        </svg>
    );
}

export function IconLogOut({ className = 'h-4 w-4 shrink-0' }: IconProps) {
    return (
        <svg {...baseProps} className={className}>
            <path d="M9 21H5a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h4" />
            <polyline points="16 17 21 12 16 7" />
            <line x1="21" x2="9" y1="12" y2="12" />
        </svg>
    );
}

export function IconSave({ className = 'h-4 w-4 shrink-0' }: IconProps) {
    return (
        <svg {...baseProps} className={className}>
            <path d="M19 21H5a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h11l5 5v11a2 2 0 0 1-2 2z" />
            <polyline points="17 21 17 13 7 13 7 21" />
            <polyline points="7 3 7 8 15 8" />
        </svg>
    );
}

export function IconFileDown({ className = 'h-4 w-4 shrink-0' }: IconProps) {
    return (
        <svg {...baseProps} className={className}>
            <path d="M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8z" />
            <polyline points="14 2 14 8 20 8" />
            <line x1="12" x2="12" y1="18" y2="12" />
            <polyline points="9 15 12 18 15 15" />
        </svg>
    );
}

export function IconArrowLeft({ className = 'h-4 w-4 shrink-0' }: IconProps) {
    return (
        <svg {...baseProps} className={className}>
            <line x1="19" x2="5" y1="12" y2="12" />
            <polyline points="12 19 5 12 12 5" />
        </svg>
    );
}

export function IconRotateCcw({ className = 'h-4 w-4 shrink-0' }: IconProps) {
    return (
        <svg {...baseProps} className={className}>
            <polyline points="1 4 1 10 7 10" />
            <path d="M3.51 15a9 9 0 1 0 2.13-9.36L1 10" />
        </svg>
    );
}
