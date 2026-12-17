import { Form, Link, useForm } from '@inertiajs/react';
import { useState } from 'react';

import { IconCheck, IconClipboard, IconRefresh, IconRotateCcw, IconSave } from '@/components/Icons';
import { formatDateTime } from '@/components/format';
import AdminLayout from '@/layouts/AdminLayout';
import type { Paginated, TelegramCommands, TelegramSetupHelper, TelegramUser, TelegramWebhookStatus } from '@/types';

interface TelegramIndexProps {
    users: Paginated<TelegramUser>;
    webhook: TelegramWebhookStatus;
    commands: TelegramCommands;
    setup: TelegramSetupHelper;
}

const DEFAULT_COMMANDS: TelegramCommands = {
    download_x_video: 'download_x_video',
    download_tiktok_video: 'download_tiktok_video',
    download_tiktok_story: 'download_tiktok_story',
    download_instagram: 'download_instagram',
    download_youtube: 'download_youtube',
    download: 'download',
    status: 'status',
    history: 'history',
};

const COMMAND_FIELDS: { key: keyof TelegramCommands; label: string }[] = [
    { key: 'download_x_video', label: 'X / Twitter video' },
    { key: 'download_tiktok_video', label: 'TikTok video' },
    { key: 'download_tiktok_story', label: 'TikTok story' },
    { key: 'download_instagram', label: 'Instagram' },
    { key: 'download_youtube', label: 'YouTube' },
    { key: 'download', label: 'Auto-detect download' },
    { key: 'status', label: 'Download status' },
    { key: 'history', label: 'Recent history' },
];

function TelegramUserRow({ user }: { user: TelegramUser }) {
    const form = useForm({
        is_allowed: user.is_allowed,
        daily_quota: user.daily_quota,
    });

    const handleSubmit = (e: React.FormEvent) => {
        e.preventDefault();
        form.patch(`/admin/telegram/users/${user.id}`, { preserveScroll: true });
    };

    const displayName = [user.first_name, user.last_name].filter(Boolean).join(' ');

    return (
        <tr className="transition-colors duration-150 hover:bg-canvas/60">
            <td className="px-4 py-3 text-[13px] text-ink tabular-nums">{user.telegram_id}</td>
            <td className="px-4 py-3 text-[14px]">
                <p className="font-medium text-ink">{displayName || 'Unknown'}</p>
                {user.username && <p className="text-[13px] text-ink-muted">@{user.username}</p>}
            </td>
            <td className="px-4 py-3 text-[13px] text-ink-muted tabular-nums">{formatDateTime(user.last_active_at)}</td>
            <td className="px-4 py-3">
                <form onSubmit={handleSubmit} className="flex flex-wrap items-center justify-end gap-3">
                    <label className="flex items-center gap-2 text-[14px] text-ink">
                        <input
                            type="checkbox"
                            checked={form.data.is_allowed}
                            onChange={(e) => form.setData('is_allowed', e.target.checked)}
                            className="h-4 w-4 rounded border-border accent-accent"
                        />
                        <span>Approved</span>
                    </label>
                    <label className="flex items-center gap-1.5 text-[13px] text-ink-muted">
                        <span>Quota</span>
                        <input
                            type="number"
                            min={0}
                            max={500}
                            value={form.data.daily_quota}
                            onChange={(e) => form.setData('daily_quota', Number(e.target.value))}
                            className="w-20 rounded-md border border-border bg-surface px-2.5 py-1 text-[14px] text-ink tabular-nums focus:border-accent focus:outline-none"
                        />
                    </label>
                    <button
                        type="submit"
                        disabled={form.processing}
                        className="inline-flex items-center gap-1.5 rounded-md border border-border bg-surface px-3 py-1 text-[13px] font-medium text-ink transition-colors duration-150 hover:bg-surface-subtle disabled:opacity-50"
                    >
                        <IconCheck className="h-3.5 w-3.5" />
                        <span>{form.processing ? 'Saving...' : 'Save'}</span>
                    </button>
                </form>
            </td>
        </tr>
    );
}

