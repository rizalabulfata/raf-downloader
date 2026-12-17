import { Form, Link, router } from '@inertiajs/react';
import { useEffect, useState } from 'react';

import DownloadProgressInline from '@/components/DownloadProgressInline';
import { IconArrowLeft, IconDownload, IconRefresh, IconTrash } from '@/components/Icons';
import StatusPill from '@/components/StatusPill';
import { formatBytes, formatDateTime, formatDuration, platformLabel, requesterLabel } from '@/components/format';
import { useDownloadPolling } from '@/components/useDownloadPolling';
import AdminLayout from '@/layouts/AdminLayout';
import type { Download } from '@/types';

interface DownloadShowProps {
    download: Download;
}

export default function DownloadShow({ download }: DownloadShowProps) {
    const { downloads: liveDownloads, announcement } = useDownloadPolling([download], true);
    const live = liveDownloads[0] ?? download;
    const [retrying, setRetrying] = useState(false);
    const [confirmingDelete, setConfirmingDelete] = useState(false);
    const [deleting, setDeleting] = useState(false);

    useEffect(() => {
        if (!confirmingDelete) {
            return;
        }
        const onKeyDown = (e: KeyboardEvent) => {
            if (e.key === 'Escape' && !deleting) {
                setConfirmingDelete(false);
            }
        };
        window.addEventListener('keydown', onKeyDown);
        return () => window.removeEventListener('keydown', onKeyDown);
    }, [confirmingDelete, deleting]);

    const isActive = live.status === 'queued' || live.status === 'processing' || retrying;
    const progress = retrying ? 0 : Math.max(0, Math.min(100, live.progress ?? 0));

    const handleRetry = () => {
        if (retrying) {
            return;
        }
        setRetrying(true);
        router.post(
            `/admin/downloads/${live.id}/retry`,
            {},
            {
                preserveScroll: true,
                onFinish: () => setRetrying(false),
            },
        );
    };

    const handleDelete = () => {
        if (deleting) {
            return;
        }
        setDeleting(true);
        router.delete(`/admin/downloads/${live.id}`, {
            onFinish: () => {
                setDeleting(false);
                setConfirmingDelete(false);
            },
        });
    };

    return (
        <AdminLayout title={`Download #${live.id}`}>
            <div className="sr-only" aria-live="polite">
                {announcement}
            </div>

            <div className="flex flex-col gap-4 sm:flex-row sm:items-center sm:justify-between">
                <div>
                    <Link
                        href="/admin/downloads"
                        className="inline-flex items-center gap-1.5 text-[14px] font-medium text-ink-muted transition-colors duration-150 hover:text-ink"
                    >
                        <IconArrowLeft className="h-4 w-4" />
                        <span>Back to downloads</span>
                    </Link>
                    <h1 className="font-display mt-2 text-[28px] leading-tight font-semibold tracking-[-0.025em] text-ink">
                        {live.title || `Download #${live.id}`}
                    </h1>
                </div>

                <div className="flex flex-wrap items-center gap-2">
                    {live.status === 'completed' && live.file_path && (
                        <a
                            href={`/admin/downloads/${live.id}/file`}
                            className="retro-btn inline-flex items-center gap-1.5 rounded-[4px] border border-accent bg-accent px-4 py-2 text-[14px] font-medium text-on-accent hover:bg-accent-hover"
                        >
                            <IconDownload className="h-4 w-4" />
                            <span>Download file</span>
                        </a>
                    )}
                    {live.status === 'completed' && !live.delivered_at && live.delivery_error && (
                        <Form action={`/admin/downloads/${live.id}/retry`} method="post">
                            {({ processing }) => (
                                <button
                                    type="submit"
                                    disabled={processing}
                                    className="inline-flex items-center gap-1.5 rounded-[4px] border border-border bg-surface px-4 py-2 text-[14px] font-medium text-accent transition-colors duration-150 hover:bg-surface-subtle disabled:opacity-60"
                                >
                                    <IconRefresh className="h-4 w-4" />
                                    <span>Retry delivery</span>
                                </button>
                            )}
                        </Form>
                    )}
                    {live.status === 'failed' && !retrying && (
                        <button
                            type="button"
                            onClick={handleRetry}
                            className="retro-btn inline-flex items-center gap-1.5 rounded-[4px] border border-accent bg-accent px-4 py-2 text-[14px] font-medium text-on-accent hover:bg-accent-hover"
                        >
                            <IconRefresh className="h-4 w-4" />
                            <span>Retry download</span>
                        </button>
                    )}
                    <button
                        type="button"
                        onClick={() => setConfirmingDelete(true)}
                        className="inline-flex items-center gap-1.5 rounded-[4px] border border-border bg-surface px-4 py-2 text-[14px] font-medium text-danger transition-colors duration-150 hover:bg-surface-subtle"
                    >
                        <IconTrash className="h-4 w-4" />
                        <span>Delete</span>
                    </button>
                </div>
            </div>

            <div className="mt-6 grid grid-cols-1 items-start gap-6 lg:grid-cols-[200px_1fr]">
                <div className="relative mx-auto w-44 overflow-hidden rounded-[4px] border border-border bg-surface-subtle shadow-[3px_3px_0_var(--shadow-ink)] lg:mx-0 lg:w-full">
                    <div className="aspect-[9/16]">
                        {isActive ? (
                            <div className="flex h-full w-full flex-col items-center justify-center gap-2.5 p-4 text-center">
                                <svg
                                    viewBox="0 0 40 40"
                                    className="reel-spin h-10 w-10 text-ink-muted"
                                    fill="none"
                                    aria-hidden="true"
                                >
                                    <circle cx="20" cy="20" r="17" stroke="currentColor" strokeWidth="2" />
                                    <circle cx="20" cy="20" r="5" stroke="currentColor" strokeWidth="2" />
                                    <circle cx="20" cy="9" r="2.2" fill="currentColor" />
                                    <circle cx="29.5" cy="25.5" r="2.2" fill="currentColor" />
                                    <circle cx="10.5" cy="25.5" r="2.2" fill="currentColor" />
                                </svg>
                                {!retrying && live.status === 'processing' && progress > 0 && (
                                    <span className="text-[20px] font-semibold text-ink tabular-nums">{progress}%</span>
                                )}
                                <span className="text-[13px] font-medium text-ink-muted">
                                    {retrying
                                        ? 'Re-queueing...'
                                        : live.status === 'queued'
                                          ? 'Queued'
                                          : progress >= 95
                                            ? 'Merging...'
                                            : progress > 0
                                              ? 'Downloading...'
                                              : 'Fetching...'}
                                </span>
                            </div>
                        ) : live.thumbnail_path ? (
                            <img
                                src={`/downloads/${live.id}/thumbnail`}
                                alt={live.title || `Download #${live.id}`}
                                className="h-full w-full object-cover"
                            />
                        ) : (
                            <div className="flex h-full w-full items-center justify-center p-4 text-center text-[13px] text-ink-muted">
                                No thumbnail
                            </div>
                        )}
                    </div>

                    {isActive && (
                        <div className="absolute inset-x-0 bottom-0 h-1.5 overflow-hidden bg-border">
                            {progress > 0 ? (
                                <div
                                    className="brand-progress h-full transition-[width] duration-300"
                                    style={{ width: `${progress}%` }}
                                />
                            ) : (
                                <div className="safelight-bar brand-progress h-full w-1/3" />
                            )}
                        </div>
                    )}
                </div>

                <section className="retro-panel rounded-[6px]">
                    <dl className="divide-y divide-border text-[15px]">
                        <div className="grid grid-cols-1 gap-1 px-5 py-3.5 sm:grid-cols-3">
                            <dt className="text-[14px] font-medium text-ink-muted">Status</dt>
                            <dd className="sm:col-span-2">
                                {isActive ? (
                                    <div className="max-w-xs">
                                        <DownloadProgressInline item={live} retrying={retrying} />
                                    </div>
                                ) : (
                                    <StatusPill status={live.status} />
                                )}
                            </dd>
                        </div>
                        <div className="grid grid-cols-1 gap-1 px-5 py-3.5 sm:grid-cols-3">
                            <dt className="text-[14px] font-medium text-ink-muted">Platform</dt>
                            <dd className="sm:col-span-2">{platformLabel(live.platform_slug)}</dd>
                        </div>
                        <div className="grid grid-cols-1 gap-1 px-5 py-3.5 sm:grid-cols-3">
                            <dt className="text-[14px] font-medium text-ink-muted">Source URL</dt>
                            <dd className="break-all sm:col-span-2">
                                <code className="text-[13px] text-ink">{live.source_url}</code>
                            </dd>
                        </div>
                        <div className="grid grid-cols-1 gap-1 px-5 py-3.5 sm:grid-cols-3">
                            <dt className="text-[14px] font-medium text-ink-muted">Author</dt>
                            <dd className="sm:col-span-2">{live.author_handle || '-'}</dd>
                        </div>
                        <div className="grid grid-cols-1 gap-1 px-5 py-3.5 sm:grid-cols-3">
                            <dt className="text-[14px] font-medium text-ink-muted">Duration and size</dt>
                            <dd className="tabular-nums sm:col-span-2">
                                {formatDuration(live.duration_seconds)} / {formatBytes(live.file_size_bytes)}
                                {live.mime_type ? ` (${live.mime_type})` : ''}
                            </dd>
                        </div>
                        <div className="grid grid-cols-1 gap-1 px-5 py-3.5 sm:grid-cols-3">
                            <dt className="text-[14px] font-medium text-ink-muted">Requested via</dt>
                            <dd className="sm:col-span-2">{live.requested_via}</dd>
                        </div>
                        <div className="grid grid-cols-1 gap-1 px-5 py-3.5 sm:grid-cols-3">
                            <dt className="text-[14px] font-medium text-ink-muted">Requested by</dt>
                            <dd className="sm:col-span-2">
                                {requesterLabel(live)}
                                {live.user?.email ? ` (${live.user.email})` : ''}
                                {live.telegram_user ? ` (ID ${live.telegram_user.telegram_id})` : ''}
                            </dd>
                        </div>
                        <div className="grid grid-cols-1 gap-1 px-5 py-3.5 sm:grid-cols-3">
                            <dt className="text-[14px] font-medium text-ink-muted">Timestamps</dt>
                            <dd className="text-[13px] text-ink-muted tabular-nums sm:col-span-2">
                                Created {formatDateTime(live.created_at)} | Completed{' '}
                                {formatDateTime(live.completed_at)} | Expires {formatDateTime(live.expires_at)}
                            </dd>
                        </div>
                        {live.error_message && !isActive && (
                            <div className="grid grid-cols-1 gap-1 px-5 py-3.5 sm:grid-cols-3">
                                <dt className="text-[14px] font-medium text-danger">Error</dt>
                                <dd className="text-[14px] whitespace-pre-wrap text-danger sm:col-span-2">
                                    {live.error_message}
                                </dd>
                            </div>
                        )}
                    </dl>
                </section>
            </div>

            {confirmingDelete && (
                <div
                    className="fixed inset-0 z-50 flex items-center justify-center p-4"
                    role="dialog"
                    aria-modal="true"
                    aria-labelledby="detail-delete-title"
                >
                    <div
                        className="fixed inset-0 bg-ink/40 transition-opacity duration-150"
                        onClick={() => {
                            if (!deleting) {
                                setConfirmingDelete(false);
                            }
                        }}
                    />
                    <div className="retro-panel relative z-10 w-full max-w-sm rounded-[6px] p-5">
                        <h2 id="detail-delete-title" className="font-display text-[18px] font-semibold text-ink">
                            Delete download?
                        </h2>
                        <p className="mt-2 truncate text-[14px] font-medium text-ink">
                            {live.title || live.source_url}
                        </p>
                        <p className="mt-1 text-[13px] text-ink-muted">
                            This will remove the stored video file from disk.
                        </p>
                        <div className="mt-5 flex justify-end gap-2.5">
                            <button
                                type="button"
                                disabled={deleting}
                                onClick={() => setConfirmingDelete(false)}
                                className="rounded-[4px] border border-border bg-surface px-3.5 py-2 text-[14px] font-medium text-ink transition-colors duration-150 hover:bg-surface-subtle disabled:opacity-50"
                            >
                                Cancel
                            </button>
                            <button
                                type="button"
                                disabled={deleting}
                                onClick={handleDelete}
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
