import { Head, Link, usePage } from '@inertiajs/react';
import { useState } from 'react';
import AppLayout from '../../layouts/AppLayout';

type Sale = {
    number: string;
    sold_at: string;
    subtotal: number;
    discount_total: number;
    tax_total: number;
    total: number;
    paid_total: number;
    change_total: number;
    status: string;
    note: string | null;
};
type Item = { product_name: string; sku: string; quantity: string; unit_price: number; line_total: number };
type Payment = { name: string; amount: number; recorded_as: string };
type ReturnReceipt = {
    id: number;
    number: string;
    reason: string;
    amount: number;
    returned_at: string;
    payment_method: string;
    recorded_as: string;
    reference: string | null;
};
type ReturnItem = { sale_return_id: number; product_name: string; quantity: string; restock: boolean };
type Props = {
    sale: Sale;
    items: Item[];
    payments: Payment[];
    returns: ReturnReceipt[];
    returnItems: ReturnItem[];
    outlet: { name: string; address: string | null; phone: string | null };
};
const money = new Intl.NumberFormat('id-ID', { style: 'currency', currency: 'IDR', maximumFractionDigits: 0 });

export default function Receipt() {
    const { sale, items, payments, outlet, returns, returnItems } = usePage<Props>().props;
    const [width, setWidth] = useState<'58mm' | '80mm'>('80mm');
    return (
        <AppLayout title="Struk transaksi">
            <Head title={`Struk ${sale.number}`} />
            <div className="mb-5 flex flex-wrap items-center justify-between gap-3 print:hidden">
                <Link href="/sales" className="text-sm font-semibold text-[var(--pos-primary)] hover:underline">
                    ← Kembali ke transaksi
                </Link>
                <div className="flex items-center gap-2">
                    <label htmlFor="receipt-width" className="text-sm text-[var(--pos-secondary)]">
                        Lebar kertas
                    </label>
                    <select
                        id="receipt-width"
                        value={width}
                        onChange={(e) => setWidth(e.target.value as '58mm' | '80mm')}
                        className="rounded-lg border border-[var(--pos-border)] bg-[var(--pos-surface)] px-3 py-2 text-sm"
                    >
                        <option>58mm</option>
                        <option>80mm</option>
                    </select>
                    <button
                        type="button"
                        onClick={() => window.print()}
                        className="pos-button min-h-10 px-4 py-2 text-sm"
                    >
                        Cetak / simpan PDF
                    </button>
                </div>
            </div>
            <article
                data-receipt-width={width}
                className="receipt-paper mx-auto rounded-xl border border-[var(--pos-border)] bg-[var(--pos-surface)] p-6 text-sm shadow-[0_4px_16px_rgba(28,25,23,0.06)]"
            >
                <header className="border-b border-dashed border-[var(--pos-border)] pb-4 text-center">
                    <h2 className="text-lg font-semibold">{outlet.name}</h2>
                    {outlet.address && (
                        <p className="mx-auto mt-1 max-w-[36ch] text-xs leading-4 text-[var(--pos-secondary)]">
                            {outlet.address}
                        </p>
                    )}
                    {outlet.phone && <p className="mt-1 text-xs">{outlet.phone}</p>}
                    <p className="mt-3 font-mono text-xs">{sale.number}</p>
                    <p className="mt-1 text-xs">{new Date(sale.sold_at).toLocaleString('id-ID')}</p>
                </header>
                <div className="space-y-3 border-b border-dashed border-[var(--pos-border)] py-4">
                    {items.map((item, i) => (
                        <div key={`${item.sku}-${i}`}>
                            <div className="font-medium">{item.product_name}</div>
                            <div className="mt-1 flex justify-between gap-2 text-xs text-[var(--pos-secondary)]">
                                <span>
                                    {item.quantity} × {money.format(item.unit_price)}
                                </span>
                                <span className="font-medium tabular-nums text-[var(--pos-ink)]">
                                    {money.format(item.line_total)}
                                </span>
                            </div>
                        </div>
                    ))}
                </div>
                <dl className="space-y-2 border-b border-dashed border-[var(--pos-border)] py-4">
                    <Row label="Subtotal" amount={sale.subtotal} />
                    <Row label="Diskon" amount={sale.discount_total} />
                    <Row label="Pajak" amount={sale.tax_total} />
                    <Row label="Total" amount={sale.total} strong />
                </dl>
                <div className="space-y-2 border-b border-dashed border-[var(--pos-border)] py-4">
                    {payments.map((payment, i) => (
                        <div key={i} className="flex justify-between gap-2 text-xs">
                            <span>
                                {payment.name}
                                {payment.recorded_as === 'manual' ? ' · dicatat manual' : ''}
                            </span>
                            <span className="tabular-nums">{money.format(payment.amount)}</span>
                        </div>
                    ))}
                    <Row label="Dibayar" amount={sale.paid_total} />
                    <Row label="Kembalian" amount={sale.change_total} />
                </div>
                {sale.note && (
                    <p className="border-b border-dashed border-[var(--pos-border)] py-3 text-xs">
                        Catatan: {sale.note}
                    </p>
                )}
                <footer className="pt-4 text-center text-xs leading-5 text-[var(--pos-secondary)]">
                    Terima kasih telah berbelanja.
                    <br />
                    Simpan struk ini sebagai bukti transaksi.
                </footer>
            </article>
            {returns.length > 0 && (
                <section
                    aria-labelledby="return-history-heading"
                    className="mx-auto mt-6 max-w-3xl rounded-xl border border-[var(--pos-border)] bg-[var(--pos-surface)] p-5 print:hidden"
                >
                    <div className="mb-4">
                        <h2 id="return-history-heading" className="text-lg font-semibold">
                            Riwayat retur dan refund
                        </h2>
                        <p className="mt-1 text-sm text-[var(--pos-secondary)]">
                            Catatan pengembalian dana untuk transaksi ini.
                        </p>
                    </div>
                    <div className="space-y-4">
                        {returns.map((ret) => (
                            <article
                                key={ret.id}
                                className="border-t border-[var(--pos-border)] pt-4 first:border-0 first:pt-0"
                            >
                                <div className="flex flex-wrap items-start justify-between gap-3">
                                    <div>
                                        <p className="font-mono text-xs font-semibold">{ret.number}</p>
                                        <p className="mt-1 text-sm">{ret.reason}</p>
                                        <p className="mt-1 text-xs text-[var(--pos-muted)]">
                                            {new Date(ret.returned_at).toLocaleString('id-ID')}
                                        </p>
                                    </div>
                                    <p className="text-sm font-semibold tabular-nums">{money.format(ret.amount)}</p>
                                </div>
                                <ul className="mt-3 space-y-1 text-xs text-[var(--pos-secondary)]">
                                    {returnItems
                                        .filter((line) => line.sale_return_id === ret.id)
                                        .map((line, index) => (
                                            <li key={`${line.product_name}-${index}`}>
                                                {line.product_name} · {line.quantity}
                                                {line.restock ? ' · stok dikembalikan' : ' · tidak masuk stok'}
                                            </li>
                                        ))}
                                </ul>
                                <p className="mt-3 text-xs text-[var(--pos-secondary)]">
                                    Dikembalikan melalui {ret.payment_method}
                                    {ret.recorded_as === 'manual' ? ' (dicatat manual)' : ''}
                                    {ret.reference ? ` · Referensi ${ret.reference}` : ''}
                                </p>
                            </article>
                        ))}
                    </div>
                </section>
            )}
        </AppLayout>
    );
}

function Row({ label, amount, strong = false }: { label: string; amount: number; strong?: boolean }) {
    return (
        <div className={`flex justify-between gap-2 ${strong ? 'text-sm font-semibold' : 'text-xs'}`}>
            <dt>{label}</dt>
            <dd className="tabular-nums">{money.format(amount)}</dd>
        </div>
    );
}