function TelegramSetupSection({ setup }: { setup: TelegramSetupHelper }) {
    const [copied, setCopied] = useState(false);

    const handleCopy = () => {
        if (!navigator.clipboard?.writeText) {
            return;
        }
        void navigator.clipboard.writeText(setup.webhook_endpoint).then(
            () => {
                setCopied(true);
                setTimeout(() => setCopied(false), 2000);
            },
            () => {},
        );
    };

    const envItems = [
        { name: 'TELEGRAM_BOT_TOKEN', configured: setup.token_configured },
        { name: 'TELEGRAM_WEBHOOK_SECRET', configured: setup.secret_configured },
        { name: 'TELEGRAM_WEBHOOK_URL', configured: setup.webhook_url_configured },
    ];

    return (
        <section className="retro-panel mt-6 rounded-[6px] p-5">
            <h2 className="font-display text-[18px] font-semibold tracking-[-0.015em] text-ink">Connect Telegram</h2>
            <p className="mt-1 text-[14px] text-ink-muted">
                Configure your bot credentials in <code className="text-[13px] text-ink">.env</code> and connect updates
                via webhook (production) or long-polling (local development).
            </p>

            <dl className="mt-4 grid grid-cols-1 divide-y divide-border border-y border-border text-[14px] sm:grid-cols-3 sm:divide-x sm:divide-y-0">
                {envItems.map((item) => (
                    <div key={item.name} className="py-3 sm:px-4 sm:first:pl-0 sm:last:pr-0">
                        <dt className="font-medium text-ink">
                            <code className="text-[13px]">{item.name}</code>
                        </dt>
                        <dd
                            className={`mt-1 text-[13px] ${item.configured ? 'text-status-completed' : 'text-status-failed'}`}
                        >
                            {item.configured ? 'Configured' : 'Missing in .env'}
                        </dd>
                    </div>
                ))}
            </dl>

            <div className="mt-4 flex flex-col gap-2 sm:flex-row sm:items-center sm:justify-between">
                <div className="min-w-0">
                    <p className="text-[13px] font-medium text-ink-muted">Webhook endpoint</p>
                    <code className="mt-1 block truncate rounded-md bg-surface-subtle px-3 py-1.5 text-[13px] text-ink">
                        {setup.webhook_endpoint}
                    </code>
                </div>
                <button
                    type="button"
                    onClick={handleCopy}
                    className="inline-flex shrink-0 items-center gap-1.5 self-start rounded-md border border-border bg-surface px-3 py-1.5 text-[13px] font-medium text-ink transition-colors duration-150 hover:bg-surface-subtle sm:self-end"
                >
                    <IconClipboard className="h-3.5 w-3.5" />
                    <span>{copied ? 'Copied' : 'Copy endpoint'}</span>
                </button>
            </div>

            <ol className="mt-4 list-decimal space-y-1.5 pl-5 text-[14px] text-ink-muted">
                <li>
                    Create a bot with <code className="text-[13px] text-ink">@BotFather</code> (
                    <code className="text-[13px] text-ink">/newbot</code>) and copy the token.
                </li>
                <li>
                    Set <code className="text-[13px] text-ink">TELEGRAM_BOT_TOKEN</code>,{' '}
                    <code className="text-[13px] text-ink">TELEGRAM_WEBHOOK_SECRET</code>, and{' '}
                    <code className="text-[13px] text-ink">TELEGRAM_WEBHOOK_URL</code> in{' '}
                    <code className="text-[13px] text-ink">.env</code> (using the webhook endpoint above) and restart
                    the server.
                </li>
                <li>
                    Click <span className="font-medium text-ink">Sync webhook</span> above (or run{' '}
                    <code className="text-[13px] text-ink">go run . telegram:set-webhook</code>) for production, or run{' '}
                    <code className="text-[13px] text-ink">go run . telegram:poll</code> for local development.
                </li>
                <li>
                    Message your bot with <code className="text-[13px] text-ink">/start</code>, then approve your
                    account under <span className="font-medium text-ink">Bot users</span> below.
                </li>
            </ol>
        </section>
    );
}

