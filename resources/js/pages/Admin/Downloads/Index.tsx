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

    const handleDelete = (id: number) => {
        if (typeof window !== 'undefined' && !window.confirm('Delete this download and its stored file?')) {
            return;
        }
        router.delete(`/admin/downloads/${id}`, { preserveScroll: true });
    };

    return (
        <AdminLayout title="Downloads">
            <h1 className="font-display text-[28px] leading-tight font-semibold tracking-[-0.025em] text-ink">
                Downloads
            </h1>

            <div className="mt-5 flex flex-col gap-3 lg:flex-row lg:items-center lg:justify-between">
                <div
                    role="group"
                    aria-label="Filter by status"
                    className="inline-flex flex-wrap overflow-hidden rounded-[4px] border border-border bg-surface"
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
                        className="rounded-[4px] border border-border bg-surface px-3 py-1.5 text-[14px] text-ink transition-colors duration-150 focus:border-accent focus:outline-none"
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
                            className="w-full rounded-[4px] border border-border bg-surface px-3 py-1.5 text-[14px] text-ink transition-colors duration-150 focus:border-accent focus:outline-none sm:w-56"
                        />
                        <button
                            type="submit"
                            className="rounded-[4px] border border-border bg-surface px-3.5 py-1.5 text-[14px] font-medium text-ink transition-colors duration-150 hover:bg-surface-subtle"
                        >
                            Search
                        </button>
                    </form>
                </div>
            </div>

            <div className="mt-5 hidden overflow-x-auto md:block">
                <table className="w-full border-collapse text-left">
                    <thead>
                        <tr className="border-b border-border text-[13px] font-medium text-ink-muted">
                            <th className="py-2.5 pr-3">Item</th>
                            <th className="px-3 py-2.5">Platform</th>
                            <th className="px-3 py-2.5">Via</th>
                            <th className="px-3 py-2.5">Status</th>
                            <th className="px-3 py-2.5">Size</th>
                            <th className="px-3 py-2.5">Created</th>
                            <th className="py-2.5 pl-3 text-right">Actions</th>
                        </tr>
                    </thead>
                    <tbody className="divide-y divide-border text-[14px]">
                        {downloads.data.length === 0 ? (
                            <tr>
                                <td colSpan={7} className="py-8 text-center text-[15px] text-ink-muted">
                                    No downloads match the current filters.
                                </td>
                            </tr>
                        ) : (
                            downloads.data.map((item) => (
                                <tr key={item.id} className="transition-colors duration-150 hover:bg-surface/60">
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
                                    <td className="px-3 py-3 text-[13px] text-ink-muted">
                                        {platformLabel(item.platform_slug)}
                                    </td>
                                    <td className="px-3 py-3 text-[13px] text-ink-muted">{item.requested_via}</td>
                                    <td className="px-3 py-3">
                                        <StatusPill status={item.status} />
                                    </td>
                                    <td className="px-3 py-3 text-[13px] text-ink-muted tabular-nums">
                                        {formatBytes(item.file_size_bytes)}
                                    </td>
                                    <td className="px-3 py-3 text-[13px] text-ink-muted tabular-nums">
                                        {formatDateTime(item.created_at)}
                                    </td>
                                    <td className="py-3 pl-3 text-right">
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
                                            <button
                                                type="button"
                                                onClick={() => handleDelete(item.id)}
                                                className="text-danger hover:opacity-80"
                                            >
                                                Delete
                                            </button>
                                        </div>
                                    </td>
                                </tr>
                            ))
                        )}
                    </tbody>
                </table>
            </div>

            <div className="mt-5 divide-y divide-border border-y border-border md:hidden">
                {downloads.data.length === 0 ? (
                    <p className="py-8 text-center text-[15px] text-ink-muted">
                        No downloads match the current filters.
                    </p>
                ) : (
                    downloads.data.map((item) => (
                        <div key={item.id} className="flex items-start gap-3 py-3.5">
                            <div className="aspect-[9/16] w-10 shrink-0 overflow-hidden rounded border border-border bg-surface-subtle">
                                {item.thumbnail_path ? (
                                    <img
                                        src={`/downloads/${item.id}/thumbnail`}
                                        alt=""
                                        loading="lazy"
                                        className="h-full w-full object-cover"
                                    />
                                ) : null}
                            </div>
                            <div className="min-w-0 flex-1">
                                <Link
                                    href={`/admin/downloads/${item.id}`}
                                    className="block truncate text-[14px] font-medium text-ink"
                                >
                                    {item.title || item.source_url}
                                </Link>
                                <div className="mt-1 flex flex-wrap items-center gap-2 text-[13px] text-ink-muted tabular-nums">
                                    <StatusPill status={item.status} />
                                    <span>{platformLabel(item.platform_slug)}</span>
                                    <span>{formatBytes(item.file_size_bytes)}</span>
                                </div>
                                <div className="mt-2 flex items-center gap-4 text-[13px] font-medium">
                                    <Link href={`/admin/downloads/${item.id}`} className="text-ink-muted">
                                        Inspect
                                    </Link>
                                    {item.status === 'completed' && item.file_path && (
                                        <a href={`/admin/downloads/${item.id}/file`} className="text-accent">
                                            File
                                        </a>
                                    )}
                                    <button type="button" onClick={() => handleDelete(item.id)} className="text-danger">
                                        Delete
                                    </button>
                                </div>
                            </div>
                        </div>
                    ))
                )}
            </div>

            {downloads.last_page > 1 && (
                <div className="mt-4 flex items-center justify-between border-t border-border pt-4 text-[14px] text-ink-muted">
                    <span className="tabular-nums">
                        Page {downloads.current_page} of {downloads.last_page} ({downloads.total} total)
                    </span>
                    <div className="flex items-center gap-2">
                        {downloads.prev_page_url ? (
                            <Link
                                href={downloads.prev_page_url}
                                className="rounded-[4px] border border-border bg-surface px-3 py-1.5 text-[14px] font-medium text-ink hover:bg-surface-subtle"
                            >
                                Previous
                            </Link>
                        ) : (
                            <span className="rounded-[4px] border border-border bg-surface px-3 py-1.5 text-[14px] text-ink-muted opacity-50">
                                Previous
                            </span>
                        )}
                        {downloads.next_page_url ? (
                            <Link
                                href={downloads.next_page_url}
                                className="rounded-[4px] border border-border bg-surface px-3 py-1.5 text-[14px] font-medium text-ink hover:bg-surface-subtle"
                            >
                                Next
                            </Link>
                        ) : (
                            <span className="rounded-[4px] border border-border bg-surface px-3 py-1.5 text-[14px] text-ink-muted opacity-50">
                                Next
                            </span>
                        )}
                    </div>
                </div>
            )}
        </AdminLayout>
    );
}
