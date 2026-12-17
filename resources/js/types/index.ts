export interface AuthUser {
    id: number;
    name: string;
    email: string;
    is_admin: boolean;
    is_active: boolean;
    daily_quota: number;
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
    thumbnail_path: string | null;
    status: DownloadStatus;
    progress: number;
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
    prev_page_url: string | null;
    next_page_url: string | null;
}

export interface PlatformRow extends Platform {
    has_extractor: boolean;
}

export interface DashboardMetrics {
    downloads_24h: number;
    active_queue: number;
    success_rate: number;
    storage_bytes: number;
}

export interface BinaryHealth {
    ytdlp_available: boolean;
    ytdlp_version: string;
    ffmpeg_available: boolean;
    ffmpeg_version: string;
}

export interface SettingsValues {
    retention_hours: number;
    max_file_size_mb: number;
    telegram_fallback_enabled: boolean;
    filename_strategy: 'title' | 'id';
    filename_max_length: number;
    confirm_before_delete: boolean;
    allow_member_delete: boolean;
    default_member_quota: number;
    auto_download_on_paste: boolean;
}

export interface MemberUISettings {
    confirm_before_delete: boolean;
    allow_member_delete: boolean;
    auto_download_on_paste: boolean;
}

export interface TelegramWebhookStatus {
    configured: boolean;
    webhook_url: string;
    remote_url: string;
    pending_updates: number;
    last_error: string;
}

export interface DashboardTelegramSummary {
    bot_configured: boolean;
    webhook_url: string;
    approved_users: number;
    total_users: number;
}

export interface TelegramSetupHelper {
    webhook_endpoint: string;
    token_configured: boolean;
    secret_configured: boolean;
    webhook_url_configured: boolean;
}

export interface DashboardAttention {
    failed_24h: number;
    stuck_queue: number;
    webhook_error: string;
}

export interface MemberQuota {
    used: number;
    limit: number;
    remaining: number;
    next_slot_at: string | null;
}

export interface AdminUserRow {
    id: number;
    name: string;
    email: string;
    is_admin: boolean;
    is_active: boolean;
    daily_quota: number;
    downloads_24h: number;
    created_at: string;
}

export interface TelegramCommands {
    download_x_video: string;
    download_tiktok_video: string;
    download_tiktok_story: string;
    download_instagram: string;
    download_youtube: string;
    download: string;
    status: string;
    history: string;
}

export interface ReportSummary {
    total: number;
    completed: number;
    failed: number;
    success_rate: number;
    total_bytes: number;
    unique_users: number;
}

export interface ReportDailyPoint {
    day: string;
    total: number;
    completed: number;
    failed: number;
}

export interface ReportPlatformRow {
    platform_slug: string;
    total: number;
    completed: number;
    failed: number;
    total_bytes: number;
}

export interface ReportSourceRow {
    requested_via: string;
    total: number;
}

export interface ReportTopUserRow {
    name: string;
    identifier: string;
    channel: string;
    total: number;
    completed: number;
    total_bytes: number;
}
