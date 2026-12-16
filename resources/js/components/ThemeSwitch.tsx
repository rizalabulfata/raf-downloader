import { useEffect, useState } from 'react';

type ThemePref = 'system' | 'light' | 'dark';

function applyTheme(pref: ThemePref) {
    if (typeof window === 'undefined') {
        return;
    }
    const dark = pref === 'dark' || (pref === 'system' && window.matchMedia('(prefers-color-scheme: dark)').matches);
    document.documentElement.dataset.theme = dark ? 'dark' : 'light';
}

export default function ThemeSwitch() {
    const [pref, setPref] = useState<ThemePref>('system');

    useEffect(() => {
        try {
            const stored = localStorage.getItem('si-theme');
            if (stored === 'light' || stored === 'dark' || stored === 'system') {
                setPref(stored);
                applyTheme(stored);
            }
        } catch {
            // ignore storage errors
        }

        const media = window.matchMedia('(prefers-color-scheme: dark)');
        const onChange = () => {
            try {
                const current = localStorage.getItem('si-theme');
                if (!current || current === 'system') {
                    applyTheme('system');
                }
            } catch {
                // ignore
            }
        };
        media.addEventListener('change', onChange);
        return () => media.removeEventListener('change', onChange);
    }, []);

    const select = (next: ThemePref) => {
        setPref(next);
        try {
            localStorage.setItem('si-theme', next);
        } catch {
            // ignore
        }
        applyTheme(next);
    };

    const options: { value: ThemePref; label: string }[] = [
        { value: 'system', label: 'System' },
        { value: 'light', label: 'Light' },
        { value: 'dark', label: 'Dark' },
    ];

    return (
        <div
            role="group"
            aria-label="Theme"
            className="inline-flex overflow-hidden rounded-[4px] border border-border bg-surface text-[13px]"
        >
            {options.map((opt) => {
                const active = pref === opt.value;
                return (
                    <button
                        key={opt.value}
                        type="button"
                        onClick={() => select(opt.value)}
                        aria-pressed={active}
                        className={`border-r border-border px-2.5 py-1 transition-colors duration-150 last:border-r-0 ${
                            active ? 'bg-surface-subtle font-medium text-ink' : 'text-ink-muted hover:text-ink'
                        }`}
                    >
                        {opt.label}
                    </button>
                );
            })}
        </div>
    );
}