function TelegramCommandsSection({ commands }: { commands: TelegramCommands }) {
    const form = useForm<TelegramCommands>(commands);

    const handleSubmit = (e: React.FormEvent) => {
        e.preventDefault();
        form.patch('/admin/telegram/commands', { preserveScroll: true });
    };

    const handleReset = () => {
        form.setData(DEFAULT_COMMANDS);
    };

    return (
        <section className="retro-panel mt-6 rounded-[6px] p-5">
            <h2 className="font-display text-[18px] font-semibold tracking-[-0.015em] text-ink">Bot commands</h2>
            <p className="mt-1 text-[14px] text-ink-muted">
                Customize slash command names (1–32 lowercase letters, digits, or underscores). Reserved names{' '}
                <code className="text-[13px] text-ink">start</code> and{' '}
                <code className="text-[13px] text-ink">help</code> cannot be overridden, and short aliases (
                <code className="text-[13px] text-ink">/x</code>, <code className="text-[13px] text-ink">/tt</code>,{' '}
                <code className="text-[13px] text-ink">/tts</code>, <code className="text-[13px] text-ink">/ig</code>,{' '}
                <code className="text-[13px] text-ink">/yt</code>) remain active. Saving syncs the command menu with
                Telegram when the bot token is configured.
            </p>

            <form onSubmit={handleSubmit} className="mt-4">
                <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
                    {COMMAND_FIELDS.map(({ key, label }) => (
                        <div key={key} className="flex flex-col gap-1.5">
                            <label htmlFor={`cmd_${key}`} className="text-[14px] font-medium text-ink">
                                {label}
                            </label>
                            <div className="flex items-center rounded-md border border-border bg-surface focus-within:border-accent">
                                <span className="select-none pl-3 text-[14px] text-ink-muted">/</span>
                                <input
                                    id={`cmd_${key}`}
                                    type="text"
                                    value={form.data[key]}
                                    onChange={(e) => form.setData(key, e.target.value)}
                                    maxLength={32}
                                    className="w-full bg-transparent px-1.5 py-2 text-[16px] text-ink focus:outline-none sm:text-[14px]"
                                />
                            </div>
                            {form.errors[key] && <p className="text-[13px] text-status-failed">{form.errors[key]}</p>}
                        </div>
                    ))}
                </div>

                <div className="mt-5 flex flex-wrap items-center justify-end gap-3">
                    <button
                        type="button"
                        onClick={handleReset}
                        disabled={form.processing}
                        className="inline-flex items-center gap-1.5 rounded-md border border-border bg-surface px-3.5 py-2 text-[14px] font-medium text-ink transition-colors duration-150 hover:bg-surface-subtle disabled:opacity-50"
                    >
                        <IconRotateCcw className="h-3.5 w-3.5" />
                        <span>Reset defaults</span>
                    </button>
                    <button
                        type="submit"
                        disabled={form.processing}
                        className="retro-btn inline-flex items-center gap-1.5 rounded-[4px] border border-accent bg-accent px-4 py-2 text-[14px] font-medium text-on-accent hover:bg-accent-hover disabled:opacity-60"
                    >
                        <IconSave className="h-4 w-4" />
                        <span>{form.processing ? 'Saving...' : 'Save commands'}</span>
                    </button>
                </div>
            </form>
        </section>
    );
}

