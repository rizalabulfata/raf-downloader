import { Form, Link } from '@inertiajs/react';

import StatusPill from '@/components/StatusPill';
import { formatBytes, formatDateTime, formatDuration, platformLabel } from '@/components/format';
import AdminLayout from '@/layouts/AdminLayout';
import type { Download } from '@/types';

interface DownloadShowProps {
    download: Download;
}

export default function DownloadShow({ download }: DownloadShowProps) {
    return (
        <AdminLayout title={`Download #${download.id}`}>
            <div className="flex flex-col gap-4 sm:flex-row sm:items-center sm:justify-between">
                <div>
                    <Link
                        href="/admin/downloads"
                        className="text-[14px] font-medium text-ink-muted transition-colors duration-150 hover:text-ink"
                    >
                        Back to downloads
                    </Link>
                    <h1 className="font-display mt-2 text-[28px] leading-tight font-semibold tracking-[-0.025em] text-ink">
                        {download.title || `Download #${download.id}`}
                    </h1>
                </div>

                <div className="flex flex-wrap items-center gap-2">
                    {download.status === 'completed' && download.file_path && (
                        <a
                            href={`/admin/downloads/${download.id}/file`}
                            className="retro-btn rounded-[4px] border border-accent bg-accent px-4 py-2 text-[14px] font-medium text-on-accent hover:bg-accent-hover"
                        >
                            Download file
                        </a>
                    )}
                    {download.status === 'completed' && !download.delivered_at && download.delivery_error && (
                        <Form action={`/admin/downloads/${download.id}/retry`} method="post">
                            {({ processing }) => (
                                <button
                                    type="submit"
                                    disabled={processing}
                                    className="rounded-[4px] border border-border bg-surface px-4 py-2 text-[14px] font-medium text-accent transition-colors duration-150 hover:bg-surface-subtle disabled:opacity-60"
                                >
                                    Retry delivery
                                </button>
                            )}
                        </Form>
                    )}
                    {download.status === 'failed' && (
                        <Form action={`/admin/downloads/${download.id}/retry`} method="post">
                            {({ processing }) => (
                                <button
                                    type="submit"
                                    disabled={processing}
                                    className="retro-btn rounded-[4px] border border-accent bg-accent px-4 py-2 text-[14px] font-medium text-on-accent hover:bg-accent-hover disabled:opacity-60"
                                >
                                    Retry download
                                </button>
                            )}
                        </Form>
                    )}
                    <Form action={`/admin/downloads/${download.id}`} method="delete">
                        {({ processing }) => (
                            <button
                                type="submit"
                                disabled={processing}
                                className="rounded-[4px] border border-border bg-surface px-4 py-2 text-[14px] font-medium text-status-failed transition-colors duration-150 hover:bg-surface-subtle disabled:opacity-60"
                            >
                                Delete
                            </button>
                        )}
                    </Form>
                </div>
            </div>

            <div className="mt-6 grid grid-cols-1 items-start gap-6 lg:grid-cols-[200px_1fr]">
                <div className="mx-auto w-44 overflow-hidden rounded-[4px] border border-border bg-surface-subtle shadow-[3px_3px_0_var(--shadow-ink)] lg:mx-0 lg:w-full">
                    <div className="aspect-[9/16]">
                        {download.thumbnail_path ? (
                            <img
                                src={`/downloads/${download.id}/thumbnail`}
                                alt={download.title || `Download #${download.id}`}
                                className="h-full w-full object-cover"
                            />
                        ) : (
                            <div className="flex h-full w-full items-center justify-center p-4 text-center text-[13px] text-ink-muted">
                                No thumbnail
                            </div>
                        )}
                    </div>
                </div>

                <section className="retro-panel rounded-[6px]">
                    <dl className="divide-y divide-border text-[15px]">
                        <div className="grid grid-cols-1 gap-1 px-5 py-3.5 sm:grid-cols-3">
                            <dt className="text-[14px] font-medium text-ink-muted">Status</dt>
                            <dd className="sm:col-span-2">
                                <StatusPill status={download.status} />
                            </dd>
                        </div>
                        <div className="grid grid-cols-1 gap-1 px-5 py-3.5 sm:grid-cols-3">
                            <dt className="text-[14px] font-medium text-ink-muted">Platform</dt>
                            <dd className="sm:col-span-2">{platformLabel(download.platform_slug)}</dd>
                        </div>
                        <div className="grid grid-cols-1 gap-1 px-5 py-3.5 sm:grid-cols-3">
                            <dt className="text-[14px] font-medium text-ink-muted">Source URL</dt>
                            <dd className="break-all sm:col-span-2">
                                <code className="text-[13px] text-ink">{download.source_url}</code>
                            </dd>
                        </div>
                        <div className="grid grid-cols-1 gap-1 px-5 py-3.5 sm:grid-cols-3">
                            <dt className="text-[14px] font-medium text-ink-muted">Author</dt>
                            <dd className="sm:col-span-2">{download.author_handle || '-'}</dd>
                        </div>
                        <div className="grid grid-cols-1 gap-1 px-5 py-3.5 sm:grid-cols-3">
                            <dt className="text-[14px] font-medium text-ink-muted">Duration and size</dt>
                            <dd className="tabular-nums sm:col-span-2">
                                {formatDuration(download.duration_seconds)} / {formatBytes(download.file_size_bytes)}
                                {download.mime_type ? ` (${download.mime_type})` : ''}
                            </dd>
                        </div>
                        <div className="grid grid-cols-1 gap-1 px-5 py-3.5 sm:grid-cols-3">
                            <dt className="text-[14px] font-medium text-ink-muted">Requested via</dt>
                            <dd className="sm:col-span-2">{download.requested_via}</dd>
                        </div>
                        <div className="grid grid-cols-1 gap-1 px-5 py-3.5 sm:grid-cols-3">
                            <dt className="text-[14px] font-medium text-ink-muted">Timestamps</dt>
                            <dd className="text-[13px] text-ink-muted tabular-nums sm:col-span-2">
                                Created {formatDateTime(download.created_at)} | Completed{' '}
                                {formatDateTime(download.completed_at)} | Expires {formatDateTime(download.expires_at)}
                            </dd>
                        </div>
                        {download.error_message && (
                            <div className="grid grid-cols-1 gap-1 px-5 py-3.5 sm:grid-cols-3">
                                <dt className="text-[14px] font-medium text-status-failed">Error</dt>
                                <dd className="text-[14px] whitespace-pre-wrap text-status-failed sm:col-span-2">
                                    {download.error_message}
                                </dd>
                            </div>
                        )}
                    </dl>
                </section>
            </div>
        </AdminLayout>
    );
}
