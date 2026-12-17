import { router } from '@inertiajs/react';
import { useState } from 'react';

import { IconDownload, IconRefresh, IconTrash } from '@/components/Icons';
import { formatBytes, formatDateTime, platformLabel } from '@/components/format';
import type { Download } from '@/types';

interface VideoFrameProps {
    download: Download;
    onRetry?: (download: Download) => void;
    retrying?: boolean;
    selectable?: boolean;
    selected?: boolean;
    onToggleSelect?: (id: number) => void;
    canDelete?: boolean;
    confirmDelete?: boolean;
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

export default function VideoFrame({
    download,
    onRetry,
    retrying = false,
    selectable = false,
    selected = false,
    onToggleSelect,
    canDelete = false,
    confirmDelete = true,
}: VideoFrameProps) {
    const [thumbLoaded, setThumbLoaded] = useState(false);
    const [thumbErrored, setThumbErrored] = useState(false);
    const [localRetrying, setLocalRetrying] = useState(false);
    const [confirmingDelete, setConfirmingDelete] = useState(false);
    const [deleting, setDeleting] = useState(false);

    const expired = isDownloadExpired(download);
    const isActive = download.status === 'queued' || download.status === 'processing';
    const busy = retrying || localRetrying;
    const showProgress = isActive || busy;
    const isFailed = !busy && download.status === 'failed';
    const isCompleted = !busy && download.status === 'completed' && !expired;
    const hasThumbnail = !showProgress && Boolean(download.thumbnail_path) && !thumbErrored;
    const progress = busy ? 0 : Math.max(0, Math.min(100, download.progress ?? 0));

    let stageTitle = 'Processing...';
    let stageDetail = download.source_url;
    if (busy) {
        stageTitle = 'Re-queueing...';
        stageDetail = 'Sending back to download queue';
    } else if (download.status === 'queued') {
        stageTitle = 'Queued';
        stageDetail = 'Waiting for worker...';
    } else if (progress >= 95) {
        stageTitle = 'Merging audio & video...';
    } else if (progress > 0) {
        stageTitle = 'Downloading...';
    } else {
        stageTitle = 'Fetching video...';
        stageDetail = 'Reading media streams';
    }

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

    const performDelete = () => {
        setDeleting(true);
        router.delete(`/downloads/${download.id}`, {
            preserveScroll: true,
            onFinish: () => {
                setDeleting(false);
                setConfirmingDelete(false);
            },
        });
    };

    const handleDeleteClick = () => {
        if (confirmDelete && !confirmingDelete) {
            setConfirmingDelete(true);
            return;
        }
        performDelete();
    };

    return (
        <article className="flex flex-col">
            <div
                className={`relative aspect-[9/16] overflow-hidden rounded-[4px] border bg-surface-subtle shadow-[3px_3px_0_var(--shadow-ink)] ${
                    selected ? 'border-accent ring-2 ring-accent/40' : 'border-border'
                }`}
            >
                {selectable && onToggleSelect && (
                    <label
                        className="absolute top-2 left-2 z-10 inline-flex h-7 w-7 cursor-pointer items-center justify-center rounded-[3px] border border-border bg-surface/95 shadow-[1px_1px_0_var(--shadow-ink)]"
                        aria-label={`Select ${download.title || `download ${download.id}`}`}
                    >
                        <input
                            type="checkbox"
                            checked={selected}
                            onChange={() => onToggleSelect(download.id)}
                            className="h-4 w-4 accent-accent"
                        />
                    </label>
                )}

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
                    <div className="flex h-full w-full flex-col justify-between p-2.5 sm:p-3.5">
                        <span
                            className={`text-[12px] font-medium text-ink-muted sm:text-[13px] ${selectable ? 'pl-8' : ''}`}
                        >
                            {platformLabel(download.platform_slug)}
                        </span>

                        {showProgress && (
                            <div className="flex flex-col items-center justify-center gap-2 py-2 text-center">
                                <svg
                                    viewBox="0 0 40 40"
                                    className="reel-spin h-9 w-9 text-ink-muted sm:h-11 sm:w-11"
                                    fill="none"
                                    aria-hidden="true"
                                >
                                    <circle cx="20" cy="20" r="17" stroke="currentColor" strokeWidth="2" />
                                    <circle cx="20" cy="20" r="5" stroke="currentColor" strokeWidth="2" />
                                    <circle cx="20" cy="9" r="2.2" fill="currentColor" />
                                    <circle cx="29.5" cy="25.5" r="2.2" fill="currentColor" />
                                    <circle cx="10.5" cy="25.5" r="2.2" fill="currentColor" />
                                </svg>
                                {!busy && download.status === 'processing' && progress > 0 && (
                                    <span className="text-[18px] font-semibold tracking-tight text-ink tabular-nums sm:text-[22px]">
                                        {progress}%
                                    </span>
                                )}
                            </div>
                        )}

                        <div className="space-y-1">
                            {showProgress && (
                                <>
                                    <p className="flex items-center gap-1.5 text-[13px] font-medium text-ink sm:text-[14px]">
                                        <span
                                            className="h-2 w-2 shrink-0 animate-pulse rounded-full bg-safelight"
                                            aria-hidden="true"
                                        />
                                        <span>{stageTitle}</span>
                                    </p>
                                    <p className="truncate text-[12px] text-ink-muted sm:text-[13px]">{stageDetail}</p>
                                </>
                            )}
                            {isFailed && (
                                <>
                                    <p className="text-[13px] font-medium text-danger sm:text-[14px]">
                                        Download failed
                                    </p>
                                    <p className="line-clamp-3 text-[12px] text-ink-muted sm:text-[13px]">
                                        {download.error_message || 'Could not extract media from this link.'}
                                    </p>
                                </>
                            )}
                            {!busy && expired && (
                                <>
                                    <p className="text-[13px] font-medium text-ink sm:text-[14px]">File removed</p>
                                    <p className="text-[12px] text-ink-muted sm:text-[13px]">Retention window ended.</p>
                                </>
                            )}
                            {isCompleted && (
                                <p className="line-clamp-3 text-[13px] font-medium text-ink sm:text-[14px]">
                                    {download.title || download.source_url}
                                </p>
                            )}
                        </div>
                    </div>
                )}

