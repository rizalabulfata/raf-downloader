import { Form, Link } from '@inertiajs/react';

import StatusPill from '@/components/StatusPill';
import { formatBytes, formatDateTime, platformLabel } from '@/components/format';
import AdminLayout from '@/layouts/AdminLayout';
import type { DashboardMetrics, DashboardTelegramSummary, Download, Platform } from '@/types';

interface DashboardProps {
    metrics: DashboardMetrics;
    platforms: Platform[];
    recentDownloads: Download[];
    telegram: DashboardTelegramSummary;
}

export default function Dashboard({ metrics, platforms, recentDownloads, telegram }: DashboardProps) {
    return (
        <AdminLayout title="Dashboard">
            <h1 className="text-[28px] leading-tight font-semibold tracking-[-0.025em] text-ink">Dashboard</h1>

            <section className="mt-6 grid grid-cols-2 divide-x divide-y divide-border overflow-hidden rounded-lg border border-border bg-surface lg:grid-cols-4 lg:divide-y-0">
                <div className="p-4 sm:p-5">
                    <p className="text-[14px] font-medium text-ink-muted">Downloads 24h</p>
                    <p className="mt-1 text-[28px] font-semibold tracking-[-0.025em] text-ink tabular-nums">
                        {metrics.downloads_24h}
                    </p>
                </div>
                <div className="p-4 sm:p-5">
                    <p className="text-[14px] font-medium text-ink-muted">Active queue</p>
                    <p className="mt-1 text-[28px] font-semibold tracking-[-0.025em] text-ink tabular-nums">
                        {metrics.active_queue}
                    </p>
                </div>
                <div className="p-4 sm:p-5">
                    <p className="text-[14px] font-medium text-ink-muted">Success rate</p>
                    <p className="mt-1 text-[28px] font-semibold tracking-[-0.025em] text-ink tabular-nums">
                        {metrics.success_rate}%
                    </p>
                </div>
                <div className="p-4 sm:p-5">
                    <p className="text-[14px] font-medium text-ink-muted">Storage used</p>
                    <p className="mt-1 text-[28px] font-semibold tracking-[-0.025em] text-ink tabular-nums">
                        {formatBytes(metrics.storage_bytes)}
                    </p>
                </div>
            </section>

            <section className="mt-8 rounded-lg border border-border bg-surface p-5">
                <h2 className="text-[18px] font-semibold tracking-[-0.015em] text-ink">Quick download</h2>
                <Form
                    action="/admin/downloads"
                    method="post"
                    resetOnSuccess
                    className="mt-4 flex flex-col gap-3 sm:flex-row sm:items-start"
                >
                    {({ errors, processing }) => (
                        <>
                            <div className="flex-1">
                                <input
                                    type="url"
                                    name="source_url"
                                    required
                                    placeholder="https://x.com/... or https://www.tiktok.com/..."
                                    className="w-full rounded-md border border-border bg-surface px-3 py-2 text-[15px] text-ink transition-colors duration-150 focus:border-accent focus:outline-none"
                                />
                                {errors.source_url && (
                                    <p className="mt-1.5 text-[13px] text-status-failed">{errors.source_url}</p>
                                )}
                            </div>
                            <select
                                name="platform_slug"
                                defaultValue=""
                                className="rounded-md border border-border bg-surface px-3 py-2 text-[14px] text-ink transition-colors duration-150 focus:border-accent focus:outline-none"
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
                                className="rounded-md bg-accent px-4 py-2 text-[14px] font-medium text-white transition-colors duration-150 hover:bg-accent-hover disabled:opacity-60"
                            >
                                {processing ? 'Queueing...' : 'Queue download'}
                            </button>
                        </>
                    )}
                </Form>
            </section>

            <section className="mt-8">
                <div className="flex items-center justify-between">
                    <h2 className="text-[18px] font-semibold tracking-[-0.015em] text-ink">Recent downloads</h2>
                    <Link
                        href="/admin/downloads"
                        className="text-[14px] font-medium text-accent transition-colors duration-150 hover:text-accent-hover"
                    >
                        View all
                    </Link>
                </div>

                <div className="mt-3 overflow-x-auto rounded-lg border border-border bg-surface">
                    <table className="w-full border-collapse text-left">
                        <thead>
                            <tr className="border-b border-border bg-surface-subtle text-[13px] font-medium text-ink-muted">
                                <th className="px-4 py-2.5">Title or URL</th>
                                <th className="px-4 py-2.5">Platform</th>
                                <th className="px-4 py-2.5">Status</th>
                                <th className="px-4 py-2.5">Size</th>
                                <th className="px-4 py-2.5">Created</th>
                            </tr>
                        </thead>
                        <tbody className="divide-y divide-border text-[14px]">
                            {recentDownloads.length === 0 ? (
                                <tr>
                                    <td colSpan={5} className="px-4 py-8 text-center text-[15px] text-ink-muted">
                                        No downloads queued yet.
                                    </td>
                                </tr>
                            ) : (
                                recentDownloads.map((item) => (
                                    <tr key={item.id} className="transition-colors duration-150 hover:bg-canvas/60">
                                        <td className="max-w-xs truncate px-4 py-3">
                                            <Link
                                                href={`/admin/downloads/${item.id}`}
                                                className="font-medium text-ink hover:text-accent"
                                            >
                                                {item.title || item.source_url}
                                            </Link>
                                        </td>
                                        <td className="px-4 py-3 text-[13px] text-ink-muted">
                                            {platformLabel(item.platform_slug)}
                                        </td>
                                        <td className="px-4 py-3">
                                            <StatusPill status={item.status} />
                                        </td>
                                        <td className="px-4 py-3 text-[13px] text-ink-muted tabular-nums">
                                            {formatBytes(item.file_size_bytes)}
                                        </td>
                                        <td className="px-4 py-3 text-[13px] text-ink-muted tabular-nums">
                                            {formatDateTime(item.created_at)}
                                        </td>
                                    </tr>
                                ))
                            )}
                        </tbody>
                    </table>
                </div>
            </section>

            <section className="mt-8 flex flex-col gap-3 rounded-lg border border-border bg-surface p-5 sm:flex-row sm:items-center sm:justify-between">
                <div>
                    <h2 className="text-[18px] font-semibold tracking-[-0.015em] text-ink">Telegram bot</h2>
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
