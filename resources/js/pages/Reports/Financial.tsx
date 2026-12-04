import { Head, router, usePage } from '@inertiajs/react';
import type { FormEvent } from 'react';
import { useState } from 'react';
import AppLayout from '../../layouts/AppLayout';

type Summary = {
    sales_inflow: number;
    refund_outflow: number;
    supplier_outflow: number;
    expense_outflow: number;
    other_inflow: number;
    other_outflow: number;
    net_movement: number;
};
type Day = { day: string; inflow: number; outflow: number; net: number };
type Props = { summary: Summary; days: Day[]; from: string; to: string };

const money = new Intl.NumberFormat('id-ID', { style: 'currency', currency: 'IDR', maximumFractionDigits: 0 });
const date = new Intl.DateTimeFormat('id-ID', { dateStyle: 'medium', timeZone: 'UTC' });

export default function FinancialReport() {
    const { summary, days, from, to } = usePage<Props>().props;
    const [start, setStart] = useState(from);
    const [end, setEnd] = useState(to);
    const outflow = summary.refund_outflow + summary.supplier_outflow + summary.expense_outflow + summary.other_outflow;

    function filter(event: FormEvent) {
        event.preventDefault();
        router.get('/reports/financial', { from: start, to: end }, { preserveState: true });
    }

    function exportCsv() {
        const rows: (string | number)[][] = [
            ['Laporan arus kas tercatat', from, to],
            ['Kategori', 'Arus masuk (IDR)', 'Arus keluar (IDR)', 'Bersih (IDR)'],
            ['Penjualan tercatat', summary.sales_inflow, 0, summary.sales_inflow],
            ['Refund', 0, summary.refund_outflow, -summary.refund_outflow],
            ['Pembayaran supplier', 0, summary.supplier_outflow, -summary.supplier_outflow],
            ['Pengeluaran disetujui', 0, summary.expense_outflow, -summary.expense_outflow],
            [
                'Pergerakan kas lain',
                summary.other_inflow,
                summary.other_outflow,
                summary.other_inflow - summary.other_outflow,
            ],
            ['Total bersih', summary.sales_inflow + summary.other_inflow, outflow, summary.net_movement],
            [],
            ['Tanggal', 'Arus masuk (IDR)', 'Arus keluar (IDR)', 'Bersih (IDR)'],
            ...days.map((row) => [row.day, row.inflow, row.outflow, row.net]),
        ];
        const csv = rows.map((row) => row.map(csvValue).join(',')).join('\r\n');
        const file = new Blob([`\uFEFF${csv}`], { type: 'text/csv;charset=utf-8' });
        const url = URL.createObjectURL(file);
        const link = document.createElement('a');
        link.href = url;
        link.download = `arus-kas-${from}-${to}.csv`;
        link.click();
        URL.revokeObjectURL(url);
    }

    return (
        <AppLayout title="Arus kas tercatat">
            <Head title="Arus kas tercatat" />
            <div className="print-hide mb-6 flex flex-col justify-between gap-4 lg:flex-row lg:items-end">
                <div>
                    <h2 className="font-display text-2xl font-semibold tracking-[-0.025em]">Arus kas tercatat</h2>
                    <p className="mt-1 text-sm text-[var(--pos-secondary)]">
                        Penerimaan dan pengeluaran yang dicatat pada outlet aktif.
                    </p>
                </div>
                <div className="flex flex-wrap items-end gap-3">
                    <form onSubmit={filter} className="flex flex-wrap items-end gap-3">
                        <label className="text-sm font-semibold">
                            Dari
                            <input
                                type="date"
                                value={start}
                                onChange={(event) => setStart(event.target.value)}
                                className="pos-input mt-1 block min-h-10"
                                required
                            />
                        </label>
                        <label className="text-sm font-semibold">
                            Sampai
                            <input
                                type="date"
                                value={end}
                                onChange={(event) => setEnd(event.target.value)}
                                className="pos-input mt-1 block min-h-10"
                                required
                            />
                        </label>
                        <button className="pos-button min-h-10 px-5">Terapkan</button>
                    </form>
                    <button
                        type="button"
                        onClick={exportCsv}
                        className="min-h-10 rounded-lg border border-[var(--pos-border)] bg-[var(--pos-surface)] px-4 text-sm font-semibold hover:bg-[var(--pos-raised)]"
                    >
                        Unduh CSV
                    </button>
                    <button
                        type="button"
                        onClick={() => window.print()}
                        className="min-h-10 rounded-lg border border-[var(--pos-border)] bg-[var(--pos-surface)] px-4 text-sm font-semibold hover:bg-[var(--pos-raised)]"
                    >
                        Cetak
                    </button>
                </div>
            </div>

            <section
                aria-label="Ringkasan arus kas"
                className="overflow-hidden rounded-xl border border-[var(--pos-border)] bg-[var(--pos-surface)]"
            >
                <div className="grid divide-y divide-[var(--pos-border)] sm:grid-cols-3 sm:divide-y-0">
                    <Metric
                        label="Arus masuk tercatat"
                        value={money.format(summary.sales_inflow + summary.other_inflow)}
                    />
                    <Metric label="Arus keluar tercatat" value={money.format(outflow)} />
                    <Metric label="Pergerakan bersih" value={money.format(summary.net_movement)} strong />
                </div>
                <p className="border-t border-[var(--pos-border)] px-4 py-3 text-xs leading-5 text-[var(--pos-muted)] sm:px-5">
                    Termasuk pembayaran penjualan yang dicatat, refund, pembayaran supplier, pengeluaran disetujui, dan
                    pergerakan kas manual. Pembayaran elektronik dicatat manual dan belum diverifikasi oleh payment
                    gateway; angka ini bukan rekonsiliasi rekening bank.
                </p>
            </section>

            <section className="mt-6 overflow-hidden rounded-xl border border-[var(--pos-border)] bg-[var(--pos-surface)]">
                <header className="border-b border-[var(--pos-border)] px-5 py-4">
                    <h3 className="font-semibold">Rincian menurut sumber</h3>
                    <p className="mt-1 text-sm text-[var(--pos-secondary)]">
                        Periode {formatDay(from)} – {formatDay(to)}
                    </p>
                </header>
                <div className="overflow-x-auto">
                    <table className="w-full min-w-[560px] text-sm">
                        <thead className="bg-[var(--pos-raised)] text-xs uppercase tracking-wide text-[var(--pos-secondary)]">
                            <tr>
                                <th className="px-5 py-3 text-left">Sumber</th>
                                <th className="px-5 py-3 text-right">Nominal</th>
                            </tr>
                        </thead>
                        <tbody className="divide-y divide-[var(--pos-border)]">
                            <SourceRow label="Penjualan tercatat" amount={summary.sales_inflow} />
                            <SourceRow label="Refund penjualan" amount={-summary.refund_outflow} />
                            <SourceRow label="Pembayaran supplier" amount={-summary.supplier_outflow} />
                            <SourceRow label="Pengeluaran disetujui" amount={-summary.expense_outflow} />
                            <SourceRow label="Pergerakan kas masuk lain" amount={summary.other_inflow} />
                            <SourceRow label="Pergerakan kas keluar lain" amount={-summary.other_outflow} />
                            <tr className="bg-[var(--pos-page)] font-semibold">
                                <th className="px-5 py-3 text-left">Pergerakan bersih</th>
                                <td className="px-5 py-3 text-right tabular-nums">
                                    {money.format(summary.net_movement)}
                                </td>
                            </tr>
                        </tbody>
                    </table>
                </div>
            </section>

            <section className="mt-6 overflow-hidden rounded-xl border border-[var(--pos-border)] bg-[var(--pos-surface)]">
                <header className="border-b border-[var(--pos-border)] px-5 py-4">
                    <h3 className="font-semibold">Arus kas harian</h3>
                    <p className="mt-1 text-sm text-[var(--pos-secondary)]">
                        Hanya hari dengan transaksi atau pergerakan kas tercatat.
                    </p>
                </header>
                <div className="overflow-x-auto">
                    <table className="w-full min-w-[640px] text-sm">
                        <thead className="bg-[var(--pos-raised)] text-xs uppercase tracking-wide text-[var(--pos-secondary)]">
                            <tr>
                                <th className="px-5 py-3 text-left">Tanggal</th>
                                <th className="px-4 py-3 text-right">Arus masuk</th>
                                <th className="px-4 py-3 text-right">Arus keluar</th>
                                <th className="px-5 py-3 text-right">Bersih</th>
                            </tr>
                        </thead>
                        <tbody className="divide-y divide-[var(--pos-border)]">
                            {days.map((row) => (
                                <tr key={row.day}>
                                    <td className="px-5 py-3 font-medium">{formatDay(row.day)}</td>
                                    <td className="px-4 py-3 text-right tabular-nums">{money.format(row.inflow)}</td>
                                    <td className="px-4 py-3 text-right tabular-nums">{money.format(row.outflow)}</td>
                                    <td
                                        className={`px-5 py-3 text-right font-semibold tabular-nums ${row.net < 0 ? 'text-red-800' : 'text-green-800'}`}
                                    >
                                        {money.format(row.net)}{' '}
                                        <span className="sr-only">{row.net < 0 ? 'negatif' : 'positif'}</span>
                                    </td>
                                </tr>
                            ))}
                            {days.length === 0 && (
                                <tr>
                                    <td colSpan={4} className="px-5 py-12 text-center text-[var(--pos-secondary)]">
                                        Belum ada arus kas tercatat pada periode ini.
                                    </td>
                                </tr>
                            )}
                        </tbody>
                    </table>
                </div>
            </section>
        </AppLayout>
    );
}

function Metric({ label, value, strong = false }: { label: string; value: string; strong?: boolean }) {
    return (
        <div className="min-w-0 px-4 py-4 sm:px-5">
            <p className="text-xs text-[var(--pos-secondary)]">{label}</p>
            <p className={`mt-1 truncate tabular-nums ${strong ? 'text-base font-semibold' : 'text-sm font-medium'}`}>
                {value}
            </p>
        </div>
    );
}

function SourceRow({ label, amount }: { label: string; amount: number }) {
    return (
        <tr>
            <th className="px-5 py-3 text-left font-medium">{label}</th>
            <td className="px-5 py-3 text-right tabular-nums">{money.format(amount)}</td>
        </tr>
    );
}

function formatDay(value: string) {
    return date.format(new Date(`${value}T00:00:00Z`));
}

function csvValue(value: string | number) {
    const text = String(value);
    const safe = /^[=+\-@\t\r]/.test(text) ? `'${text}` : text;
    return `"${safe.replaceAll('"', '""')}"`;
}
