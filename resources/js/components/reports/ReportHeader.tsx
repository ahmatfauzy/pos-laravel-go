import type { FormEventHandler, ReactNode } from 'react';

type ReportHeaderProps = {
    title: string;
    description: string;
    start: string;
    end: string;
    onStartChange: (value: string) => void;
    onEndChange: (value: string) => void;
    onSubmit: FormEventHandler<HTMLFormElement>;
    filters?: ReactNode;
    actions: ReactNode;
};

export default function ReportHeader({
    title,
    description,
    start,
    end,
    onStartChange,
    onEndChange,
    onSubmit,
    filters,
    actions,
}: ReportHeaderProps) {
    return (
        <header className="mb-6 flex flex-col gap-4 border-b border-[var(--pos-border)] pb-5">
            <div className="min-w-0">
                <h2 className="font-display text-2xl font-semibold tracking-[-0.025em]">{title}</h2>
                <p className="mt-1 max-w-2xl text-sm leading-6 text-[var(--pos-secondary)]">{description}</p>
            </div>
            <div className="print-hide grid min-w-0 gap-3 xl:grid-cols-[minmax(0,1fr)_auto] xl:items-end">
                <form
                    onSubmit={onSubmit}
                    className="grid min-w-0 grid-cols-2 gap-3 sm:grid-cols-3 xl:flex xl:items-end"
                >
                    <label className="min-w-0 text-sm font-semibold xl:w-40 xl:shrink-0">
                        Dari
                        <input
                            type="date"
                            value={start}
                            onChange={(event) => onStartChange(event.target.value)}
                            className="pos-input mt-1 block min-h-10 w-full"
                            required
                        />
                    </label>
                    <label className="min-w-0 text-sm font-semibold xl:w-40 xl:shrink-0">
                        Sampai
                        <input
                            type="date"
                            value={end}
                            onChange={(event) => onEndChange(event.target.value)}
                            className="pos-input mt-1 block min-h-10 w-full"
                            required
                        />
                    </label>
                    {filters}
                    <button className="pos-button col-span-2 min-h-10 px-5 sm:col-span-1 xl:shrink-0">Terapkan</button>
                </form>
                <div className="flex flex-wrap gap-2 xl:justify-end">{actions}</div>
            </div>
        </header>
    );
}
