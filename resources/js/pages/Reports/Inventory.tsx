import { Head, router, usePage } from '@inertiajs/react';
import type { FormEvent } from 'react';
import { useState } from 'react';
import AppLayout from '../../layouts/AppLayout';
import ReportHeader from '../../components/reports/ReportHeader';

type Row = {
    product_id: number;
    name: string;
    sku: string;
    quantity: string;
    average_unit_cost: string;
    valuation: number;
};
type MovementBreakdown = { kind: string; entries: number; net_quantity: string; gross_value: string };
type MovementRow = {
    id: number;
    name: string;
    sku: string;
    kind: string;
    quantity_change: string;
    unit_cost: string;
    reason: string | null;
    created_at: string;
};
type ExpiryRow = {
    id: number;
    name: string;
    sku: string;
    batch_number: string | null;
    expires_on: string | null;
    expired: boolean;
    quantity: string;
    unit_cost: string;
    valuation: number;
};
type SlowMovingRow = {
    product_id: number;
    name: string;
    sku: string;
    quantity: string;
    last_sold_at: string | null;
    days_since_sale: number;
};
type Props = {
    rows: Row[];
    links: { url: string | null; label: string; active: boolean }[];
    total: number;
    search: string;
    summary: { products: number; units: string; value: number };
    movementBreakdown: MovementBreakdown[];
    movementRows: MovementRow[];
    expiryRows: ExpiryRow[];
    slowMoving: SlowMovingRow[];
    from: string;
    to: string;
};
const money = new Intl.NumberFormat('id-ID', { style: 'currency', currency: 'IDR', maximumFractionDigits: 0 });
const quantityFormat = new Intl.NumberFormat('id-ID', { maximumFractionDigits: 3 });
const dateFormat = new Intl.DateTimeFormat('id-ID', { dateStyle: 'medium', timeZone: 'Asia/Jakarta' });
const movementLabels: Record<string, string> = {
    product_stock_set: 'Stok awal produk',
    purchase_receipt: 'Penerimaan pembelian',
    purchase_return: 'Retur pembelian',
    sale: 'Penjualan',
    sale_return: 'Retur penjualan',
    sale_void: 'Pembatalan penjualan',
    adjustment_in: 'Penyesuaian masuk',
    adjustment_out: 'Penyesuaian keluar',
    opname_in: 'Stock opname masuk',
    opname_out: 'Stock opname keluar',
    transfer_in: 'Transfer masuk',
    transfer_out: 'Transfer keluar',
    stock_opname: 'Stock opname',
};

