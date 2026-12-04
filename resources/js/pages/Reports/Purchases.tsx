import { Head, router, usePage } from '@inertiajs/react';
import type { FormEvent } from 'react';
import { useState } from 'react';
import AppLayout from '../../layouts/AppLayout';

type Summary = {
    orders: number;
    ordered_value: number;
    received_value: number;
    outstanding_orders: number;
    supplier_payable: number;
};
type SupplierRow = {
    name: string;
    orders: number;
    ordered: number;
    paid: number;
    returned: number;
    outstanding: number;
};
type OrderRow = {
    id: number;
    number: string;
    supplier: string;
    receiving_status: string;
    payment_status: string;
    total: number;
    paid: number;
    returned: number;
    outstanding: number;
    ordered_at: string | null;
};
type Props = {
    summary: Summary;
    suppliers: SupplierRow[];
    outstandingOrders: OrderRow[];
    from: string;
    to: string;
};

const money = new Intl.NumberFormat('id-ID', { style: 'currency', currency: 'IDR', maximumFractionDigits: 0 });
const statuses: Record<string, string> = {
    ordered: 'Dipesan',
    partially_received: 'Diterima sebagian',
    received: 'Diterima',
    unpaid: 'Belum dibayar',
    partial: 'Dibayar sebagian',
};

