import { Head, router, usePage } from '@inertiajs/react';
import type { FormEvent } from 'react';
import { useState } from 'react';
import AppLayout from '../../layouts/AppLayout';

type Summary = {
    transactions: number;
    gross_sales: number;
    discounts: number;
    refunds: number;
    net_sales: number;
    cost_of_goods: number;
    gross_profit: number;
    approved_expenses: number;
    estimated_operating_profit: number;
    average_sale: number;
};
type TopProduct = { name: string; quantity: string; sales: number };
type Breakdown = { name: string; count: string; total: number };
type Props = {
    summary: Summary;
    topProducts: TopProduct[];
    categorySales: Breakdown[];
    paymentMix: Breakdown[];
    cashierSales: Breakdown[];
    from: string;
    to: string;
};
const money = new Intl.NumberFormat('id-ID', { style: 'currency', currency: 'IDR', maximumFractionDigits: 0 });

export default function SalesReport() {
    const { summary, topProducts, categorySales, paymentMix, cashierSales, from, to } = usePage<Props>().props;
    const [start, setStart] = useState(from);
    const [end, setEnd] = useState(to);

    function filter(event: FormEvent) {
        event.preventDefault();
        router.get('/reports/sales', { from: start, to: end }, { preserveState: true });
    }

    function exportCsv() {
        const rows: (string | number)[][] = [
            ['Laporan penjualan', from, to],
            ['Metrik', 'Nilai'],
            ['Transaksi', summary.transactions],
            ['Penjualan kotor (IDR)', summary.gross_sales],
            ['Diskon (IDR)', summary.discounts],
            ['Refund (IDR)', summary.refunds],
            ['Penjualan bersih (IDR)', summary.net_sales],
            ['HPP setelah retur (IDR)', summary.cost_of_goods],
            ['Laba kotor (IDR)', summary.gross_profit],
            ['Pengeluaran operasional disetujui (IDR)', summary.approved_expenses],
            ['Estimasi laba operasional tercatat (IDR)', summary.estimated_operating_profit],
            ['Rata-rata transaksi (IDR)', summary.average_sale],
            [],
            ['Produk terlaris', 'Unit terjual sebelum retur', 'Nilai item (IDR)'],
            ...topProducts.map((product) => [product.name, product.quantity, product.sales]),
            [],
            ['Penjualan per kategori', 'Unit terjual', 'Nilai item (IDR)'],
            ...categorySales.map((row) => [row.name, row.count, row.total]),
            [],
            ['Pembayaran per metode', 'Jumlah pembayaran', 'Nilai pembayaran (IDR)'],
            ...paymentMix.map((row) => [row.name, row.count, row.total]),
            [],
            ['Penjualan per kasir', 'Transaksi', 'Nilai transaksi (IDR)'],
            ...cashierSales.map((row) => [row.name, row.count, row.total]),
        ];
        const csv = rows.map((row) => row.map(csvValue).join(',')).join('\r\n');
        const file = new Blob([`\uFEFF${csv}`], { type: 'text/csv;charset=utf-8' });
        const link = document.createElement('a');
        link.href = URL.createObjectURL(file);
        link.download = `laporan-penjualan-${from}-${to}.csv`;
        link.click();
        URL.revokeObjectURL(link.href);
    }

    return (
        <AppLayout title="Laporan penjualan">
            <Head title="Laporan penjualan" />
            <div className="sales-report">
                <div className="mb-6 flex flex-col justify-between gap-4 lg:flex-row lg:items-end">
                    <div>
                        <h2 className="text-2xl font-semibold tracking-[-0.025em]">Laporan penjualan</h2>
                        <p className="mt-1 text-sm text-[var(--pos-secondary)]">
                            Ringkasan penjualan dan retur outlet yang sedang dipilih.
                        </p>
                    </div>
                    <div className="print-hide flex flex-wrap items-end gap-3">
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
                    aria-label="Ringkasan keuangan"
                    className="rounded-xl border border-[var(--pos-border)] bg-[var(--pos-surface)] px-5 py-2"
                >
                    <div className="grid divide-y divide-[var(--pos-border)] sm:grid-cols-2 sm:divide-y-0 lg:grid-cols-4">
                        <Metric label="Transaksi" value={summary.transactions.toLocaleString('id-ID')} />
                        <Metric label="Penjualan kotor" value={money.format(summary.gross_sales)} />
                        <Metric label="Diskon" value={money.format(summary.discounts)} />
                        <Metric label="Refund" value={money.format(summary.refunds)} />
                        <Metric label="Penjualan bersih" value={money.format(summary.net_sales)} strong />
                        <Metric label="HPP setelah retur" value={money.format(summary.cost_of_goods)} />
                        <Metric label="Laba kotor" value={money.format(summary.gross_profit)} strong />
                        <Metric label="Pengeluaran disetujui" value={money.format(summary.approved_expenses)} />
                        <Metric
                            label="Estimasi laba operasional tercatat"
                            value={money.format(summary.estimated_operating_profit)}
                            strong
                        />
                        <Metric label="Rata-rata transaksi" value={money.format(summary.average_sale)} />
                    </div>
                    <p className="border-t border-[var(--pos-border)] py-3 text-xs leading-5 text-[var(--pos-muted)]">
                        Laba kotor dikurangi pengeluaran operasional yang disetujui pada periode ini. Angka operasional
                        masih estimasi dari biaya yang dicatat di aplikasi dan belum mencakup pajak penghasilan atau
                        biaya yang belum direkam.
                    </p>
                </section>

                <section className="mt-7 overflow-hidden rounded-xl border border-[var(--pos-border)] bg-[var(--pos-surface)]">
                    <div className="border-b border-[var(--pos-border)] px-5 py-4">
                        <h3 className="font-semibold">Produk terlaris</h3>
                        <p className="mt-1 text-sm text-[var(--pos-secondary)]">
                            Unit terjual dan nilai item sebelum retur.
                        </p>
                    </div>
                    <div className="overflow-x-auto">
                        <table className="w-full min-w-[560px] text-sm">
                            <thead className="bg-[var(--pos-raised)] text-xs uppercase tracking-wide text-[var(--pos-secondary)]">
                                <tr>
                                    <th className="px-5 py-3 text-left">Produk</th>
                                    <th className="px-5 py-3 text-right">Unit terjual</th>
                                    <th className="px-5 py-3 text-right">Nilai item</th>
                                </tr>
                            </thead>
                            <tbody className="divide-y divide-[var(--pos-border)]">
                                {topProducts.map((product) => (
                                    <tr key={product.name}>
                                        <td className="px-5 py-3 font-medium">{product.name}</td>
                                        <td className="px-5 py-3 text-right tabular-nums">
                                            {Number(product.quantity).toLocaleString('id-ID')}
                                        </td>
                                        <td className="px-5 py-3 text-right tabular-nums">
                                            {money.format(product.sales)}
                                        </td>
                                    </tr>
                                ))}
                                {topProducts.length === 0 && (
                                    <tr>
                                        <td colSpan={3} className="px-5 py-12 text-center text-[var(--pos-secondary)]">
                                            Belum ada transaksi pada rentang tanggal ini.
                                        </td>
                                    </tr>
                                )}
                            </tbody>
                        </table>
                    </div>
                </section>

                <div className="mt-7 grid gap-5 xl:grid-cols-2">
                    <BreakdownTable
                        title="Penjualan per kategori"
                        description="Nilai item sebelum retur, berdasarkan kategori produk saat ini."
                        rows={categorySales}
                        countLabel="Unit"
                    />
                    <BreakdownTable
                        title="Metode pembayaran"
                        description="Jumlah pembayaran yang tercatat pada transaksi di periode ini."
                        rows={paymentMix}
                        countLabel="Pembayaran"
                    />
                    <BreakdownTable
                        title="Penjualan per kasir"
                        description="Transaksi selesai berdasarkan kasir untuk outlet ini."
                        rows={cashierSales}
                        countLabel="Transaksi"
                    />
                </div>
            </div>
        </AppLayout>
    );
}