export default function TelegramIndex({ users, webhook, commands, setup }: TelegramIndexProps) {
    return (
        <AdminLayout title="Telegram">
            <h1 className="font-display text-[28px] leading-tight font-semibold tracking-[-0.025em] text-ink">
                Telegram
            </h1>

            <section className="retro-panel mt-6 flex flex-col gap-4 rounded-[6px] p-5 sm:flex-row sm:items-center sm:justify-between">
                <div>
                    <h2 className="text-[18px] font-semibold tracking-[-0.015em] text-ink">Bot webhook</h2>
                    <p className="mt-1 text-[14px] text-ink-muted">
                        {webhook.configured
                            ? `Configured target: ${webhook.webhook_url || 'Not set in .env'}`
                            : 'Set TELEGRAM_BOT_TOKEN in .env to enable webhook sync.'}
                    </p>
                    {webhook.remote_url && (
                        <p className="mt-1 text-[13px] text-ink-muted tabular-nums">
                            Active remote URL: {webhook.remote_url} ({webhook.pending_updates} pending updates)
                        </p>
                    )}
                    {webhook.last_error && (
                        <p className="mt-1 text-[13px] text-status-failed">Last error: {webhook.last_error}</p>
                    )}
                </div>

                <Form action="/admin/telegram/webhook" method="post">
                    {({ processing }) => (
                        <button
                            type="submit"
                            disabled={processing || !webhook.configured}
                            className="retro-btn inline-flex items-center gap-1.5 rounded-[4px] border border-accent bg-accent px-4 py-2 text-[14px] font-medium text-on-accent hover:bg-accent-hover disabled:opacity-60"
                        >
                            <IconRefresh className="h-4 w-4" />
                            <span>{processing ? 'Syncing...' : 'Sync webhook'}</span>
                        </button>
                    )}
                </Form>
            </section>

            <TelegramSetupSection setup={setup} />

            <TelegramCommandsSection commands={commands} />

            <section className="mt-8">
                <h2 className="text-[18px] font-semibold tracking-[-0.015em] text-ink">Bot users</h2>

                <div className="retro-panel mt-3 overflow-x-auto rounded-[6px]">
                    <table className="w-full border-collapse text-left">
                        <thead>
                            <tr className="border-b border-border bg-surface-subtle text-[13px] font-medium text-ink-muted">
                                <th className="px-4 py-2.5">Telegram ID</th>
                                <th className="px-4 py-2.5">User</th>
                                <th className="px-4 py-2.5">Last active</th>
                                <th className="px-4 py-2.5 text-right">Access and daily quota</th>
                            </tr>
                        </thead>
                        <tbody className="divide-y divide-border text-[14px]">
                            {users.data.length === 0 ? (
                                <tr>
                                    <td colSpan={4} className="px-4 py-8 text-center text-[15px] text-ink-muted">
                                        No Telegram users have messaged the bot yet.
                                    </td>
                                </tr>
                            ) : (
                                users.data.map((user) => <TelegramUserRow key={user.id} user={user} />)
                            )}
                        </tbody>
                    </table>
                </div>

                {users.last_page > 1 && (
                    <div className="mt-4 flex items-center justify-between text-[14px] text-ink-muted">
                        <span className="tabular-nums">
                            Page {users.current_page} of {users.last_page} ({users.total} total)
                        </span>
                        <div className="flex items-center gap-2">
                            {users.prev_page_url && (
                                <Link
                                    href={users.prev_page_url}
                                    className="rounded-md border border-border bg-surface px-3 py-1.5 text-[14px] font-medium text-ink hover:bg-surface-subtle"
                                >
                                    Previous
                                </Link>
                            )}
                            {users.next_page_url && (
                                <Link
                                    href={users.next_page_url}
                                    className="rounded-md border border-border bg-surface px-3 py-1.5 text-[14px] font-medium text-ink hover:bg-surface-subtle"
                                >
                                    Next
                                </Link>
                            )}
                        </div>
                    </div>
                )}
            </section>
        </AdminLayout>
    );
}
