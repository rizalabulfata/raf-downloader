import { router } from '@inertiajs/react';
import { useState } from 'react';

import { formatBytes, formatDateTime, platformLabel } from '@/components/format';
import type { Download } from '@/types';

interface VideoFrameProps {
    download: Download;
    onRetry?: (download: Download) => void;
    retrying?: boolean;
}

function isDownloadExpired(download: Download): boolean {
    if (download.status !== 'completed') {
        return false;
    }
    if (!download.file_path) {
        return true;
    }
    if (download.expires_at && new Date(download.expires_at).getTime() <= Date.now()) {
        return true;
    }
    return false;
}

export default function VideoFrame({ download, onRetry, retrying = false }: VideoFrameProps) {
    const [thumbLoaded, setThumbLoaded] = useState(false);
    const [thumbErrored, setThumbErrored] = useState(false);
    const [localRetrying, setLocalRetrying] = useState(false);

    const expired = isDownloadExpired(download);
    const isActive = download.status === 'queued' || download.status === 'processing';
    const isFailed = download.status === 'failed';
    const isCompleted = download.status === 'completed' && !expired;
    const hasThumbnail = Boolean(download.thumbnail_path) && !thumbErrored;

    const handleRetry = () => {
        if (onRetry) {
            onRetry(download);
            return;
        }
        setLocalRetrying(true);
        router.post(
            `/downloads/${download.id}/retry`,
            {},
            {
                preserveScroll: true,
                onFinish: () => setLocalRetrying(false),
            },
        );
    };

    const busy = retrying || localRetrying;

    return (
        <article className="flex flex-col">
            <div className="relative aspect-[9/16] overflow-hidden rounded-[4px] border border-border bg-surface-subtle shadow-[3px_3px_0_var(--shadow-ink)]">
                {hasThumbnail ? (
                    <img
                        src={`/downloads/${download.id}/thumbnail`}
                        alt={download.title || 'Video thumbnail'}
                        loading="lazy"
                        onLoad={() => setThumbLoaded(true)}
                        onError={() => setThumbErrored(true)}
                        className={`h-full w-full object-cover frame-developing ${thumbLoaded ? 'frame-developed' : ''}`}
                    />
                ) : (
                    <div className="flex h-full w-full flex-col justify-between p-3.5">
                        <span className="text-[13px] font-medium text-ink-muted">
                            {platformLabel(download.platform_slug)}
                        </span>

                        <div className="space-y-1.5">
                            {isActive && (
                                <>
                                    <p className="text-[14px] font-medium text-ink">
                                        {download.status === 'queued' ? 'Queued' : 'Processing'}
                                    </p>
                                    <p className="truncate text-[13px] text-ink-muted">{download.source_url}</p>
                                </>
                            )}
                            {isFailed && (
                                <>
                                    <p className="text-[14px] font-medium text-danger">Download failed</p>
                                    <p className="line-clamp-3 text-[13px] text-ink-muted">
                                        {download.error_message || 'Could not extract media from this link.'}
                                    </p>
                                </>
                            )}
                            {expired && (
                                <>
                                    <p className="text-[14px] font-medium text-ink">File removed</p>
                                    <p className="text-[13px] text-ink-muted">Retention window ended.</p>
                                </>
                            )}
                            {isCompleted && (
                                <p className="line-clamp-3 text-[14px] font-medium text-ink">
                                    {download.title || download.source_url}
                                </p>
                            )}
                        </div>
                    </div>
                )}

                {isActive && (
                    <div
                        className="absolute inset-x-0 bottom-0 h-1.5 overflow-hidden bg-border"
                        role="progressbar"
                        aria-label={download.status === 'queued' ? 'Queued' : 'Processing'}
                    >
                        <div className="safelight-bar h-full w-1/3 bg-safelight" />
                    </div>
                )}
            </div>

            <div className="mt-2.5 flex flex-col gap-1.5">
                <p className="truncate text-[14px] font-medium text-ink" title={download.title || download.source_url}>
                    {download.title || platformLabel(download.platform_slug)}
                </p>

                <div className="flex flex-wrap items-center gap-x-2 gap-y-0.5 text-[13px] text-ink-muted tabular-nums">
                    <span>{platformLabel(download.platform_slug)}</span>
                    {isCompleted && download.file_size_bytes ? (
                        <>
                            <span aria-hidden="true">·</span>
                            <span>{formatBytes(download.file_size_bytes)}</span>
                        </>
                    ) : null}
                    {isCompleted && download.expires_at ? (
                        <>
                            <span aria-hidden="true">·</span>
                            <span>Expires {formatDateTime(download.expires_at)}</span>
                        </>
                    ) : null}
                </div>

                {isCompleted && (
                    <a
                        href={`/downloads/${download.id}/file`}
                        download
                        className="retro-btn mt-1 inline-flex items-center justify-center rounded-[4px] border border-accent bg-accent px-3.5 py-2 text-[14px] font-medium text-on-accent hover:bg-accent-hover"
                    >
                        Save video
                    </a>
                )}

                {isFailed && (
                    <button
                        type="button"
                        onClick={handleRetry}
                        disabled={busy}
                        className="retro-btn mt-1 inline-flex items-center justify-center rounded-[4px] border border-border bg-surface px-3.5 py-2 text-[14px] font-medium text-ink hover:bg-surface-subtle disabled:opacity-60"
                    >
                        {busy ? 'Retrying...' : 'Try again'}
                    </button>
                )}

                {expired && (
                    <button
                        type="button"
                        onClick={handleRetry}
                        disabled={busy}
                        className="retro-btn mt-1 inline-flex items-center justify-center rounded-[4px] border border-border bg-surface px-3.5 py-2 text-[14px] font-medium text-ink hover:bg-surface-subtle disabled:opacity-60"
                    >
                        {busy ? 'Queueing...' : 'Download again'}
                    </button>
                )}
            </div>
        </article>
    );
}
