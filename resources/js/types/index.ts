export interface AuthUser {
    id: number;
    name: string;
    email: string;
    is_admin: boolean;
}

export interface SharedPageProps {
    name: string;
    status?: string | null;
    auth: {
        user: AuthUser | null;
    };
    [key: string]: unknown;
}

export interface Platform {
    id: number;
    slug: string;
    name: string;
    enabled: boolean;
    extractor_driver: string;
    max_quality: string;
    rate_limit_per_minute: number;
    config: Record<string, unknown>;
    created_at: string;
    updated_at: string;
}

export type DownloadStatus = 'queued' | 'processing' | 'completed' | 'failed';
export type DownloadSource = 'web' | 'telegram' | 'api';

export interface Download {
    id: number;
    user_id: number | null;
    telegram_user_id: number | null;
    platform_slug: string;
    source_url: string;
    canonical_url: string | null;
    title: string | null;
    author_handle: string | null;
    thumbnail_url: string | null;
    status: DownloadStatus;
    requested_via: DownloadSource;
    quality: string;
    file_path: string | null;
    file_size_bytes: number | null;
    mime_type: string | null;
    duration_seconds: number | null;
    telegram_chat_id: number | null;
    telegram_message_id: number | null;
    delivered_at: string | null;
    delivery_error: string | null;
    metadata: Record<string, unknown>;
    error_message: string | null;
    started_at: string | null;
    completed_at: string | null;
    expires_at: string | null;
    deleted_at: string | null;
    created_at: string;
    updated_at: string;
    user?: AuthUser;
    telegram_user?: TelegramUser;
}

export interface TelegramUser {
    id: number;
    telegram_id: number;
    username: string | null;
    first_name: string;
    last_name: string | null;
    is_allowed: boolean;
    daily_quota: number;
    last_active_at: string | null;
    created_at: string;
    updated_at: string;
}

export interface Paginated<T> {
    data: T[];
    current_page: number;
    last_page: number;
    per_page: number;
    total: number;
    from: number | null;
    to: number | null;
}
