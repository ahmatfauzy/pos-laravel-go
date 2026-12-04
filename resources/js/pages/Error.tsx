interface Props {
    error: {
        status: number;
        message: string;
    };
}

export default function Error({ error }: Props) {
    return (
        <>
            <div className="flex min-h-screen items-center justify-center bg-[var(--pos-page)] px-6 text-[var(--pos-ink)]">
                <main className="flex items-center gap-4 text-[var(--pos-secondary)]">
                    <span className="border-r border-[var(--pos-ink)]/10 pr-4 text-lg font-medium text-[var(--pos-ink)]">
                        {error.status}
                    </span>
                    <p className="text-sm">{error.message}</p>
                </main>
            </div>
        </>
    );
}