function csvValue(value: string | number) {
    const text = String(value);
    const safe = /^[=+\-@\t\r]/.test(text) ? `'${text}` : text;
    return `"${safe.replaceAll('"', '""')}"`;
}

function Metric({ label, value, strong = false }: { label: string; value: string; strong?: boolean }) {
    return (
        <div className="min-w-0 px-3 py-4 sm:px-4">
            <p className="text-xs text-[var(--pos-secondary)]">{label}</p>
            <p className={`mt-1 truncate tabular-nums ${strong ? 'text-base font-semibold' : 'text-sm font-medium'}`}>
                {value}
            </p>
        </div>
    );
}

function BreakdownTable({
    title,
    description,
    rows,
    countLabel,
}: {
    title: string;
    description: string;
    rows: Breakdown[];
    countLabel: string;
}) {
    return (
        <section className="overflow-hidden rounded-xl border border-[var(--pos-border)] bg-[var(--pos-surface)]">
            <div className="border-b border-[var(--pos-border)] px-5 py-4">
                <h3 className="font-semibold">{title}</h3>
                <p className="mt-1 text-sm text-[var(--pos-secondary)]">{description}</p>
            </div>
            <div className="overflow-x-auto">
                <table className="w-full min-w-[420px] text-sm">
                    <thead className="bg-[var(--pos-raised)] text-xs uppercase tracking-wide text-[var(--pos-secondary)]">
                        <tr>
                            <th className="px-5 py-3 text-left">Nama</th>
                            <th className="px-4 py-3 text-right">{countLabel}</th>
                            <th className="px-5 py-3 text-right">Nilai</th>
                        </tr>
                    </thead>
                    <tbody className="divide-y divide-[var(--pos-border)]">
                        {rows.map((row) => (
                            <tr key={row.name}>
                                <td className="px-5 py-3 font-medium">{row.name}</td>
                                <td className="px-4 py-3 text-right tabular-nums">
                                    {Number(row.count).toLocaleString('id-ID')}
                                </td>
                                <td className="px-5 py-3 text-right tabular-nums">{money.format(row.total)}</td>
                            </tr>
                        ))}
                        {rows.length === 0 && (
                            <tr>
                                <td colSpan={3} className="px-5 py-10 text-center text-[var(--pos-secondary)]">
                                    Belum ada data pada rentang ini.
                                </td>
                            </tr>
                        )}
                    </tbody>
                </table>
            </div>
        </section>
    );
}
