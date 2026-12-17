import type { Download } from '@/types';

export function formatBytes(bytes: number | null | undefined): string {
    if (bytes === null || bytes === undefined) {
        return '-';
    }
    if (bytes === 0) {
        return '0 B';
    }
    const units = ['B', 'KB', 'MB', 'GB', 'TB'];
    const index = Math.min(Math.floor(Math.log(bytes) / Math.log(1024)), units.length - 1);
    const value = bytes / 1024 ** index;

    return `${value >= 10 || index === 0 ? value.toFixed(0) : value.toFixed(1)} ${units[index]}`;
}

export function formatDuration(seconds: number | null | undefined): string {
    if (seconds === null || seconds === undefined || seconds <= 0) {
        return '-';
    }
    const mins = Math.floor(seconds / 60);
    const secs = seconds % 60;
    return `${mins}:${secs.toString().padStart(2, '0')}`;
}

export function formatDateTime(iso: string | null | undefined): string {
    if (!iso) {
        return '-';
    }
    const date = new Date(iso);
    if (Number.isNaN(date.getTime())) {
        return '-';
    }
    return date.toLocaleString(undefined, {
        month: 'short',
        day: 'numeric',
        hour: '2-digit',
        minute: '2-digit',
    });
}

export function platformLabel(slug: string): string {
    switch (slug) {
        case 'tiktok_video':
            return 'TikTok Video';
        case 'tiktok_story':
            return 'TikTok Story';
        case 'x_video':
            return 'X / Twitter';
        case 'instagram_reel':
            return 'Instagram';
        case 'youtube_video':
            return 'YouTube';
        default:
            return slug;
    }
}

export function requesterLabel(download: Download): string {
    if (download.user) {
        return download.user.name || download.user.email;
    }
    if (download.telegram_user) {
        if (download.telegram_user.username) {
            return `@${download.telegram_user.username}`;
        }
        const fullName = [download.telegram_user.first_name, download.telegram_user.last_name]
            .filter(Boolean)
            .join(' ');
        return fullName || `TG #${download.telegram_user.telegram_id}`;
    }
    return '-';
}
