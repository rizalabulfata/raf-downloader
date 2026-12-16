import type { DownloadStatus } from '@/types';

const styles: Record<DownloadStatus, string> = {
    queued: 'bg-surface-subtle text-ink-muted',
    processing: 'bg-surface-subtle text-ink',
    completed: 'bg-success/12 text-success',
    failed: 'bg-danger/12 text-danger',
};

const labels: Record<DownloadStatus, string> = {
    queued: 'Queued',
    processing: 'Processing',
    completed: 'Completed',
    failed: 'Failed',
};

export default function StatusPill({ status }: { status: DownloadStatus }) {
    return (
        <span
            className={`inline-flex items-center gap-1.5 rounded-[3px] border border-border/70 px-2 py-0.5 text-[13px] font-medium ${styles[status] ?? 'bg-surface-subtle text-ink-muted'}`}
        >
            {status === 'processing' && <span className="h-2 w-2 rounded-full bg-safelight" aria-hidden="true" />}
            {labels[status] ?? status}
        </span>
    );
}
