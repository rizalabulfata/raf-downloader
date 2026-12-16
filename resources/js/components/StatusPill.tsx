import type { DownloadStatus } from '@/types';

const styles: Record<DownloadStatus, string> = {
    queued: 'bg-surface-subtle text-ink-muted',
    processing: 'bg-status-processing/10 text-status-processing',
    completed: 'bg-status-completed/10 text-status-completed',
    failed: 'bg-status-failed/10 text-status-failed',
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
            className={`inline-flex items-center rounded px-2 py-0.5 text-[13px] font-medium ${styles[status] ?? 'bg-surface-subtle text-ink-muted'}`}
        >
            {labels[status] ?? status}
        </span>
    );
}
