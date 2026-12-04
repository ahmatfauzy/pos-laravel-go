import { Head, router, usePage } from '@inertiajs/react';
import type { FormEvent } from 'react';
import { useState } from 'react';
import AppLayout from '../../layouts/AppLayout';

type Row = {
    product_id: number;
    name: string;
    sku: string;
    quantity: string;
    average_unit_cost: string;
    valuation: number;
};
type Props = {
    rows: Row[];
    links: { url: string | null; label: string; active: boolean }[];
    total: number;
    search: string;
    summary: { products: number; units: string; value: number };
};
const money = new Intl.NumberFormat('id-ID', { style: 'currency', currency: 'IDR', maximumFractionDigits: 0 });

export default function InventoryReport() {
    const { rows, links, total, search, summary } = usePage<Props>().props;
    const [query, setQuery] = useState(search);

    function filter(event: FormEvent) {
        event.preventDefault();
        router.get('/reports/inventory', { q: query.trim() || undefined }, { preserveState: true });
    }

    function exportPage() {
        const values: (string | number)[][] = [
            ['Laporan valuasi persediaan', new Date().toLocaleDateString('id-ID')],
            ['Produk', 'SKU', 'Kuantitas', 'Biaya rata-rata/unit (IDR)', 'Nilai persediaan (IDR)'],
            ...rows.map((row) => [row.name, row.sku, row.quantity, row.average_unit_cost, row.valuation]),
        ];
        const csv = values.map((line) => line.map(csvValue).join(',')).join('\r\n');
        const file = new Blob([`\uFEFF${csv}`], { type: 'text/csv;charset=utf-8' });
        const url = URL.createObjectURL(file);
        const link = document.createElement('a');
        link.href = url;
        link.download = 'valuasi-persediaan.csv';
        link.click();
        URL.revokeObjectURL(url);
    }

    return (
        <AppLayout title="Valuasi persediaan">
            <Head title="Valuasi persediaan" />
            <div className="mb-6 flex flex-col justify-between gap-4 sm:flex-row sm:items-end">
                <div>
                    <h2 className="text-2xl font-semibold tracking-[-0.025em]">Valuasi persediaan</h2>
                    <p className="mt-1 text-sm text-[var(--pos-secondary)]">
                        Nilai saat ini dihitung dari stok dan biaya rata-rata tertimbang outlet aktif.
                    </p>
                </div>
                <div className="print-hide flex flex-wrap items-end gap-2">
                    <form onSubmit={filter} className="flex gap-2">
                        <label className="sr-only" htmlFor="inventory-report-search">
                            Cari produk atau SKU
                        </label>
                        <input
                            id="inventory-report-search"
                            className="pos-input min-h-10 w-52"
                            value={query}
                            onChange={(event) => setQuery(event.target.value)}
                            placeholder="Cari produk atau SKU"
                        />
                        <button className="pos-button min-h-10 px-4">Cari</button>
                    </form>
                    <button
                        type="button"
                        onClick={exportPage}
                        className="min-h-10 rounded-lg border border-[var(--pos-border)] bg-[var(--pos-surface)] px-4 text-sm font-semibold hover:bg-[var(--pos-raised)]"
                    >
                        Unduh CSV halaman ini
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
                aria-label="Ringkasan valuasi persediaan"
                className="rounded-xl border border-[var(--pos-border)] bg-[var(--pos-surface)] px-5 py-2"
            >
                <div className="grid divide-y divide-[var(--pos-border)] sm:grid-cols-3 sm:divide-y-0">
                    <Metric label="Produk dengan catatan stok" value={summary.products.toLocaleString('id-ID')} />
                    <Metric label="Kuantitas tersedia" value={Number(summary.units).toLocaleString('id-ID')} />
                    <Metric label="Nilai persediaan" value={money.format(summary.value)} strong />
                </div>
            </section>

            <section className="mt-7 overflow-hidden rounded-xl border border-[var(--pos-border)] bg-[var(--pos-surface)]">
                <div className="flex items-center justify-between border-b border-[var(--pos-border)] px-5 py-4">
                    <h3 className="font-semibold">Nilai per produk</h3>
                    <span className="text-sm text-[var(--pos-secondary)]">{total.toLocaleString('id-ID')} produk</span>
                </div>
                <div className="overflow-x-auto">
                    <table className="w-full min-w-[720px] text-sm">
                        <thead className="bg-[var(--pos-raised)] text-xs uppercase tracking-wide text-[var(--pos-secondary)]">
                            <tr>
                                <th className="px-5 py-3 text-left">Produk</th>
                                <th className="px-5 py-3 text-left">SKU</th>
                                <th className="px-5 py-3 text-right">Stok</th>
                                <th className="px-5 py-3 text-right">Biaya rata-rata/unit</th>
                                <th className="px-5 py-3 text-right">Nilai persediaan</th>
                            </tr>
                        </thead>
                        <tbody className="divide-y divide-[var(--pos-border)]">
                            {rows.map((row) => (
                                <tr key={row.product_id}>
                                    <td className="px-5 py-3 font-medium">{row.name}</td>
                                    <td className="px-5 py-3 text-[var(--pos-secondary)]">{row.sku}</td>
                                    <td className="px-5 py-3 text-right tabular-nums">
                                        {Number(row.quantity).toLocaleString('id-ID')}
                                    </td>
                                    <td className="px-5 py-3 text-right tabular-nums">
                                        {money.format(Number(row.average_unit_cost))}
                                    </td>
                                    <td className="px-5 py-3 text-right font-semibold tabular-nums">
                                        {money.format(row.valuation)}
                                    </td>
                                </tr>
                            ))}
                            {rows.length === 0 && (
                                <tr>
                                    <td colSpan={5} className="px-5 py-12 text-center text-[var(--pos-secondary)]">
                                        Tidak ada catatan stok yang cocok dengan pencarian.
                                    </td>
                                </tr>
                            )}
                        </tbody>
                    </table>
                </div>
                {links.length > 3 && (
                    <nav
                        aria-label="Halaman laporan persediaan"
                        className="flex justify-end gap-1 border-t border-[var(--pos-border)] p-3 print-hide"
                    >
                        {links.map((item, index) => (
                            <button
                                type="button"
                                key={index}
                                disabled={!item.url || item.active}
                                onClick={() => item.url && router.get(item.url, {}, { preserveState: true })}
                                className={`min-h-10 min-w-10 rounded-md px-3 text-sm ${item.active ? 'bg-[var(--pos-primary)] text-[var(--pos-surface)]' : 'border border-[var(--pos-border)] bg-[var(--pos-surface)] hover:bg-[var(--pos-raised)]'} disabled:cursor-default disabled:opacity-50`}
                                dangerouslySetInnerHTML={{ __html: item.label }}
                            />
                        ))}
                    </nav>
                )}
            </section>
            <p className="mt-3 text-xs leading-5 text-[var(--pos-muted)]">
                Valuasi adalah estimasi nilai persediaan berdasarkan biaya rata-rata tertimbang saat ini. Nilai ini
                bukan laporan laba rugi atau penilaian harga pasar.
            </p>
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