export default function InventoryReport() {
    const { rows, links, total, search, summary, movementBreakdown, movementRows, expiryRows, slowMoving, from, to } =
        usePage<Props>().props;
    const [query, setQuery] = useState(search);
    const [start, setStart] = useState(from);
    const [end, setEnd] = useState(to);

    function filter(event: FormEvent) {
        event.preventDefault();
        router.get(
            '/reports/inventory',
            { q: query.trim() || undefined, from: start, to: end },
            { preserveState: true },
        );
    }

    function exportPage() {
        const values: (string | number)[][] = [
            ['Laporan persediaan', from, to],
            ['Produk', 'SKU', 'Kuantitas', 'Biaya rata-rata/unit (IDR)', 'Nilai persediaan (IDR)'],
            ...rows.map((row) => [row.name, row.sku, row.quantity, row.average_unit_cost, row.valuation]),
            [],
            ['Jenis pergerakan', 'Jumlah catatan', 'Perubahan bersih', 'Estimasi nilai pergerakan (IDR)'],
            ...movementBreakdown.map((row) => [
                movementLabel(row.kind),
                row.entries,
                row.net_quantity,
                row.gross_value,
            ]),
            [],
            ['Pergerakan terbaru', 'SKU', 'Jenis', 'Kuantitas', 'Biaya/unit (IDR)', 'Waktu', 'Alasan'],
            ...movementRows.map((row) => [
                row.name,
                row.sku,
                movementLabel(row.kind),
                row.quantity_change,
                row.unit_cost,
                row.created_at,
                row.reason ?? '',
            ]),
            [],
            [
                'Produk kedaluwarsa/mendekati kedaluwarsa',
                'SKU',
                'Batch',
                'Tanggal kedaluwarsa',
                'Kuantitas',
                'Nilai (IDR)',
            ],
            ...expiryRows.map((row) => [
                row.name,
                row.sku,
                row.batch_number ?? '',
                row.expires_on ?? '',
                row.quantity,
                row.valuation,
            ]),
            [],
            ['Stok lambat bergerak (≥90 hari tanpa penjualan)', 'SKU', 'Kuantitas', 'Hari sejak penjualan terakhir'],
            ...slowMoving.map((row) => [row.name, row.sku, row.quantity, row.days_since_sale]),
        ];
        const csv = values.map((line) => line.map(csvValue).join(',')).join('\r\n');
        const file = new Blob([`\uFEFF${csv}`], { type: 'text/csv;charset=utf-8' });
        const url = URL.createObjectURL(file);
        const link = document.createElement('a');
        link.href = url;
        link.download = `laporan-persediaan-${from}-${to}.csv`;
        link.click();
        URL.revokeObjectURL(url);
    }

    return (
        <AppLayout title="Valuasi persediaan">
            <Head title="Valuasi persediaan" />
            <div className="report-page">
                <ReportHeader
                    title="Valuasi persediaan"
                    description="Nilai saat ini dihitung dari stok dan biaya rata-rata tertimbang outlet aktif."
                    start={start}
                    end={end}
                    onStartChange={setStart}
                    onEndChange={setEnd}
                    onSubmit={filter}
                    filters={
                        <label className="col-span-2 min-w-0 text-sm font-semibold sm:col-span-1">
                            Cari produk
                            <input
                                aria-label="Cari produk atau SKU"
                                className="pos-input mt-1 min-h-10 w-full sm:w-48"
                                value={query}
                                onChange={(event) => setQuery(event.target.value)}
                                placeholder="Nama atau SKU"
                            />
                        </label>
                    }
                    actions={
                        <>
                            <button type="button" onClick={exportPage} className="report-action">
                                Unduh CSV
                            </button>
                            <button type="button" onClick={() => window.print()} className="report-action">
                                Cetak
                            </button>
                        </>
                    }
                />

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

                <div className="mt-7 grid gap-5 xl:grid-cols-2">
                    <section className="overflow-hidden rounded-xl border border-[var(--pos-border)] bg-[var(--pos-surface)]">
                        <header className="border-b border-[var(--pos-border)] px-5 py-4">
                            <h3 className="font-semibold">Pergerakan stok per jenis</h3>
                            <p className="mt-1 text-sm text-[var(--pos-secondary)]">
                                Perubahan {formatDate(from)} – {formatDate(to)}; nilai memakai biaya pada ledger.
                            </p>
                        </header>
                        <div className="overflow-x-auto">
                            <table className="w-full min-w-[480px] text-sm">
                                <thead className="bg-[var(--pos-raised)] text-xs uppercase tracking-wide text-[var(--pos-secondary)]">
                                    <tr>
                                        <th className="px-5 py-3 text-left">Jenis</th>
                                        <th className="px-4 py-3 text-right">Catatan</th>
                                        <th className="px-4 py-3 text-right">Kuantitas neto</th>
                                        <th className="px-5 py-3 text-right">Nilai bruto</th>
                                    </tr>
                                </thead>
                                <tbody className="divide-y divide-[var(--pos-border)]">
                                    {movementBreakdown.map((row) => (
                                        <tr key={row.kind}>
                                            <th className="px-5 py-3 text-left font-medium">
                                                {movementLabel(row.kind)}
                                            </th>
                                            <td className="px-4 py-3 text-right tabular-nums">
                                                {row.entries.toLocaleString('id-ID')}
                                            </td>
                                            <td className="px-4 py-3 text-right tabular-nums">
                                                {quantityFormat.format(Number(row.net_quantity))}
                                            </td>
                                            <td className="px-5 py-3 text-right tabular-nums">
                                                {money.format(Number(row.gross_value))}
                                            </td>
                                        </tr>
                                    ))}
                                    {movementBreakdown.length === 0 && (
                                        <EmptyRow columns={4} message="Belum ada pergerakan stok pada periode ini." />
                                    )}
                                </tbody>
                            </table>
                        </div>
                    </section>

                    <section className="overflow-hidden rounded-xl border border-[var(--pos-border)] bg-[var(--pos-surface)]">
                        <header className="border-b border-[var(--pos-border)] px-5 py-4">
                            <h3 className="font-semibold">Pergerakan terbaru</h3>
                            <p className="mt-1 text-sm text-[var(--pos-secondary)]">
                                Maksimal 100 perubahan ledger dalam periode.
                            </p>
                        </header>
                        <div className="overflow-x-auto">
                            <table className="w-full min-w-[600px] text-sm">
                                <thead className="bg-[var(--pos-raised)] text-xs uppercase tracking-wide text-[var(--pos-secondary)]">
                                    <tr>
                                        <th className="px-5 py-3 text-left">Waktu / produk</th>
                                        <th className="px-4 py-3 text-left">Jenis</th>
                                        <th className="px-4 py-3 text-right">Perubahan</th>
                                        <th className="px-5 py-3 text-right">Biaya/unit</th>
                                    </tr>
                                </thead>
                                <tbody className="divide-y divide-[var(--pos-border)]">
                                    {movementRows.map((row) => (
                                        <tr key={row.id}>
                                            <td className="px-5 py-3">
                                                <p className="font-medium">{row.name}</p>
                                                <p className="mt-0.5 text-xs text-[var(--pos-muted)]">
                                                    {row.sku} · {formatDateTime(row.created_at)}
                                                </p>
                                                {row.reason && (
                                                    <p className="mt-0.5 max-w-64 truncate text-xs text-[var(--pos-secondary)]">
                                                        {row.reason}
                                                    </p>
                                                )}
                                            </td>
                                            <td className="px-4 py-3">{movementLabel(row.kind)}</td>
                                            <td className="px-4 py-3 text-right font-medium tabular-nums">
                                                {quantityFormat.format(Number(row.quantity_change))}
                                            </td>
                                            <td className="px-5 py-3 text-right tabular-nums">
                                                {money.format(Number(row.unit_cost))}
                                            </td>
                                        </tr>
                                    ))}
                                    {movementRows.length === 0 && (
                                        <EmptyRow columns={4} message="Belum ada pergerakan stok pada periode ini." />
                                    )}
                                </tbody>
                            </table>
                        </div>
                    </section>
                </div>

                <div className="mt-5 grid gap-5 xl:grid-cols-2">
                    <section className="overflow-hidden rounded-xl border border-[var(--pos-border)] bg-[var(--pos-surface)]">
                        <header className="border-b border-[var(--pos-border)] px-5 py-4">
                            <h3 className="font-semibold">Kedaluwarsa dan mendekati tanggal kedaluwarsa</h3>
                            <p className="mt-1 text-sm text-[var(--pos-secondary)]">
                                Batch dengan stok tersisa dan tanggal kedaluwarsa sampai 90 hari ke depan.
                            </p>
                        </header>
                        <div className="overflow-x-auto">
                            <table className="w-full min-w-[580px] text-sm">
                                <thead className="bg-[var(--pos-raised)] text-xs uppercase tracking-wide text-[var(--pos-secondary)]">
                                    <tr>
                                        <th className="px-5 py-3 text-left">Produk / batch</th>
                                        <th className="px-4 py-3 text-left">Status</th>
                                        <th className="px-4 py-3 text-right">Sisa</th>
                                        <th className="px-5 py-3 text-right">Nilai biaya</th>
                                    </tr>
                                </thead>
                                <tbody className="divide-y divide-[var(--pos-border)]">
                                    {expiryRows.map((row) => (
                                        <tr key={row.id}>
                                            <td className="px-5 py-3">
                                                <p className="font-medium">{row.name}</p>
                                                <p className="mt-0.5 text-xs text-[var(--pos-muted)]">
                                                    {row.sku} · {row.batch_number || 'Tanpa nomor batch'} ·{' '}
                                                    {row.expires_on ? formatDate(row.expires_on) : 'Tanpa tanggal'}
                                                </p>
                                            </td>
                                            <td className="px-4 py-3">
                                                <span
                                                    className={
                                                        row.expired
                                                            ? 'font-semibold text-red-800'
                                                            : 'font-semibold text-amber-800'
                                                    }
                                                >
                                                    {row.expired ? 'Kedaluwarsa' : 'Segera'}
                                                </span>
                                            </td>
                                            <td className="px-4 py-3 text-right tabular-nums">
                                                {quantityFormat.format(Number(row.quantity))}
                                            </td>
                                            <td className="px-5 py-3 text-right tabular-nums">
                                                {money.format(row.valuation)}
                                            </td>
                                        </tr>
                                    ))}
                                    {expiryRows.length === 0 && (
                                        <EmptyRow
                                            columns={4}
                                            message="Tidak ada batch aktif yang kedaluwarsa dalam 90 hari."
                                        />
                                    )}
                                </tbody>
                            </table>
                        </div>
                    </section>

                    <section className="overflow-hidden rounded-xl border border-[var(--pos-border)] bg-[var(--pos-surface)]">
                        <header className="border-b border-[var(--pos-border)] px-5 py-4">
                            <h3 className="font-semibold">Stok lambat bergerak</h3>
                            <p className="mt-1 text-sm text-[var(--pos-secondary)]">
                                Stok tersedia tanpa penjualan selesai selama 90 hari atau lebih; 180 hari ditandai
                                sebagai stok mati.
                            </p>
                        </header>
                        <div className="overflow-x-auto">
                            <table className="w-full min-w-[540px] text-sm">
                                <thead className="bg-[var(--pos-raised)] text-xs uppercase tracking-wide text-[var(--pos-secondary)]">
                                    <tr>
                                        <th className="px-5 py-3 text-left">Produk</th>
                                        <th className="px-4 py-3 text-right">Stok</th>
                                        <th className="px-4 py-3 text-right">Hari tanpa penjualan</th>
                                        <th className="px-5 py-3 text-left">Kondisi</th>
                                    </tr>
                                </thead>
                                <tbody className="divide-y divide-[var(--pos-border)]">
                                    {slowMoving.map((row) => (
                                        <tr key={row.product_id}>
                                            <td className="px-5 py-3">
                                                <p className="font-medium">{row.name}</p>
                                                <p className="mt-0.5 text-xs text-[var(--pos-muted)]">
                                                    {row.sku} · Terakhir{' '}
                                                    {row.last_sold_at
                                                        ? formatDate(row.last_sold_at)
                                                        : 'belum pernah terjual'}
                                                </p>
                                            </td>
                                            <td className="px-4 py-3 text-right tabular-nums">
                                                {quantityFormat.format(Number(row.quantity))}
                                            </td>
                                            <td className="px-4 py-3 text-right tabular-nums">
                                                {row.days_since_sale.toLocaleString('id-ID')}
                                            </td>
                                            <td className="px-5 py-3 font-semibold">
                                                {row.days_since_sale >= 180 ? 'Stok mati' : 'Lambat bergerak'}
                                            </td>
                                        </tr>
                                    ))}
                                    {slowMoving.length === 0 && (
                                        <EmptyRow
                                            columns={4}
                                            message="Tidak ada stok dengan penjualan terakhir ≥90 hari."
                                        />
                                    )}
                                </tbody>
                            </table>
                        </div>
                    </section>
                </div>

                <section className="mt-7 overflow-hidden rounded-xl border border-[var(--pos-border)] bg-[var(--pos-surface)]">
                    <div className="flex items-center justify-between border-b border-[var(--pos-border)] px-5 py-4">
                        <h3 className="font-semibold">Nilai per produk</h3>
                        <span className="text-sm text-[var(--pos-secondary)]">
                            {total.toLocaleString('id-ID')} produk
                        </span>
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
                                    onClick={() =>
                                        item.url &&
                                        router.get(
                                            item.url,
                                            { q: query.trim() || undefined, from: start, to: end },
                                            { preserveState: true },
                                        )
                                    }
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
            <p className={`mt-1 break-words tabular-nums ${strong ? 'text-lg font-semibold' : 'text-sm font-medium'}`}>
                {value}
            </p>
        </div>
    );
}

function EmptyRow({ columns, message }: { columns: number; message: string }) {
    return (
        <tr>
            <td colSpan={columns} className="px-5 py-10 text-center text-[var(--pos-secondary)]">
                {message}
            </td>
        </tr>
    );
}

function movementLabel(kind: string) {
    return movementLabels[kind] ?? kind.replaceAll('_', ' ');
}

function formatDate(value: string) {
    return dateFormat.format(new Date(`${value.slice(0, 10)}T00:00:00Z`));
}

function formatDateTime(value: string) {
    return new Intl.DateTimeFormat('id-ID', {
        dateStyle: 'medium',
        timeStyle: 'short',
        timeZone: 'Asia/Jakarta',
    }).format(new Date(value));
}
