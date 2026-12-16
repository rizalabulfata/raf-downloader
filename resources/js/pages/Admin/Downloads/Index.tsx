import { Form, Link, router } from '@inertiajs/react';
import { useState } from 'react';

import StatusPill from '@/components/StatusPill';
import { formatBytes, formatDateTime, platformLabel } from '@/components/format';
import AdminLayout from '@/layouts/AdminLayout';
import type { Download, Paginated, Platform } from '@/types';

interface DownloadsIndexProps {
    downloads: Paginated<Download>;
    platforms: Platform[];
    filters: {
        status: string;
        platform: string;
        search: string;
    };
}

const statusOptions = [
    { value: '', label: 'All' },
    { value: 'queued', label: 'Queued' },
    { value: 'processing', label: 'Processing' },
    { value: 'completed', label: 'Completed' },
    { value: 'failed', label: 'Failed' },
] as const;

export default function DownloadsIndex({ downloads, platforms, filters }: DownloadsIndexProps) {
    const [search, setSearch] = useState(filters.search || '');

    const applyFilters = (next: Partial<DownloadsIndexProps['filters']>) => {
        router.get(
            '/admin/downloads',
            {
                status: next.status ?? filters.status,
                platform: next.platform ?? filters.platform,
                search: next.search ?? search,
            },
            { preserveState: true, replace: true },
        );
    };

    return (
        <AdminLayout title="Downloads">
            <h1 className="text-[28px] leading-tight font-semibold tracking-[-0.025em] text-ink">Downloads</h1>

            <div className="mt-5 flex flex-col gap-3 lg:flex-row lg:items-center lg:justify-between">
                <div
                    role="group"
                    aria-label="Filter by status"
                    className="inline-flex flex-wrap overflow-hidden rounded-md border border-border bg-surface"
                >
                    {statusOptions.map((option) => {
                        const active = filters.status === option.value;
                        return (
                            <button
                                key={option.value || 'all'}
                                type="button"
                                onClick={() => applyFilters({ status: option.value })}
                                className={`border-r border-border px-3 py-1.5 text-[14px] transition-colors duration-150 last:border-r-0 ${
                                    active
                                        ? 'bg-surface-subtle font-medium text-ink'
                                        : 'bg-surface text-ink-muted hover:text-ink'
                                }`}
                            >
                                {option.label}
                            </button>
                        );
                    })}
                </div>

                <div className="flex flex-col gap-2 sm:flex-row sm:items-center">
                    <select
                        aria-label="Filter by platform"
                        value={filters.platform}
                        onChange={(e) => applyFilters({ platform: e.target.value })}
                        className="rounded-md border border-border bg-surface px-3 py-1.5 text-[14px] text-ink transition-colors duration-150 focus:border-accent focus:outline-none"
                    >
                        <option value="">All platforms</option>
                        {platforms.map((platform) => (
                            <option key={platform.id} value={platform.slug}>
                                {platform.name}
                            </option>
                        ))}
                    </select>

                    <form
                        onSubmit={(e) => {
                            e.preventDefault();
                            applyFilters({ search });
                        }}
                        className="flex gap-2"
                    >
                        <input
                            type="search"
                            value={search}
                            onChange={(e) => setSearch(e.target.value)}
                            placeholder="Search URL or title"
                            className="w-full rounded-md border border-border bg-surface px-3 py-1.5 text-[14px] text-ink transition-colors duration-150 focus:border-accent focus:outline-none sm:w-56"
                        />
                        <button
                            type="submit"
                            className="rounded-md border border-border bg-surface px-3 py-1.5 text-[14px] font-medium text-ink transition-colors duration-150 hover:bg-surface-subtle"
                        >
                            Search
                        </button>
                    </form>
                </div>
            </div>

            <div className="mt-4 overflow-x-auto rounded-lg border border-border bg-surface">
                <table className="w-full border-collapse text-left">
                    <thead>
                        <tr className="border-b border-border bg-surface-subtle text-[13px] font-medium text-ink-muted">
                            <th className="px-4 py-2.5">Title or URL</th>
                            <th className="px-4 py-2.5">Platform</th>
                            <th className="px-4 py-2.5">Via</th>
                            <th className="px-4 py-2.5">Status</th>
                            <th className="px-4 py-2.5">Size</th>
                            <th className="px-4 py-2.5">Created</th>
                            <th className="px-4 py-2.5 text-right">Actions</th>
                        </tr>
                    </thead>
                    <tbody className="divide-y divide-border text-[14px]">
                        {downloads.data.length === 0 ? (
                            <tr>
                                <td colSpan={7} className="px-4 py-8 text-center text-[15px] text-ink-muted">
                                    No downloads match the current filters.
                                </td>
                            </tr>
                        ) : (
                            downloads.data.map((item) => (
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
                                    <td className="px-4 py-3 text-[13px] text-ink-muted">{item.requested_via}</td>
                                    <td className="px-4 py-3">
                                        <StatusPill status={item.status} />
                                    </td>
                                    <td className="px-4 py-3 text-[13px] text-ink-muted tabular-nums">
                                        {formatBytes(item.file_size_bytes)}
                                    </td>
                                    <td className="px-4 py-3 text-[13px] text-ink-muted tabular-nums">
                                        {formatDateTime(item.created_at)}
                                    </td>
                                    <td className="px-4 py-3 text-right">
                                        <div className="inline-flex items-center gap-3 text-[13px] font-medium">
                                            <Link
                                                href={`/admin/downloads/${item.id}`}
                                                className="text-ink-muted hover:text-ink"
                                            >
                                                Inspect
                                            </Link>
                                            {item.status === 'failed' && (
                                                <Form action={`/admin/downloads/${item.id}/retry`} method="post">
                                                    {({ processing }) => (
                                                        <button
                                                            type="submit"
                                                            disabled={processing}
                                                            className="text-accent hover:text-accent-hover disabled:opacity-50"
                                                        >
                                                            Retry
                                                        </button>
                                                    )}
                                                </Form>
                                            )}
                                            {item.status === 'completed' && item.file_path && (
                                                <a
                                                    href={`/admin/downloads/${item.id}/file`}
                                                    className="text-accent hover:text-accent-hover"
                                                >
                                                    File
                                                </a>
                                            )}
                                            <Form action={`/admin/downloads/${item.id}`} method="delete">
                                                {({ processing }) => (
                                                    <button
                                                        type="submit"
                                                        disabled={processing}
                                                        className="text-status-failed hover:opacity-80 disabled:opacity-50"
                                                    >
                                                        Delete
                                                    </button>
                                                )}
                                            </Form>
                                        </div>
                                    </td>
                                </tr>
                            ))
                        )}
                    </tbody>
                </table>
            </div>

            {downloads.last_page > 1 && (
                <div className="mt-4 flex items-center justify-between text-[14px] text-ink-muted">
                    <span className="tabular-nums">
                        Page {downloads.current_page} of {downloads.last_page} ({downloads.total} total)
                    </span>
                    <div className="flex items-center gap-2">
                        {downloads.prev_page_url ? (
                            <Link
                                href={downloads.prev_page_url}
                                className="rounded-md border border-border bg-surface px-3 py-1.5 text-[14px] font-medium text-ink hover:bg-surface-subtle"
                            >
                                Previous
                            </Link>
                        ) : (
                            <span className="rounded-md border border-border bg-surface px-3 py-1.5 text-[14px] text-ink-muted opacity-50">
                                Previous
                            </span>
                        )}
                        {downloads.next_page_url ? (
                            <Link
                                href={downloads.next_page_url}
                                className="rounded-md border border-border bg-surface px-3 py-1.5 text-[14px] font-medium text-ink hover:bg-surface-subtle"
                            >
                                Next
                            </Link>
                        ) : (
                            <span className="rounded-md border border-border bg-surface px-3 py-1.5 text-[14px] text-ink-muted opacity-50">
                                Next
                            </span>
                        )}
                    </div>
                </div>
            )}
        </AdminLayout>
    );
}
