import type { Download } from '@/types';

export default function DownloadProgressInline({ item, retrying = false }: { item: Download; retrying?: boolean }) {
    const progress = retrying ? 0 : Math.max(0, Math.min(100, item.progress ?? 0));

    let label = 'Processing...';
    if (retrying) {
        label = 'Re-queueing...';
    } else if (item.status === 'queued') {
        label = 'Queued';
    } else if (progress >= 95) {
        label = `Merging... ${progress}%`;
    } else if (progress > 0) {
        label = `Downloading ${progress}%`;
    } else {
        label = 'Fetching...';
    }

    return (
        <div className="min-w-[132px] space-y-1.5">
            <div className="flex items-center gap-1.5 text-[12px] font-medium text-ink tabular-nums">
                <svg
                    viewBox="0 0 40 40"
                    className="reel-spin h-3.5 w-3.5 shrink-0 text-ink-muted"
                    fill="none"
                    aria-hidden="true"
                >
                    <circle cx="20" cy="20" r="17" stroke="currentColor" strokeWidth="3" />
                    <circle cx="20" cy="20" r="5" stroke="currentColor" strokeWidth="3" />
                    <circle cx="20" cy="9" r="2.5" fill="currentColor" />
                    <circle cx="29.5" cy="25.5" r="2.5" fill="currentColor" />
                    <circle cx="10.5" cy="25.5" r="2.5" fill="currentColor" />
                </svg>
                <span>{label}</span>
            </div>
            <div
                className="h-1.5 w-full overflow-hidden rounded-[2px] bg-border"
                role="progressbar"
                aria-valuemin={0}
                aria-valuemax={100}
                aria-valuenow={progress > 0 ? progress : undefined}
                aria-label={label}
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
        </div>
    );
}
