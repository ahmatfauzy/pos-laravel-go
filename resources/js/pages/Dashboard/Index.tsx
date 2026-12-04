import { Head, Link, usePage } from '@inertiajs/react';
import AppLayout from '../../layouts/AppLayout';

type Summary = {
    outlets: number;
    products: number;
    low_stock: number;
    out_of_stock: number;
    active_cashiers: number;
    gross_sales: number;
    net_sales: number;
    cost_of_goods_sold: number;
    gross_profit: number;
    transactions: number;
    average_ticket: number;
    inventory_value: number;
    products_sold: string;
};
type Sale = { id: number; number: string; total: number; status: string; sold_at: string };
type Props = {
    summary: Summary;
    topProducts: { name: string; quantity: string }[];
    paymentTotals: { name: string; amount: number }[];
    recentSales: Sale[];
    periodStart: string;
};
const money = new Intl.NumberFormat('id-ID', { style: 'currency', currency: 'IDR', maximumFractionDigits: 0 });
const number = new Intl.NumberFormat('id-ID', { maximumFractionDigits: 3 });

export default function Dashboard() {
    const { summary, topProducts, paymentTotals, recentSales, periodStart } = usePage<Props>().props;
    const metrics = [
        {
            label: 'Penjualan bersih hari ini',
            value: money.format(summary.net_sales),
            secondary: `Bruto ${money.format(summary.gross_sales)}`,
        },
        {
            label: 'Laba kotor',
            value: money.format(summary.gross_profit),
            secondary: `HPP ${money.format(summary.cost_of_goods_sold)}`,
        },
        {
            label: 'Transaksi hari ini',
            value: number.format(summary.transactions),
            secondary: `Rata-rata ${money.format(summary.average_ticket)}`,
        },
        {
            label: 'Produk terjual',
            value: number.format(Number(summary.products_sold)),
            secondary: `${number.format(summary.products)} produk aktif`,
        },
        {
            label: 'Nilai persediaan',
            value: money.format(summary.inventory_value),
            secondary: `${number.format(summary.outlets)} outlet dapat diakses`,
        },
        {
            label: 'Stok menipis',
            value: number.format(summary.low_stock),
            secondary: `${number.format(summary.out_of_stock)} produk habis`,
        },
    ];
    return (
        <AppLayout title="Dashboard">
            <Head title="Dashboard" />
            <div className="mb-6 flex flex-col justify-between gap-2 sm:flex-row sm:items-end">
                <div>
                    <h2 className="text-2xl font-semibold tracking-[-0.025em]">Ringkasan hari ini</h2>
                    <p className="mt-1 text-sm text-[var(--pos-secondary)]">
                        Penjualan dan persediaan outlet terpilih.
                    </p>
                </div>
                <p className="text-sm text-[var(--pos-muted)]">
                    {new Date(`${periodStart}T12:00:00+07:00`).toLocaleDateString('id-ID', {
                        dateStyle: 'full',
                        timeZone: 'Asia/Jakarta',
                    })}{' '}
                    · Asia/Jakarta
                </p>
            </div>

            <section
                aria-label="Metrik operasional"
                className="overflow-hidden rounded-xl border border-[var(--pos-border)] bg-[var(--pos-surface)]"
            >
                <dl className="grid grid-cols-1 divide-y divide-[var(--pos-border)] sm:grid-cols-2 sm:divide-y-0 xl:grid-cols-3">
                    {metrics.map((metric, index) => (
                        <div
                            key={metric.label}
                            className={`p-5 ${index % 2 === 1 ? 'sm:border-l sm:border-[var(--pos-border)]' : ''} ${index >= 3 ? 'xl:border-t xl:border-[var(--pos-border)]' : ''} ${index % 3 !== 0 && index >= 3 ? 'xl:border-l xl:border-[var(--pos-border)]' : ''}`}
                        >
                            <dt className="text-sm font-medium text-[var(--pos-secondary)]">{metric.label}</dt>
                            <dd className="mt-3 text-2xl font-semibold tabular-nums tracking-[-0.02em]">
                                {metric.value}
                            </dd>
                            <p className="mt-1 text-xs text-[var(--pos-muted)]">{metric.secondary}</p>
                        </div>
                    ))}
                </dl>
            </section>

            <div className="mt-5 grid gap-5 xl:grid-cols-[1.1fr_0.9fr]">
                <section className="overflow-hidden rounded-xl border border-[var(--pos-border)] bg-[var(--pos-surface)]">
                    <div className="flex items-start justify-between gap-4 border-b border-[var(--pos-border)] px-5 py-4">
                        <div>
                            <h3 className="font-semibold">Produk terlaris hari ini</h3>
                            <p className="mt-1 text-xs text-[var(--pos-muted)]">Diurutkan menurut kuantitas terjual</p>
                        </div>
                        <Link href="/sales" className="text-sm font-semibold text-[var(--pos-primary)] hover:underline">
                            Transaksi
                        </Link>
                    </div>
                    {topProducts.length ? (
                        <table className="w-full text-left text-sm">
                            <thead className="bg-[var(--pos-raised)] text-xs uppercase tracking-wide text-[var(--pos-secondary)]">
                                <tr>
                                    <th className="px-5 py-3">Produk</th>
                                    <th className="px-5 py-3 text-right">Terjual</th>
                                </tr>
                            </thead>
                            <tbody className="divide-y divide-[var(--pos-border)]">
                                {topProducts.map((item) => (
                                    <tr key={item.name}>
                                        <td className="px-5 py-3 font-medium">{item.name}</td>
                                        <td className="px-5 py-3 text-right tabular-nums">
                                            {number.format(Number(item.quantity))}
                                        </td>
                                    </tr>
                                ))}
                            </tbody>
                        </table>
                    ) : (
                        <p className="px-5 py-10 text-sm text-[var(--pos-secondary)]">
                            Belum ada penjualan pada outlet ini hari ini.
                        </p>
                    )}
                </section>
                <section className="overflow-hidden rounded-xl border border-[var(--pos-border)] bg-[var(--pos-surface)]">
                    <div className="border-b border-[var(--pos-border)] px-5 py-4">
                        <h3 className="font-semibold">Penerimaan menurut metode</h3>
                        <p className="mt-1 text-xs text-[var(--pos-muted)]">
                            Transaksi hari ini; non-tunai dicatat manual
                        </p>
                    </div>
                    {paymentTotals.length ? (
                        <dl className="divide-y divide-[var(--pos-border)]">
                            {paymentTotals.map((payment) => (
                                <div key={payment.name} className="flex justify-between gap-3 px-5 py-3 text-sm">
                                    <dt className="text-[var(--pos-secondary)]">{payment.name}</dt>
                                    <dd className="font-medium tabular-nums">{money.format(payment.amount)}</dd>
                                </div>
                            ))}
                        </dl>
                    ) : (
                        <p className="px-5 py-10 text-sm text-[var(--pos-secondary)]">
                            Belum ada pembayaran yang dicatat hari ini.
                        </p>
                    )}
                </section>
            </div>

            <section className="mt-5 overflow-hidden rounded-xl border border-[var(--pos-border)] bg-[var(--pos-surface)]">
                <div className="flex items-center justify-between border-b border-[var(--pos-border)] px-5 py-4">
                    <h3 className="font-semibold">Transaksi terbaru</h3>
                    <Link href="/sales" className="text-sm font-semibold text-[var(--pos-primary)] hover:underline">
                        Lihat semua
                    </Link>
                </div>
                {recentSales.length ? (
                    <div className="overflow-x-auto">
                        <table className="w-full min-w-[560px] text-left text-sm">
                            <thead className="bg-[var(--pos-raised)] text-xs uppercase tracking-wide text-[var(--pos-secondary)]">
                                <tr>
                                    <th className="px-5 py-3">Nomor</th>
                                    <th className="px-4 py-3">Waktu</th>
                                    <th className="px-4 py-3">Status</th>
                                    <th className="px-5 py-3 text-right">Total</th>
                                </tr>
                            </thead>
                            <tbody className="divide-y divide-[var(--pos-border)]">
                                {recentSales.map((sale) => (
                                    <tr key={sale.id}>
                                        <td className="px-5 py-3 font-mono text-xs">{sale.number}</td>
                                        <td className="px-4 py-3">
                                            {new Date(sale.sold_at).toLocaleTimeString('id-ID', {
                                                timeZone: 'Asia/Jakarta',
                                                hour: '2-digit',
                                                minute: '2-digit',
                                            })}
                                        </td>
                                        <td className="px-4 py-3">
                                            {sale.status === 'completed' ? 'Selesai' : sale.status}
                                        </td>
                                        <td className="px-5 py-3 text-right font-medium tabular-nums">
                                            {money.format(sale.total)}
                                        </td>
                                    </tr>
                                ))}
                            </tbody>
                        </table>
                    </div>
                ) : (
                    <p className="px-5 py-10 text-sm text-[var(--pos-secondary)]">
                        Transaksi outlet ini akan muncul setelah pembayaran diselesaikan.
                    </p>
                )}
            </section>
            <p className="mt-4 max-w-4xl text-xs leading-5 text-[var(--pos-muted)]">
                Laba kotor dihitung sebagai penjualan bersih dikurangi HPP transaksi yang tercatat. Angka ini belum
                mengurangi pengeluaran operasional, dan bukan laba bersih.
            </p>
        </AppLayout>
    );
}