                {showProgress && (
                    <div
                        className="absolute inset-x-0 bottom-0 h-1.5 overflow-hidden bg-border"
                        role="progressbar"
                        aria-valuemin={0}
                        aria-valuemax={100}
                        aria-valuenow={progress > 0 ? progress : undefined}
                        aria-label={stageTitle}
                    >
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

            <div className="mt-2.5 flex flex-col gap-1.5">
                <p
                    className="truncate text-[13px] font-medium text-ink sm:text-[14px]"
                    title={download.title || download.source_url}
                >
                    {download.title || platformLabel(download.platform_slug)}
                </p>

                <div className="flex flex-wrap items-center gap-x-1.5 gap-y-0.5 text-[12px] text-ink-muted tabular-nums sm:gap-x-2 sm:text-[13px]">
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
                            <span className="truncate">Expires {formatDateTime(download.expires_at)}</span>
                        </>
                    ) : null}
                </div>

                {isCompleted && (
                    <a
                        href={`/downloads/${download.id}/file`}
                        download
                        className="retro-btn mt-1 inline-flex min-h-[40px] items-center justify-center gap-1.5 rounded-[4px] border border-accent bg-accent px-3 py-2 text-[13px] font-medium text-on-accent hover:bg-accent-hover sm:text-[14px]"
                    >
                        <IconDownload className="h-4 w-4" />
                        <span>Save video</span>
                    </a>
                )}

                {isFailed && (
                    <button
                        type="button"
                        onClick={handleRetry}
                        disabled={busy}
                        className="retro-btn mt-1 inline-flex min-h-[40px] items-center justify-center gap-1.5 rounded-[4px] border border-border bg-surface px-3 py-2 text-[13px] font-medium text-ink hover:bg-surface-subtle disabled:opacity-60 sm:text-[14px]"
                    >
                        <IconRefresh className="h-4 w-4" />
                        <span>{busy ? 'Retrying...' : 'Try again'}</span>
                    </button>
                )}

                {!busy && expired && (
                    <button
                        type="button"
                        onClick={handleRetry}
                        disabled={busy}
                        className="retro-btn mt-1 inline-flex min-h-[40px] items-center justify-center gap-1.5 rounded-[4px] border border-border bg-surface px-3 py-2 text-[13px] font-medium text-ink hover:bg-surface-subtle disabled:opacity-60 sm:text-[14px]"
                    >
                        <IconRefresh className="h-4 w-4" />
                        <span>Download again</span>
                    </button>
                )}

                {canDelete &&
                    (confirmingDelete ? (
                        <div className="mt-1 flex gap-1.5">
                            <button
                                type="button"
                                onClick={performDelete}
                                disabled={deleting}
                                className="flex-1 rounded-[4px] border border-danger bg-danger px-2.5 py-1.5 text-[12px] font-medium text-on-accent transition-colors duration-150 hover:opacity-90 disabled:opacity-60 sm:text-[13px]"
                            >
                                {deleting ? 'Deleting...' : 'Confirm'}
                            </button>
                            <button
                                type="button"
                                onClick={() => setConfirmingDelete(false)}
                                disabled={deleting}
                                className="rounded-[4px] border border-border bg-surface px-2.5 py-1.5 text-[12px] font-medium text-ink-muted hover:text-ink sm:text-[13px]"
                            >
                                Cancel
                            </button>
                        </div>
                    ) : (
                        <button
                            type="button"
                            onClick={handleDeleteClick}
                            disabled={deleting}
                            className="mt-0.5 inline-flex items-center justify-center gap-1.5 rounded-[4px] border border-border bg-surface px-3 py-1.5 text-[12px] font-medium text-danger transition-colors duration-150 hover:bg-surface-subtle disabled:opacity-60 sm:text-[13px]"
                        >
                            <IconTrash className="h-3.5 w-3.5" />
                            <span>{deleting ? 'Deleting...' : 'Delete'}</span>
                        </button>
                    ))}
            </div>
        </article>
    );
}