export default function PurchasesReport() {
    const { summary, suppliers, outstandingOrders, from, to } = usePage<Props>().props;
    const [start, setStart] = useState(from);
    const [end, setEnd] = useState(to);

    function filter(event: FormEvent) {
        event.preventDefault();
        router.get('/reports/purchases', { from: start, to: end }, { preserveState: true });
    }

    function exportCsv() {
        const rows: (string | number)[][] = [
            ['Laporan pembelian', from, to],
            ['Metrik', 'Nilai'],
            ['Purchase order', summary.orders],
            ['Nilai purchase order (IDR)', summary.ordered_value],
            ['Nilai barang diterima berdasar harga beli unit (IDR)', summary.received_value],
            ['Purchase order terbuka', summary.outstanding_orders],
            ['Utang supplier terbuka (IDR)', summary.supplier_payable],
            [],
            ['Supplier', 'Order', 'Dipesan (IDR)', 'Dibayar (IDR)', 'Retur (IDR)', 'Terutang (IDR)'],
            ...suppliers.map((supplier) => [
                supplier.name,
                supplier.orders,
                supplier.ordered,
                supplier.paid,
                supplier.returned,
                supplier.outstanding,
            ]),
        ];
        const csv = rows.map((row) => row.map(csvValue).join(',')).join('\r\n');
        const file = new Blob([`\uFEFF${csv}`], { type: 'text/csv;charset=utf-8' });
        const link = document.createElement('a');
        link.href = URL.createObjectURL(file);
        link.download = `laporan-pembelian-${from}-${to}.csv`;
        link.click();
        URL.revokeObjectURL(link.href);
    }

    return (
        <AppLayout title="Laporan pembelian">
            <Head title="Laporan pembelian" />
            <div className="print-hide mb-6 flex flex-col justify-between gap-4 lg:flex-row lg:items-end">
                <div>
                    <h2 className="font-display text-2xl font-semibold tracking-[-0.025em]">Laporan pembelian</h2>
                    <p className="mt-1 text-sm text-[var(--pos-secondary)]">
                        Pengadaan dan penerimaan barang outlet yang dipilih.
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
                aria-label="Ringkasan pembelian"
                className="rounded-xl border border-[var(--pos-border)] bg-[var(--pos-surface)] px-5 py-2"
            >
                <div className="grid divide-y divide-[var(--pos-border)] sm:grid-cols-2 sm:divide-y-0 lg:grid-cols-5">
                    <Metric label="Purchase order" value={summary.orders.toLocaleString('id-ID')} />
                    <Metric label="Nilai dipesan" value={money.format(summary.ordered_value)} />
                    <Metric label="Nilai barang diterima" value={money.format(summary.received_value)} />
                    <Metric label="Order belum lunas" value={summary.outstanding_orders.toLocaleString('id-ID')} />
                    <Metric label="Utang supplier" value={money.format(summary.supplier_payable)} strong />
                </div>
                <p className="border-t border-[var(--pos-border)] py-3 text-xs leading-5 text-[var(--pos-muted)]">
                    Nilai penerimaan dihitung dari kuantitas diterima dikali harga beli per unit pada order. Saldo
                    terutang memperhitungkan pembayaran dan retur yang tercatat; cocokkan dengan tagihan supplier
                    sebelum pembayaran.
                </p>
            </section>

            <section className="mt-7 overflow-hidden rounded-xl border border-[var(--pos-border)] bg-[var(--pos-surface)]">
                <header className="border-b border-[var(--pos-border)] px-5 py-4">
                    <h3 className="font-semibold">Pembelian berdasarkan supplier</h3>
                    <p className="mt-1 text-sm text-[var(--pos-secondary)]">
                        Purchase order yang dibuat pada rentang tanggal terpilih.
                    </p>
                </header>
                <div className="overflow-x-auto">
                    <table className="w-full min-w-[760px] text-sm">
                        <thead className="bg-[var(--pos-raised)] text-xs uppercase tracking-wide text-[var(--pos-secondary)]">
                            <tr>
                                <th className="px-5 py-3 text-left">Supplier</th>
                                <th className="px-4 py-3 text-right">Order</th>
                                <th className="px-4 py-3 text-right">Dipesan</th>
                                <th className="px-4 py-3 text-right">Dibayar</th>
                                <th className="px-4 py-3 text-right">Retur</th>
                                <th className="px-5 py-3 text-right">Terutang</th>
                            </tr>
                        </thead>
                        <tbody className="divide-y divide-[var(--pos-border)]">
                            {suppliers.map((supplier) => (
                                <tr key={supplier.name}>
                                    <td className="px-5 py-3 font-medium">{supplier.name}</td>
                                    <td className="px-4 py-3 text-right tabular-nums">
                                        {supplier.orders.toLocaleString('id-ID')}
                                    </td>
                                    <td className="px-4 py-3 text-right tabular-nums">
                                        {money.format(supplier.ordered)}
                                    </td>
                                    <td className="px-4 py-3 text-right tabular-nums">{money.format(supplier.paid)}</td>
                                    <td className="px-4 py-3 text-right tabular-nums">
                                        {money.format(supplier.returned)}
                                    </td>
                                    <td className="px-5 py-3 text-right font-semibold tabular-nums">
                                        {money.format(supplier.outstanding)}
                                    </td>
                                </tr>
                            ))}
                            {suppliers.length === 0 && <EmptyRow columns={6} />}
                        </tbody>
                    </table>
                </div>
            </section>

            <section className="mt-7 overflow-hidden rounded-xl border border-[var(--pos-border)] bg-[var(--pos-surface)]">
                <header className="border-b border-[var(--pos-border)] px-5 py-4">
                    <h3 className="font-semibold">Purchase order belum lunas</h3>
                    <p className="mt-1 text-sm text-[var(--pos-secondary)]">
                        Order terbuka saat ini, hingga 50 catatan terlama.
                    </p>
                </header>
                <div className="overflow-x-auto">
                    <table className="w-full min-w-[820px] text-sm">
                        <thead className="bg-[var(--pos-raised)] text-xs uppercase tracking-wide text-[var(--pos-secondary)]">
                            <tr>
                                <th className="px-5 py-3 text-left">Nomor / supplier</th>
                                <th className="px-4 py-3 text-left">Penerimaan</th>
                                <th className="px-4 py-3 text-left">Pembayaran</th>
                                <th className="px-4 py-3 text-right">Total</th>
                                <th className="px-5 py-3 text-right">Terutang</th>
                            </tr>
                        </thead>
                        <tbody className="divide-y divide-[var(--pos-border)]">
                            {outstandingOrders.map((order) => (
                                <tr key={order.id}>
                                    <td className="px-5 py-3">
                                        <p className="font-mono text-xs">{order.number}</p>
                                        <p className="mt-1 font-medium">{order.supplier}</p>
                                    </td>
                                    <td className="px-4 py-3">
                                        {statuses[order.receiving_status] ?? order.receiving_status}
                                    </td>
                                    <td className="px-4 py-3">
                                        {statuses[order.payment_status] ?? order.payment_status}
                                    </td>
                                    <td className="px-4 py-3 text-right tabular-nums">{money.format(order.total)}</td>
                                    <td className="px-5 py-3 text-right font-semibold tabular-nums">
                                        {money.format(order.outstanding)}
                                    </td>
                                </tr>
                            ))}
                            {outstandingOrders.length === 0 && <EmptyRow columns={5} />}
                        </tbody>
                    </table>
                </div>
            </section>
        </AppLayout>
    );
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

function EmptyRow({ columns }: { columns: number }) {
    return (
        <tr>
            <td colSpan={columns} className="px-5 py-12 text-center text-[var(--pos-secondary)]">
                Belum ada data pada rentang laporan ini.
            </td>
        </tr>
    );
}

function csvValue(value: string | number) {
    const text = String(value);
    const safe = /^[=+\-@\t\r]/.test(text) ? `'${text}` : text;
    return `"${safe.replaceAll('"', '""')}"`;
}
