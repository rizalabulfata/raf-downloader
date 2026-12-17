import { Link, router } from '@inertiajs/react';
import { useEffect, useState } from 'react';

import DownloadProgressInline from '@/components/DownloadProgressInline';
import { IconDownload, IconEye, IconRefresh, IconSearch, IconTrash } from '@/components/Icons';
import StatusPill from '@/components/StatusPill';
import { formatBytes, formatDateTime, platformLabel, requesterLabel } from '@/components/format';
import { useDownloadPolling } from '@/components/useDownloadPolling';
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
    const { downloads: liveDownloads, announcement } = useDownloadPolling(downloads.data, true);
    const [retryingIds, setRetryingIds] = useState<number[]>([]);
    const [pendingDelete, setPendingDelete] = useState<Download | null>(null);
    const [deleting, setDeleting] = useState(false);

    useEffect(() => {
        if (!pendingDelete) {
            return;
        }
        const onKeyDown = (e: KeyboardEvent) => {
            if (e.key === 'Escape' && !deleting) {
                setPendingDelete(null);
            }
        };
        window.addEventListener('keydown', onKeyDown);
        return () => window.removeEventListener('keydown', onKeyDown);
    }, [pendingDelete, deleting]);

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

    const handleRetry = (id: number) => {
        if (retryingIds.includes(id)) {
            return;
        }
        setRetryingIds((prev) => [...prev, id]);
        router.post(
            `/admin/downloads/${id}/retry`,
            {},
            {
                preserveScroll: true,
                onFinish: () => {
                    setRetryingIds((prev) => prev.filter((item) => item !== id));
                },
            },
        );
    };

    const confirmDelete = () => {
        if (!pendingDelete || deleting) {
            return;
        }
        setDeleting(true);
        router.delete(`/admin/downloads/${pendingDelete.id}`, {
            preserveScroll: true,
            onFinish: () => {
                setDeleting(false);
                setPendingDelete(null);
            },
        });
    };

    return (
        <AdminLayout title="Downloads">
            <div className="sr-only" aria-live="polite">
                {announcement}
            </div>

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
                            className="inline-flex items-center gap-1.5 rounded-[4px] border border-border bg-surface px-3.5 py-1.5 text-[14px] font-medium text-ink transition-colors duration-150 hover:bg-surface-subtle"
                        >
                            <IconSearch className="h-3.5 w-3.5" />
                            <span>Search</span>
                        </button>
                    </form>
                </div>
            </div>

            <div className="mt-5 hidden overflow-x-auto md:block">
                <table className="w-full border-collapse text-left">
                    <thead>
                        <tr className="border-b border-border text-[13px] font-medium text-ink-muted">
                            <th className="py-2.5 pr-3">Item</th>
                            <th className="px-3 py-2.5">User</th>
                            <th className="px-3 py-2.5">Platform</th>
                            <th className="px-3 py-2.5">Via</th>
                            <th className="px-3 py-2.5">Status</th>
                            <th className="px-3 py-2.5">Size</th>
                            <th className="px-3 py-2.5">Created</th>
                            <th className="py-2.5 pl-3 text-right">Actions</th>
                        </tr>
                    </thead>
                    <tbody className="divide-y divide-border text-[14px]">
                        {liveDownloads.length === 0 ? (
                            <tr>
                                <td colSpan={7} className="py-8 text-center text-[15px] text-ink-muted">
                                    No downloads match the current filters.
                                </td>
                            </tr>
                        ) : (
                            liveDownloads.map((item) => {
                                const retrying = retryingIds.includes(item.id);
                                const isActive = item.status === 'queued' || item.status === 'processing' || retrying;

                                return (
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
                                        <td className="px-3 py-3 text-[13px] text-ink-muted">{requesterLabel(item)}</td>
                                        <td className="px-3 py-3 text-[13px] text-ink-muted">
                                            {platformLabel(item.platform_slug)}
                                        </td>
                                        <td className="px-3 py-3 text-[13px] text-ink-muted">{item.requested_via}</td>
                                        <td className="px-3 py-3">
                                            {isActive ? (
                                                <DownloadProgressInline item={item} retrying={retrying} />
                                            ) : (
                                                <StatusPill status={item.status} />
                                            )}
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
                                                    className="inline-flex items-center gap-1 text-ink-muted hover:text-ink"
                                                >
                                                    <IconEye className="h-3.5 w-3.5" />
                                                    <span>Inspect</span>
                                                </Link>
                                                {item.status === 'failed' && !retrying && (
                                                    <button
                                                        type="button"
                                                        onClick={() => handleRetry(item.id)}
                                                        className="inline-flex items-center gap-1 text-accent hover:text-accent-hover"
                                                    >
                                                        <IconRefresh className="h-3.5 w-3.5" />
                                                        <span>Retry</span>
                                                    </button>
                                                )}
                                                {item.status === 'completed' && item.file_path && (
                                                    <a
                                                        href={`/admin/downloads/${item.id}/file`}
                                                        className="inline-flex items-center gap-1 text-accent hover:text-accent-hover"
                                                    >
                                                        <IconDownload className="h-3.5 w-3.5" />
                                                        <span>File</span>
                                                    </a>
                                                )}
                                                <button
                                                    type="button"
                                                    onClick={() => setPendingDelete(item)}
                                                    className="inline-flex items-center gap-1 text-danger hover:opacity-80"
                                                >
                                                    <IconTrash className="h-3.5 w-3.5" />
                                                    <span>Delete</span>
                                                </button>
                                            </div>
                                        </td>
                                    </tr>
                                );
                            })
                        )}
                    </tbody>
                </table>
            </div>

            <div className="mt-5 divide-y divide-border border-y border-border md:hidden">
                {liveDownloads.length === 0 ? (
                    <p className="py-8 text-center text-[15px] text-ink-muted">
                        No downloads match the current filters.
                    </p>
                ) : (
                    liveDownloads.map((item) => {
                        const retrying = retryingIds.includes(item.id);
                        const isActive = item.status === 'queued' || item.status === 'processing' || retrying;

                        return (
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
                                    {isActive ? (
                                        <div className="mt-2">
                                            <DownloadProgressInline item={item} retrying={retrying} />
                                        </div>
                                    ) : (
                                        <div className="mt-1 flex flex-wrap items-center gap-2 text-[13px] text-ink-muted tabular-nums">
                                            <StatusPill status={item.status} />
                                            <span>{requesterLabel(item)}</span>
                                            <span>{platformLabel(item.platform_slug)}</span>
                                            <span>{formatBytes(item.file_size_bytes)}</span>
                                        </div>
                                    )}
                                    <div className="mt-2 flex items-center gap-4 text-[13px] font-medium">
                                        <Link
                                            href={`/admin/downloads/${item.id}`}
                                            className="inline-flex items-center gap-1 text-ink-muted"
                                        >
                                            <IconEye className="h-3.5 w-3.5" />
                                            <span>Inspect</span>
                                        </Link>
                                        {item.status === 'failed' && !retrying && (
                                            <button
                                                type="button"
                                                onClick={() => handleRetry(item.id)}
                                                className="inline-flex items-center gap-1 text-accent"
                                            >
                                                <IconRefresh className="h-3.5 w-3.5" />
                                                <span>Retry</span>
                                            </button>
                                        )}
                                        {item.status === 'completed' && item.file_path && (
                                            <a
                                                href={`/admin/downloads/${item.id}/file`}
                                                className="inline-flex items-center gap-1 text-accent"
                                            >
                                                <IconDownload className="h-3.5 w-3.5" />
                                                <span>File</span>
                                            </a>
                                        )}
                                        <button
                                            type="button"
                                            onClick={() => setPendingDelete(item)}
                                            className="inline-flex items-center gap-1 text-danger"
                                        >
                                            <IconTrash className="h-3.5 w-3.5" />
                                            <span>Delete</span>
                                        </button>
                                    </div>
                                </div>
                            </div>
                        );
                    })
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

            {pendingDelete && (
                <div
                    className="fixed inset-0 z-50 flex items-center justify-center p-4"
                    role="dialog"
                    aria-modal="true"
                    aria-labelledby="delete-dialog-title"
                >
                    <div
                        className="fixed inset-0 bg-ink/40 transition-opacity duration-150"
                        onClick={() => {
                            if (!deleting) {
                                setPendingDelete(null);
                            }
                        }}
                    />
                    <div className="retro-panel relative z-10 w-full max-w-sm rounded-[6px] p-5">
                        <h2 id="delete-dialog-title" className="font-display text-[18px] font-semibold text-ink">
                            Delete download?
                        </h2>
                        <p className="mt-2 truncate text-[14px] font-medium text-ink">
                            {pendingDelete.title || pendingDelete.source_url}
                        </p>
                        <p className="mt-1 text-[13px] text-ink-muted">
                            This will remove the stored video file from disk.
                        </p>
                        <div className="mt-5 flex justify-end gap-2.5">
                            <button
                                type="button"
                                disabled={deleting}
                                onClick={() => setPendingDelete(null)}
                                className="rounded-[4px] border border-border bg-surface px-3.5 py-2 text-[14px] font-medium text-ink transition-colors duration-150 hover:bg-surface-subtle disabled:opacity-50"
                            >
                                Cancel
                            </button>
                            <button
                                type="button"
                                disabled={deleting}
                                onClick={confirmDelete}
                                className="retro-btn rounded-[4px] border border-danger bg-danger px-4 py-2 text-[14px] font-medium text-on-accent hover:opacity-90 disabled:opacity-60"
                            >
                                {deleting ? 'Deleting...' : 'Delete'}
                            </button>
                        </div>
                    </div>
                </div>
            )}
        </AdminLayout>
    );
}
