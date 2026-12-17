import { useForm } from '@inertiajs/react';

import { IconSave } from '@/components/Icons';
import AdminLayout from '@/layouts/AdminLayout';
import type { BinaryHealth, SettingsValues } from '@/types';

interface SettingsEditProps {
    settings: SettingsValues;
    health: BinaryHealth;
}

export default function SettingsEdit({ settings, health }: SettingsEditProps) {
    const form = useForm<SettingsValues>({
        retention_hours: settings.retention_hours,
        max_file_size_mb: settings.max_file_size_mb,
        telegram_fallback_enabled: settings.telegram_fallback_enabled,
        filename_strategy: settings.filename_strategy || 'title',
        filename_max_length: settings.filename_max_length || 100,
        confirm_before_delete: settings.confirm_before_delete ?? true,
        allow_member_delete: settings.allow_member_delete ?? true,
        default_member_quota: settings.default_member_quota ?? 20,
        auto_download_on_paste: settings.auto_download_on_paste ?? true,
    });

    const handleSubmit = (e: React.FormEvent) => {
        e.preventDefault();
        form.patch('/admin/settings', { preserveScroll: true });
    };

    return (
        <AdminLayout title="Settings">
            <h1 className="font-display text-[28px] leading-tight font-semibold tracking-[-0.025em] text-ink">
                Settings
            </h1>

            <div className="mt-6 grid grid-cols-1 gap-6 lg:grid-cols-3">
                <section className="retro-panel rounded-[6px] p-5 lg:col-span-2">
                    <form onSubmit={handleSubmit} className="flex flex-col gap-6">
                        <div className="flex flex-col gap-4">
                            <h2 className="font-display text-[18px] font-semibold tracking-[-0.015em] text-ink">
                                Storage and limits
                            </h2>

                            <div className="grid grid-cols-1 gap-4 sm:grid-cols-3">
                                <div className="flex flex-col gap-1.5">
                                    <label htmlFor="retention_hours" className="text-[14px] font-medium text-ink">
                                        File retention (hours)
                                    </label>
                                    <input
                                        id="retention_hours"
                                        type="number"
                                        min={1}
                                        max={720}
                                        value={form.data.retention_hours}
                                        onChange={(e) => form.setData('retention_hours', Number(e.target.value))}
                                        className="w-full rounded-[4px] border border-border bg-surface px-3 py-2 text-[16px] text-ink tabular-nums focus:border-accent focus:outline-none sm:text-[15px]"
                                    />
                                    {form.errors.retention_hours && (
                                        <p className="text-[13px] text-danger">{form.errors.retention_hours}</p>
                                    )}
                                </div>

                                <div className="flex flex-col gap-1.5">
                                    <label htmlFor="max_file_size_mb" className="text-[14px] font-medium text-ink">
                                        Max file size (MB)
                                    </label>
                                    <input
                                        id="max_file_size_mb"
                                        type="number"
                                        min={1}
                                        max={2048}
                                        value={form.data.max_file_size_mb}
                                        onChange={(e) => form.setData('max_file_size_mb', Number(e.target.value))}
                                        className="w-full rounded-[4px] border border-border bg-surface px-3 py-2 text-[16px] text-ink tabular-nums focus:border-accent focus:outline-none sm:text-[15px]"
                                    />
                                    {form.errors.max_file_size_mb && (
                                        <p className="text-[13px] text-danger">{form.errors.max_file_size_mb}</p>
                                    )}
                                </div>

                                <div className="flex flex-col gap-1.5">
                                    <label htmlFor="default_member_quota" className="text-[14px] font-medium text-ink">
                                        Default member quota
                                    </label>
                                    <input
                                        id="default_member_quota"
                                        type="number"
                                        min={0}
                                        max={500}
                                        value={form.data.default_member_quota}
                                        onChange={(e) => form.setData('default_member_quota', Number(e.target.value))}
                                        className="w-full rounded-[4px] border border-border bg-surface px-3 py-2 text-[16px] text-ink tabular-nums focus:border-accent focus:outline-none sm:text-[15px]"
                                    />
                                    {form.errors.default_member_quota && (
                                        <p className="text-[13px] text-danger">{form.errors.default_member_quota}</p>
                                    )}
                                </div>
                            </div>

                            <label className="flex items-center gap-2.5 text-[14px] text-ink">
                                <input
                                    type="checkbox"
                                    checked={form.data.telegram_fallback_enabled}
                                    onChange={(e) => form.setData('telegram_fallback_enabled', e.target.checked)}
                                    className="h-4 w-4 rounded border-border accent-accent"
                                />
                                <span>Send expiring signed link when Telegram media exceeds 50 MB</span>
                            </label>
                        </div>

                        <div className="flex flex-col gap-4 border-t border-border pt-5">
                            <h2 className="font-display text-[18px] font-semibold tracking-[-0.015em] text-ink">
                                File naming
                            </h2>

                            <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
                                <div className="flex flex-col gap-1.5">
                                    <label htmlFor="filename_strategy" className="text-[14px] font-medium text-ink">
                                        Download filename
                                    </label>
                                    <select
                                        id="filename_strategy"
                                        value={form.data.filename_strategy}
                                        onChange={(e) =>
                                            form.setData('filename_strategy', e.target.value as 'title' | 'id')
                                        }
                                        className="w-full rounded-[4px] border border-border bg-surface px-3 py-2 text-[16px] text-ink focus:border-accent focus:outline-none sm:text-[15px]"
                                    >
                                        <option value="title">Video title (sanitized)</option>
                                        <option value="id">Numeric ID (download-123)</option>
                                    </select>
                                    {form.errors.filename_strategy && (
                                        <p className="text-[13px] text-danger">{form.errors.filename_strategy}</p>
                                    )}
                                </div>

                                <div className="flex flex-col gap-1.5">
                                    <label htmlFor="filename_max_length" className="text-[14px] font-medium text-ink">
                                        Max filename length
                                    </label>
                                    <input
                                        id="filename_max_length"
                                        type="number"
                                        min={20}
                                        max={150}
                                        value={form.data.filename_max_length}
                                        onChange={(e) => form.setData('filename_max_length', Number(e.target.value))}
                                        className="w-full rounded-[4px] border border-border bg-surface px-3 py-2 text-[16px] text-ink tabular-nums focus:border-accent focus:outline-none sm:text-[15px]"
                                    />
                                    {form.errors.filename_max_length && (
                                        <p className="text-[13px] text-danger">{form.errors.filename_max_length}</p>
                                    )}
                                </div>
                            </div>
                        </div>

                        <div className="flex flex-col gap-3 border-t border-border pt-5">
                            <h2 className="font-display text-[18px] font-semibold tracking-[-0.015em] text-ink">
                                Member experience
                            </h2>

                            <label className="flex items-center gap-2.5 text-[14px] text-ink">
                                <input
                                    type="checkbox"
                                    checked={form.data.allow_member_delete}
                                    onChange={(e) => form.setData('allow_member_delete', e.target.checked)}
                                    className="h-4 w-4 rounded border-border accent-accent"
                                />
                                <span>Allow members to delete their own downloaded videos</span>
                            </label>

                            <label className="flex items-center gap-2.5 text-[14px] text-ink">
                                <input
                                    type="checkbox"
                                    checked={form.data.confirm_before_delete}
                                    onChange={(e) => form.setData('confirm_before_delete', e.target.checked)}
                                    className="h-4 w-4 rounded border-border accent-accent"
                                />
                                <span>Require confirmation before deleting videos</span>
                            </label>

                            <label className="flex items-center gap-2.5 text-[14px] text-ink">
                                <input
                                    type="checkbox"
                                    checked={form.data.auto_download_on_paste}
                                    onChange={(e) => form.setData('auto_download_on_paste', e.target.checked)}
                                    className="h-4 w-4 rounded border-border accent-accent"
                                />
                                <span>Auto-start download when pasting a supported link</span>
                            </label>
                        </div>

                        <div className="border-t border-border pt-4">
                            <button
                                type="submit"
                                disabled={form.processing}
                                className="retro-btn inline-flex w-full items-center justify-center gap-1.5 rounded-[4px] border border-accent bg-accent px-4 py-2 text-[14px] font-medium text-on-accent hover:bg-accent-hover disabled:opacity-60 sm:w-auto"
                            >
                                <IconSave className="h-4 w-4" />
                                <span>{form.processing ? 'Saving...' : 'Save settings'}</span>
                            </button>
                        </div>
                    </form>
                </section>

                <section className="retro-panel rounded-[6px] p-5">
                    <h2 className="font-display text-[18px] font-semibold tracking-[-0.015em] text-ink">
                        System binaries
                    </h2>
                    <dl className="mt-4 divide-y divide-border text-[14px]">
                        <div className="py-3">
                            <dt className="font-medium text-ink">yt-dlp</dt>
                            <dd
                                className={`mt-1 text-[13px] ${health.ytdlp_available ? 'text-status-completed' : 'text-status-failed'}`}
                            >
                                {health.ytdlp_available ? health.ytdlp_version : 'Not found in PATH / YTDLP_PATH'}
                            </dd>
                        </div>
                        <div className="py-3">
                            <dt className="font-medium text-ink">ffmpeg</dt>
                            <dd
                                className={`mt-1 text-[13px] ${health.ffmpeg_available ? 'text-status-completed' : 'text-status-failed'}`}
                            >
                                {health.ffmpeg_available ? health.ffmpeg_version : 'Not found in PATH / FFMPEG_PATH'}
                            </dd>
                        </div>
                    </dl>
                </section>
            </div>
        </AdminLayout>
    );
}
