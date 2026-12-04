import { Head, Link, router, usePage } from '@inertiajs/react';
import AppLayout from '../../layouts/AppLayout';

type Product = { id: number; name: string; sku: string; is_active: boolean };
type PriceChange = {
    id: number;
    user_name: string | null;
    price_type: string;
    old_price: number | null;
    new_price: number;
    changed_at: string;
};
type Props = {
    product: Product;
    history: {
        data: PriceChange[];
        links: { url: string | null; label: string; active: boolean }[];
        total: number;
    };
};
const money = new Intl.NumberFormat('id-ID', { style: 'currency', currency: 'IDR', maximumFractionDigits: 0 });

export default function ProductPrices() {
    const { product, history } = usePage<Props>().props;

    return (
        <AppLayout title="Riwayat harga">
            <Head title={`Riwayat harga · ${product.name}`} />
            <div className="mb-5">
                <Link href="/products" className="text-sm font-semibold text-[var(--pos-primary)] hover:underline">
                    ← Kembali ke produk
                </Link>
            </div>
            <header className="mb-6 flex flex-wrap items-end justify-between gap-3">
                <div>
                    <p className="font-mono text-xs text-[var(--pos-muted)]">{product.sku}</p>
                    <h2 className="mt-1 text-2xl font-semibold tracking-[-0.025em]">Riwayat harga · {product.name}</h2>
                    <p className="mt-1 text-sm text-[var(--pos-secondary)]">
                        Perubahan harga beli dan jual tercatat bersama pengguna yang mengubahnya.
                    </p>
                </div>
                <p className="text-sm text-[var(--pos-secondary)]">{history.total.toLocaleString('id-ID')} perubahan</p>
            </header>

            <section className="overflow-hidden rounded-xl border border-[var(--pos-border)] bg-[var(--pos-surface)]">
                <div className="overflow-x-auto">
                    <table className="w-full min-w-[680px] text-sm">
                        <thead className="bg-[var(--pos-raised)] text-xs uppercase tracking-wide text-[var(--pos-secondary)]">
                            <tr>
                                <th className="px-5 py-3 text-left">Waktu</th>
                                <th className="px-4 py-3 text-left">Jenis harga</th>
                                <th className="px-4 py-3 text-right">Sebelumnya</th>
                                <th className="px-4 py-3 text-right">Harga baru</th>
                                <th className="px-5 py-3 text-left">Diubah oleh</th>
                            </tr>
                        </thead>
                        <tbody className="divide-y divide-[var(--pos-border)]">
                            {history.data.map((change) => (
                                <tr key={change.id}>
                                    <td className="px-5 py-3 text-[var(--pos-secondary)]">
                                        {new Date(change.changed_at).toLocaleString('id-ID', {
                                            timeZone: 'Asia/Jakarta',
                                        })}
                                    </td>
                                    <td className="px-4 py-3 font-medium">
                                        {change.price_type === 'selling' ? 'Harga jual' : 'Harga beli'}
                                    </td>
                                    <td className="px-4 py-3 text-right tabular-nums">
                                        {change.old_price === null ? '—' : money.format(change.old_price)}
                                    </td>
                                    <td className="px-4 py-3 text-right font-semibold tabular-nums">
                                        {money.format(change.new_price)}
                                    </td>
                                    <td className="px-5 py-3 text-[var(--pos-secondary)]">
                                        {change.user_name ?? 'Pengguna dihapus'}
                                    </td>
                                </tr>
                            ))}
                            {history.data.length === 0 && (
                                <tr>
                                    <td colSpan={5} className="px-5 py-14 text-center text-[var(--pos-secondary)]">
                                        Belum ada perubahan harga.
                                    </td>
                                </tr>
                            )}
                        </tbody>
                    </table>
                </div>
                {history.links.length > 3 && (
                    <nav
                        aria-label="Halaman riwayat harga"
                        className="flex justify-end gap-1 border-t border-[var(--pos-border)] p-3"
                    >
                        {history.links.map((link, index) => (
                            <button
                                type="button"
                                key={`${link.label}-${index}`}
                                disabled={!link.url || link.active}
                                onClick={() => link.url && router.get(link.url, {}, { preserveState: true })}
                                className={`min-h-10 min-w-10 rounded-md px-3 text-sm ${link.active ? 'bg-[var(--pos-primary)] text-[var(--pos-surface)]' : 'border border-[var(--pos-border)] hover:bg-[var(--pos-raised)]'} disabled:cursor-default disabled:opacity-50`}
                                dangerouslySetInnerHTML={{ __html: link.label }}
                            />
                        ))}
                    </nav>
                )}
            </section>
        </AppLayout>
    );
}
