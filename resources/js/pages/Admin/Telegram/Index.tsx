import { Form, Link, useForm } from '@inertiajs/react';

import { formatDateTime } from '@/components/format';
import AdminLayout from '@/layouts/AdminLayout';
import type { Paginated, TelegramUser, TelegramWebhookStatus } from '@/types';

interface TelegramIndexProps {
    users: Paginated<TelegramUser>;
    webhook: TelegramWebhookStatus;
}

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
                        className="rounded-md border border-border bg-surface px-3 py-1 text-[13px] font-medium text-ink transition-colors duration-150 hover:bg-surface-subtle disabled:opacity-50"
                    >
                        {form.processing ? 'Saving...' : 'Save'}
                    </button>
                </form>
            </td>
        </tr>
    );
}

export default function TelegramIndex({ users, webhook }: TelegramIndexProps) {
    return (
        <AdminLayout title="Telegram">
            <h1 className="text-[28px] leading-tight font-semibold tracking-[-0.025em] text-ink">Telegram</h1>

            <section className="mt-6 flex flex-col gap-4 rounded-lg border border-border bg-surface p-5 sm:flex-row sm:items-center sm:justify-between">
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
                            className="rounded-md bg-accent px-4 py-2 text-[14px] font-medium text-white transition-colors duration-150 hover:bg-accent-hover disabled:opacity-60"
                        >
                            {processing ? 'Syncing...' : 'Sync webhook'}
                        </button>
                    )}
                </Form>
            </section>

            <section className="mt-8">
                <h2 className="text-[18px] font-semibold tracking-[-0.015em] text-ink">Bot users</h2>

                <div className="mt-3 overflow-x-auto rounded-lg border border-border bg-surface">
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
