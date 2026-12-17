import { useForm } from '@inertiajs/react';

import { IconCheck } from '@/components/Icons';
import AdminLayout from '@/layouts/AdminLayout';
import type { PlatformRow } from '@/types';

interface PlatformsIndexProps {
    platforms: PlatformRow[];
}

function PlatformItem({ platform }: { platform: PlatformRow }) {
    const form = useForm({
        enabled: platform.enabled,
        max_quality: platform.max_quality,
        rate_limit_per_minute: platform.rate_limit_per_minute,
    });

    const handleSubmit = (e: React.FormEvent) => {
        e.preventDefault();
        form.patch(`/admin/platforms/${platform.id}`, { preserveScroll: true });
    };

    return (
        <form
            onSubmit={handleSubmit}
            className="flex flex-col gap-4 px-5 py-4 lg:flex-row lg:items-center lg:justify-between"
        >
            <div className="min-w-0">
                <p className="text-[15px] font-medium text-ink">{platform.name}</p>
                <p className="text-[13px] text-ink-muted">
                    {platform.has_extractor ? `Extractor: ${platform.extractor_driver}` : 'Extractor coming in Phase 7'}
                </p>
                {form.errors.enabled && <p className="mt-1 text-[13px] text-status-failed">{form.errors.enabled}</p>}
            </div>

            <div className="flex flex-wrap items-center gap-4">
                <label className="flex items-center gap-2 text-[14px] text-ink">
                    <input
                        type="checkbox"
                        checked={form.data.enabled}
                        disabled={!platform.has_extractor}
                        onChange={(e) => form.setData('enabled', e.target.checked)}
                        className="h-4 w-4 rounded border-border accent-accent disabled:opacity-50"
                    />
                    <span>Enabled</span>
                </label>

                <label className="flex items-center gap-2 text-[14px] text-ink-muted">
                    <span>Quality</span>
                    <select
                        value={form.data.max_quality}
                        onChange={(e) => form.setData('max_quality', e.target.value)}
                        className="rounded-[4px] border border-border bg-surface px-2.5 py-1.5 text-[16px] text-ink focus:border-accent focus:outline-none sm:text-[14px]"
                    >
                        <option value="best">Best</option>
                        <option value="1080p">1080p</option>
                        <option value="720p">720p</option>
                        <option value="540p">540p</option>
                    </select>
                </label>

                <label className="flex items-center gap-2 text-[14px] text-ink-muted">
                    <span>Rate/min</span>
                    <input
                        type="number"
                        min={1}
                        max={1000}
                        value={form.data.rate_limit_per_minute}
                        onChange={(e) => form.setData('rate_limit_per_minute', Number(e.target.value))}
                        className="w-20 rounded-[4px] border border-border bg-surface px-2.5 py-1.5 text-[16px] text-ink tabular-nums focus:border-accent focus:outline-none sm:text-[14px]"
                    />
                </label>

                <button
                    type="submit"
                    disabled={form.processing}
                    className="inline-flex w-full items-center justify-center gap-1.5 rounded-[4px] border border-border bg-surface px-3.5 py-2 text-[14px] font-medium text-ink transition-colors duration-150 hover:bg-surface-subtle disabled:opacity-50 sm:w-auto sm:py-1.5"
                >
                    <IconCheck className="h-3.5 w-3.5" />
                    <span>{form.processing ? 'Saving...' : 'Save'}</span>
                </button>
            </div>
        </form>
    );
}

export default function PlatformsIndex({ platforms }: PlatformsIndexProps) {
    return (
        <AdminLayout title="Platforms">
            <h1 className="font-display text-[28px] leading-tight font-semibold tracking-[-0.025em] text-ink">
                Platforms
            </h1>
            <p className="mt-1.5 text-[15px] text-ink-muted">
                Enable supported media extractors and set quality and rate limits.
            </p>

            <div className="retro-panel mt-6 divide-y divide-border rounded-[6px]">
                {platforms.map((platform) => (
                    <PlatformItem key={platform.id} platform={platform} />
                ))}
            </div>
        </AdminLayout>
    );
}
