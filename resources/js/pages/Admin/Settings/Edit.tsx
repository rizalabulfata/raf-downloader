import { Form } from '@inertiajs/react';

import AdminLayout from '@/layouts/AdminLayout';
import type { BinaryHealth, SettingsValues } from '@/types';

interface SettingsEditProps {
    settings: SettingsValues;
    health: BinaryHealth;
}

export default function SettingsEdit({ settings, health }: SettingsEditProps) {
    return (
        <AdminLayout title="Settings">
            <h1 className="font-display text-[28px] leading-tight font-semibold tracking-[-0.025em] text-ink">
                Settings
            </h1>

            <div className="mt-6 grid grid-cols-1 gap-6 lg:grid-cols-3">
                <section className="retro-panel rounded-[6px] p-5 lg:col-span-2">
                    <h2 className="text-[18px] font-semibold tracking-[-0.015em] text-ink">Storage and limits</h2>

                    <Form action="/admin/settings" method="patch" className="mt-4 flex flex-col gap-4">
                        {({ errors, processing }) => (
                            <>
                                <div className="flex flex-col gap-1.5">
                                    <label htmlFor="retention_hours" className="text-[14px] font-medium text-ink">
                                        File retention (hours)
                                    </label>
                                    <input
                                        id="retention_hours"
                                        name="retention_hours"
                                        type="number"
                                        min={1}
                                        max={720}
                                        defaultValue={settings.retention_hours}
                                        className="w-40 rounded-[4px] border border-border bg-surface px-3 py-2 text-[15px] text-ink tabular-nums focus:border-accent focus:outline-none"
                                    />
                                    {errors.retention_hours && (
                                        <p className="text-[13px] text-status-failed">{errors.retention_hours}</p>
                                    )}
                                </div>

                                <div className="flex flex-col gap-1.5">
                                    <label htmlFor="max_file_size_mb" className="text-[14px] font-medium text-ink">
                                        Maximum file size (MB)
                                    </label>
                                    <input
                                        id="max_file_size_mb"
                                        name="max_file_size_mb"
                                        type="number"
                                        min={1}
                                        max={2048}
                                        defaultValue={settings.max_file_size_mb}
                                        className="w-40 rounded-[4px] border border-border bg-surface px-3 py-2 text-[15px] text-ink tabular-nums focus:border-accent focus:outline-none"
                                    />
                                    {errors.max_file_size_mb && (
                                        <p className="text-[13px] text-status-failed">{errors.max_file_size_mb}</p>
                                    )}
                                </div>

                                <label className="flex items-center gap-2.5 text-[14px] text-ink">
                                    <input
                                        type="checkbox"
                                        name="telegram_fallback_enabled"
                                        value="1"
                                        defaultChecked={settings.telegram_fallback_enabled}
                                        className="h-4 w-4 rounded border-border accent-accent"
                                    />
                                    <span>Send expiring signed link when Telegram media exceeds 50 MB</span>
                                </label>

                                <div className="pt-2">
                                    <button
                                        type="submit"
                                        disabled={processing}
                                        className="retro-btn rounded-[4px] border border-accent bg-accent px-4 py-2 text-[14px] font-medium text-on-accent hover:bg-accent-hover disabled:opacity-60"
                                    >
                                        {processing ? 'Saving...' : 'Save settings'}
                                    </button>
                                </div>
                            </>
                        )}
                    </Form>
                </section>

                <section className="retro-panel rounded-[6px] p-5">
                    <h2 className="text-[18px] font-semibold tracking-[-0.015em] text-ink">System binaries</h2>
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
