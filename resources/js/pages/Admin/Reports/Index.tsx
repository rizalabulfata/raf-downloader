import { router } from '@inertiajs/react';

import { IconFileDown } from '@/components/Icons';
import { formatBytes, platformLabel } from '@/components/format';
import AdminLayout from '@/layouts/AdminLayout';
import type { ReportDailyPoint, ReportPlatformRow, ReportSourceRow, ReportSummary, ReportTopUserRow } from '@/types';

interface ReportsIndexProps {
    range: string;
    summary: ReportSummary;
    daily: ReportDailyPoint[];
    platforms: ReportPlatformRow[];
    sources: ReportSourceRow[];
    topUsers: ReportTopUserRow[];
}

const rangeOptions = [
    { value: '7d', label: '7 days' },
    { value: '30d', label: '30 days' },
    { value: '90d', label: '90 days' },
] as const;

export default function ReportsIndex({ range, summary, daily, platforms, sources, topUsers }: ReportsIndexProps) {
    const maxDaily = Math.max(1, ...daily.map((d) => d.total));

    const selectRange = (nextRange: string) => {
        router.get('/admin/reports', { range: nextRange }, { preserveState: true, replace: true });
    };

    return (
        <AdminLayout title="Reports">
            <div className="flex flex-col gap-4 sm:flex-row sm:items-center sm:justify-between">
                <div>
                    <h1 className="font-display text-[28px] leading-tight font-semibold tracking-[-0.025em] text-ink">
                        Reports &amp; analytics
                    </h1>
                    <p className="mt-1 text-[14px] text-ink-muted">
                        Download volume, platform breakdown, and top active users.
                    </p>
                </div>

                <div className="flex flex-wrap items-center gap-2.5">
                    <div
                        role="group"
                        aria-label="Report range"
                        className="inline-flex overflow-hidden rounded-[4px] border border-border bg-surface"
                    >
                        {rangeOptions.map((opt) => {
                            const active = range === opt.value;
                            return (
                                <button
                                    key={opt.value}
                                    type="button"
                                    onClick={() => selectRange(opt.value)}
                                    className={`border-r border-border px-3 py-1.5 text-[13px] transition-colors duration-150 last:border-r-0 ${
                                        active
                                            ? 'bg-surface-subtle font-medium text-ink'
                                            : 'bg-surface text-ink-muted hover:text-ink'
                                    }`}
                                >
                                    {opt.label}
                                </button>
                            );
                        })}
                    </div>

                    <a
                        href={`/admin/reports/export?range=${encodeURIComponent(range)}`}
                        className="retro-btn inline-flex items-center gap-1.5 rounded-[4px] border border-accent bg-accent px-3.5 py-1.5 text-[13px] font-medium text-on-accent hover:bg-accent-hover"
                    >
                        <IconFileDown className="h-4 w-4" />
                        <span>Export CSV</span>
                    </a>
                </div>
            </div>

            <section className="retro-panel mt-6 grid grid-cols-2 divide-x divide-y divide-border overflow-hidden rounded-[6px] lg:grid-cols-4 lg:divide-y-0">
                <div className="p-3.5 sm:p-5">
                    <p className="text-[13px] font-medium text-ink-muted sm:text-[14px]">Total downloads</p>
                    <p className="mt-1 text-[22px] font-semibold tracking-[-0.025em] text-ink tabular-nums sm:text-[28px]">
                        {summary.total}
                    </p>
                </div>
                <div className="p-3.5 sm:p-5">
                    <p className="text-[13px] font-medium text-ink-muted sm:text-[14px]">Success rate</p>
                    <p className="mt-1 text-[22px] font-semibold tracking-[-0.025em] text-ink tabular-nums sm:text-[28px]">
                        {summary.success_rate}%
                    </p>
                </div>
                <div className="p-3.5 sm:p-5">
                    <p className="text-[13px] font-medium text-ink-muted sm:text-[14px]">Total volume</p>
                    <p className="mt-1 text-[22px] font-semibold tracking-[-0.025em] text-ink tabular-nums sm:text-[28px]">
                        {formatBytes(summary.total_bytes)}
                    </p>
                </div>
                <div className="p-3.5 sm:p-5">
                    <p className="text-[13px] font-medium text-ink-muted sm:text-[14px]">Active users</p>
                    <p className="mt-1 text-[22px] font-semibold tracking-[-0.025em] text-ink tabular-nums sm:text-[28px]">
                        {summary.unique_users}
                    </p>
                </div>
            </section>

            <section className="retro-panel mt-6 rounded-[6px] p-5">
                <div className="flex flex-wrap items-center justify-between gap-2">
                    <h2 className="font-display text-[18px] font-semibold tracking-[-0.015em] text-ink">
                        Daily activity
                    </h2>
                    <div className="flex items-center gap-4 text-[12px] text-ink-muted">
                        <span className="inline-flex items-center gap-1.5">
                            <span className="h-2.5 w-2.5 rounded-[2px] bg-success" aria-hidden="true" />
                            <span>Completed ({summary.completed})</span>
                        </span>
                        <span className="inline-flex items-center gap-1.5">
                            <span className="h-2.5 w-2.5 rounded-[2px] bg-danger" aria-hidden="true" />
                            <span>Failed ({summary.failed})</span>
                        </span>
                    </div>
                </div>

                {daily.length === 0 ? (
                    <p className="mt-4 text-[14px] text-ink-muted">No downloads recorded in this period.</p>
                ) : (
                    <div className="mt-4 flex h-36 items-end gap-1.5 overflow-x-auto border-b border-border pb-2">
                        {daily.map((point) => {
                            const completedPct = Math.round((point.completed / maxDaily) * 100);
                            const failedPct = Math.round((point.failed / maxDaily) * 100);
                            return (
                                <div
                                    key={point.day}
                                    title={`${point.day}: ${point.completed} completed, ${point.failed} failed`}
                                    className="flex h-full min-w-[16px] flex-1 flex-col items-center justify-end gap-0.5"
                                >
                                    <div className="flex w-full max-w-[28px] flex-1 flex-col justify-end gap-0.5">
                                        {failedPct > 0 && (
                                            <div
                                                className="w-full rounded-t-[2px] bg-danger"
                                                style={{ height: `${Math.max(4, failedPct)}%` }}
                                            />
                                        )}
                                        {completedPct > 0 && (
                                            <div
                                                className="w-full rounded-t-[2px] bg-success"
                                                style={{ height: `${Math.max(4, completedPct)}%` }}
                                            />
                                        )}
                                    </div>
                                    <span className="text-[11px] text-ink-muted tabular-nums">
                                        {point.day.slice(5)}
                                    </span>
                                </div>
                            );
                        })}
                    </div>
                )}
            </section>

            <div className="mt-6 grid grid-cols-1 gap-6 lg:grid-cols-2">
                <section className="retro-panel rounded-[6px] p-5">
                    <h2 className="font-display text-[18px] font-semibold tracking-[-0.015em] text-ink">By platform</h2>
                    {platforms.length === 0 ? (
                        <p className="mt-3 text-[14px] text-ink-muted">No platform data yet.</p>
                    ) : (
                        <div className="mt-4 space-y-3">
                            {platforms.map((row) => {
                                const share = summary.total > 0 ? Math.round((row.total / summary.total) * 100) : 0;
                                return (
                                    <div key={row.platform_slug} className="space-y-1">
                                        <div className="flex items-center justify-between text-[13px]">
                                            <span className="font-medium text-ink">
                                                {platformLabel(row.platform_slug)}
                                            </span>
                                            <span className="text-ink-muted tabular-nums">
                                                {row.total} ({share}%) · {formatBytes(row.total_bytes)}
                                            </span>
                                        </div>
                                        <div className="h-1.5 w-full overflow-hidden rounded-[2px] bg-surface-subtle">
                                            <div className="h-full bg-accent" style={{ width: `${share}%` }} />
                                        </div>
                                    </div>
                                );
                            })}
                        </div>
                    )}
                </section>

                <section className="retro-panel rounded-[6px] p-5">
                    <h2 className="font-display text-[18px] font-semibold tracking-[-0.015em] text-ink">By channel</h2>
                    {sources.length === 0 ? (
                        <p className="mt-3 text-[14px] text-ink-muted">No channel data yet.</p>
                    ) : (
                        <dl className="mt-4 divide-y divide-border text-[14px]">
                            {sources.map((src) => {
                                const share = summary.total > 0 ? Math.round((src.total / summary.total) * 100) : 0;
                                return (
                                    <div
                                        key={src.requested_via}
                                        className="flex items-center justify-between py-2.5 first:pt-0 last:pb-0"
                                    >
                                        <dt className="font-medium text-ink capitalize">{src.requested_via}</dt>
                                        <dd className="text-ink-muted tabular-nums">
                                            {src.total} ({share}%)
                                        </dd>
                                    </div>
                                );
                            })}
                        </dl>
                    )}
                </section>
            </div>

            <section className="mt-6">
                <h2 className="font-display text-[18px] font-semibold tracking-[-0.015em] text-ink">Top downloaders</h2>
                <div className="mt-3 overflow-x-auto">
                    <table className="w-full border-collapse text-left">
                        <thead>
                            <tr className="border-b border-border text-[13px] font-medium text-ink-muted">
                                <th className="py-2.5 pr-3">User</th>
                                <th className="px-3 py-2.5">Channel</th>
                                <th className="px-3 py-2.5 text-right">Downloads</th>
                                <th className="hidden px-3 py-2.5 text-right sm:table-cell">Completed</th>
                                <th className="py-2.5 pl-3 text-right">Volume</th>
                            </tr>
                        </thead>
                        <tbody className="divide-y divide-border text-[14px]">
                            {topUsers.length === 0 ? (
                                <tr>
                                    <td colSpan={5} className="py-6 text-center text-[14px] text-ink-muted">
                                        No user activity in this period.
                                    </td>
                                </tr>
                            ) : (
                                topUsers.map((u, idx) => (
                                    <tr key={`${u.channel}-${u.identifier}-${idx}`} className="hover:bg-surface/60">
                                        <td className="py-2.5 pr-3">
                                            <p className="font-medium text-ink">{u.name || u.identifier}</p>
                                            <p className="text-[12px] text-ink-muted">{u.identifier}</p>
                                        </td>
                                        <td className="px-3 py-2.5 text-[13px] text-ink-muted capitalize">
                                            {u.channel}
                                        </td>
                                        <td className="px-3 py-2.5 text-right text-[13px] font-medium text-ink tabular-nums">
                                            {u.total}
                                        </td>
                                        <td className="hidden px-3 py-2.5 text-right text-[13px] text-ink-muted tabular-nums sm:table-cell">
                                            {u.completed}
                                        </td>
                                        <td className="py-2.5 pl-3 text-right text-[13px] text-ink-muted tabular-nums">
                                            {formatBytes(u.total_bytes)}
                                        </td>
                                    </tr>
                                ))
                            )}
                        </tbody>
                    </table>
                </div>
            </section>
        </AdminLayout>
    );
}
