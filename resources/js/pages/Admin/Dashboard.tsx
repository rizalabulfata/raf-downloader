import { Form, Link } from '@inertiajs/react';

import DownloadProgressInline from '@/components/DownloadProgressInline';
import { IconDownload } from '@/components/Icons';
import StatusPill from '@/components/StatusPill';
import { formatBytes, formatDateTime, platformLabel, requesterLabel } from '@/components/format';
import { useDownloadPolling } from '@/components/useDownloadPolling';
import AdminLayout from '@/layouts/AdminLayout';
import type { DashboardAttention, DashboardMetrics, DashboardTelegramSummary, Download, Platform } from '@/types';

interface DashboardProps {
    metrics: DashboardMetrics;
    attention?: DashboardAttention;
    platforms: Platform[];
    recentDownloads: Download[];
    telegram: DashboardTelegramSummary;
}

export default function Dashboard({ metrics, attention, platforms, recentDownloads, telegram }: DashboardProps) {
    const { downloads: liveRecent, announcement } = useDownloadPolling(recentDownloads, true);
    const hasAttention =
        Boolean(attention) &&
        (attention!.failed_24h > 0 || attention!.stuck_queue > 0 || Boolean(attention!.webhook_error));

    return (
        <AdminLayout title="Dashboard">
            <div className="sr-only" aria-live="polite">
                {announcement}
            </div>
            <h1 className="font-display text-[28px] leading-tight font-semibold tracking-[-0.025em] text-ink">
                Dashboard
            </h1>

            {hasAttention && attention && (
                <section
                    aria-label="Needs attention"
                    className="retro-panel mt-5 rounded-[4px] border-l-4 border-l-danger p-4"
                >
                    <h2 className="font-display text-[16px] font-semibold text-ink">Needs attention</h2>
                    <div className="mt-2 flex flex-wrap gap-x-6 gap-y-1.5 text-[14px] text-ink-muted">
                        {attention.failed_24h > 0 && (
                            <Link href="/admin/downloads?status=failed" className="text-danger hover:underline">
                                {attention.failed_24h} failed in last 24h
                            </Link>
                        )}
                        {attention.stuck_queue > 0 && (
                            <Link href="/admin/downloads?status=processing" className="text-danger hover:underline">
                                {attention.stuck_queue} stuck in processing
                            </Link>
                        )}
                        {attention.webhook_error && (
                            <Link href="/admin/telegram" className="text-danger hover:underline">
                                Telegram webhook error: {attention.webhook_error}
                            </Link>
                        )}
                    </div>
                </section>
            )}

            <section className="retro-panel mt-6 grid grid-cols-2 divide-x divide-y divide-border overflow-hidden rounded-[6px] lg:grid-cols-4 lg:divide-y-0">
                <div className="p-3.5 sm:p-5">
                    <p className="text-[13px] font-medium text-ink-muted sm:text-[14px]">Downloads 24h</p>
                    <p className="mt-1 text-[22px] font-semibold tracking-[-0.025em] text-ink tabular-nums sm:text-[28px]">
                        {metrics.downloads_24h}
                    </p>
                </div>
                <div className="p-3.5 sm:p-5">
                    <p className="text-[13px] font-medium text-ink-muted sm:text-[14px]">Active queue</p>
                    <p className="mt-1 text-[22px] font-semibold tracking-[-0.025em] text-ink tabular-nums sm:text-[28px]">
                        {metrics.active_queue}
                    </p>
                </div>
                <div className="p-3.5 sm:p-5">
                    <p className="text-[13px] font-medium text-ink-muted sm:text-[14px]">Success rate</p>
                    <p className="mt-1 text-[22px] font-semibold tracking-[-0.025em] text-ink tabular-nums sm:text-[28px]">
                        {metrics.success_rate}%
                    </p>
                </div>
                <div className="p-3.5 sm:p-5">
                    <p className="text-[13px] font-medium text-ink-muted sm:text-[14px]">Storage used</p>
                    <p className="mt-1 text-[22px] font-semibold tracking-[-0.025em] text-ink tabular-nums sm:text-[28px]">
                        {formatBytes(metrics.storage_bytes)}
                    </p>
                </div>
            </section>

            <section className="retro-panel mt-8 rounded-[6px] p-5">
                <h2 className="font-display text-[18px] font-semibold tracking-[-0.015em] text-ink">Quick download</h2>
                <Form
                    action="/admin/downloads"
                    method="post"
                    resetOnSuccess
                    className="mt-4 flex flex-col gap-3 sm:flex-row sm:items-start"
                >
                    {({ errors, processing }) => (
                        <div className="flex w-full flex-col gap-3">
                            <div className="flex flex-col gap-3 sm:flex-row sm:items-start">
                                <div className="flex-1">
                                    <input
                                        type="url"
                                        name="source_url"
                                        required
                                        placeholder="https://x.com/... or https://www.tiktok.com/..."
                                        className="w-full rounded-[4px] border border-border bg-surface px-3.5 py-2 text-[16px] text-ink transition-colors duration-150 focus:border-accent focus:outline-none sm:text-[15px]"
                                    />
                                    {errors.source_url && (
                                        <p className="mt-1.5 text-[13px] text-danger">{errors.source_url}</p>
                                    )}
                                </div>
                                <select
                                    name="platform_slug"
                                    defaultValue=""
                                    className="rounded-[4px] border border-border bg-surface px-3 py-2 text-[14px] text-ink transition-colors duration-150 focus:border-accent focus:outline-none"
                                >
                                    <option value="">Auto-detect</option>
                                    {platforms.map((platform) => (
                                        <option key={platform.id} value={platform.slug}>
                                            {platform.name}
                                        </option>
                                    ))}
                                </select>
                                <button
                                    type="submit"
                                    disabled={processing}
                                    className="retro-btn inline-flex items-center justify-center gap-1.5 rounded-[4px] border border-accent bg-accent px-4 py-2 text-[14px] font-medium text-on-accent hover:bg-accent-hover disabled:opacity-60"
                                >
                                    <IconDownload className="h-4 w-4" />
                                    <span>{processing ? 'Queueing...' : 'Queue download'}</span>
                                </button>
                            </div>
                            {processing && (
                                <div className="space-y-1.5" role="status" aria-live="polite">
                                    <div className="flex items-center gap-2 text-[13px] font-medium text-ink">
                                        <span
                                            className="h-2 w-2 shrink-0 animate-pulse rounded-full bg-safelight"
                                            aria-hidden="true"
                                        />
                                        <span>Queueing download...</span>
                                    </div>
                                    <div className="h-1.5 w-full overflow-hidden rounded-[2px] bg-border">
                                        <div className="safelight-bar brand-progress h-full w-1/3" />
                                    </div>
                                </div>
                            )}
                        </div>
                    )}
                </Form>
            </section>

            <section className="mt-8">
                <div className="flex items-center justify-between">
                    <h2 className="font-display text-[18px] font-semibold tracking-[-0.015em] text-ink">
                        Recent downloads
                    </h2>
                    <Link
                        href="/admin/downloads"
                        className="text-[14px] font-medium text-accent transition-colors duration-150 hover:text-accent-hover"
                    >
                        View all
                    </Link>
                </div>

                <div className="mt-3 overflow-x-auto">
                    <table className="w-full border-collapse text-left">
                        <thead>
                            <tr className="border-b border-border text-[13px] font-medium text-ink-muted">
                                <th className="py-2.5 pr-3">Item</th>
                                <th className="hidden px-3 py-2.5 md:table-cell">User</th>
                                <th className="px-3 py-2.5">Platform</th>
                                <th className="px-3 py-2.5">Status</th>
                                <th className="hidden px-3 py-2.5 sm:table-cell">Size</th>
                                <th className="hidden py-2.5 pl-3 md:table-cell">Created</th>
                            </tr>
                        </thead>
                        <tbody className="divide-y divide-border text-[14px]">
                            {liveRecent.length === 0 ? (
                                <tr>
                                    <td colSpan={5} className="py-8 text-center text-[15px] text-ink-muted">
                                        No downloads queued yet.
                                    </td>
                                </tr>
                            ) : (
                                liveRecent.map((item) => {
                                    const isActive = item.status === 'queued' || item.status === 'processing';
                                    return (
                                        <tr
                                            key={item.id}
                                            className="transition-colors duration-150 hover:bg-surface/60"
                                        >
                                            <td className="max-w-xs py-3 pr-3">
                                                <div className="flex items-center gap-3">
                                                    <div className="aspect-[9/16] w-7 shrink-0 overflow-hidden rounded border border-border bg-surface-subtle">
                                                        {item.thumbnail_path ? (
                                                            <img
                                                                src={`/downloads/${item.id}/thumbnail`}
                                                                alt=""
                                                                loading="lazy"
                                                                className="h-full w-full object-cover"
                                                            />
                                                        ) : null}
                                                    </div>
                                                    <Link
                                                        href={`/admin/downloads/${item.id}`}
                                                        className="truncate font-medium text-ink hover:text-accent"
                                                    >
                                                        {item.title || item.source_url}
                                                    </Link>
                                                </div>
                                            </td>
                                            <td className="hidden px-3 py-3 text-[13px] text-ink-muted md:table-cell">
                                                {requesterLabel(item)}
                                            </td>
                                            <td className="px-3 py-3 text-[13px] text-ink-muted">
                                                {platformLabel(item.platform_slug)}
                                            </td>
                                            <td className="px-3 py-3">
                                                {isActive ? (
                                                    <DownloadProgressInline item={item} />
                                                ) : (
                                                    <StatusPill status={item.status} />
                                                )}
                                            </td>
                                            <td className="hidden px-3 py-3 text-[13px] text-ink-muted tabular-nums sm:table-cell">
                                                {formatBytes(item.file_size_bytes)}
                                            </td>
                                            <td className="hidden py-3 pl-3 text-[13px] text-ink-muted tabular-nums md:table-cell">
                                                {formatDateTime(item.created_at)}
                                            </td>
                                        </tr>
                                    );
                                })
                            )}
                        </tbody>
                    </table>
                </div>
            </section>

            <section className="retro-panel mt-8 flex flex-col gap-3 rounded-[6px] p-5 sm:flex-row sm:items-center sm:justify-between">
                <div>
                    <h2 className="font-display text-[18px] font-semibold tracking-[-0.015em] text-ink">
                        Telegram bot
                    </h2>
                    <p className="mt-1 text-[14px] text-ink-muted tabular-nums">
                        {telegram.bot_configured ? 'Bot token configured' : 'Bot token missing'} |{' '}
                        {telegram.approved_users} of {telegram.total_users} users approved
                    </p>
                </div>
                <Link
                    href="/admin/telegram"
                    className="text-[14px] font-medium text-accent transition-colors duration-150 hover:text-accent-hover"
                >
                    Manage Telegram
                </Link>
            </section>
        </AdminLayout>
    );
}
