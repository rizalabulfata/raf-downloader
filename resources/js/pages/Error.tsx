import { Head } from '@inertiajs/react';

interface Props {
    error: {
        status: number;
        message: string;
    };
}

export default function Error({ error }: Props) {
    return (
        <>
            <Head title={`${error.status} - RAF Downloader`} />
            <div className="flex min-h-screen items-center justify-center bg-canvas px-6 text-ink">
                <main className="retro-panel flex items-center gap-4 rounded-[6px] px-6 py-4 text-ink-muted">
                    <span className="border-r border-border pr-4 font-display text-lg font-semibold text-ink">
                        {error.status}
                    </span>
                    <p className="text-sm">{error.message}</p>
                </main>
            </div>
        </>
    );
}
