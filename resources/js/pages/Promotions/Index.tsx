import { Head, useForm, usePage } from '@inertiajs/react';
import type { FormEvent, ReactNode } from 'react';
import { useState } from 'react';
import SideSheet from '../../components/SideSheet';
import RupiahInput from '../../components/RupiahInput';
import AppLayout from '../../layouts/AppLayout';

type Outlet = { id: number; name: string };
type Category = { id: number; name: string };
type Promotion = {
    id: number;
    outlet_id: number | null;
    code: string;
    name: string;
    kind: 'discount' | 'bogo';
    discount_type: 'fixed' | 'percent';
    discount_value: number;
    minimum_subtotal: number;
    category_id: number | null;
    customer_only: boolean;
    buy_quantity: number;
    free_quantity: number;
    maximum_uses: number | null;
    usage_count: number;
    starts_at: string | null;
    ends_at: string | null;
    is_active: boolean;
};
type Props = { promotions: Promotion[]; outlets: Outlet[]; categories: Category[]; errors: Record<string, string[]> };
type Form = {
    code: string;
    name: string;
    kind: 'discount' | 'bogo';
    discount_type: 'fixed' | 'percent';
    discount_value: number;
    minimum_subtotal: number;
    category_id: number | '';
    customer_only: boolean;
    buy_quantity: number;
    free_quantity: number;
    maximum_uses: number | '';
    outlet_id: number | '';
    starts_at: string;
    ends_at: string;
    is_active: boolean;
};
const money = new Intl.NumberFormat('id-ID', { style: 'currency', currency: 'IDR', maximumFractionDigits: 0 });
const initial: Form = {
    code: '',
    name: '',
    kind: 'discount',
    discount_type: 'percent',
    discount_value: 10,
    minimum_subtotal: 0,
    category_id: '',
    customer_only: false,
    buy_quantity: 2,
    free_quantity: 1,
    maximum_uses: '',
    outlet_id: '',
    starts_at: '',
    ends_at: '',
    is_active: true,
};

export default function PromotionsIndex() {
    const { promotions, outlets, categories, errors } = usePage<Props>().props;
    const [selected, setSelected] = useState<Promotion | null>(null);
    const [open, setOpen] = useState(false);
    const form = useForm<Form>(initial);

    function create() {
        setSelected(null);
        form.setData(initial);
        form.clearErrors();
        setOpen(true);
    }

    function edit(promotion: Promotion) {
        setSelected(promotion);
        form.setData({
            code: promotion.code,
            name: promotion.name,
            kind: promotion.kind,
            discount_type: promotion.discount_type,
            discount_value: promotion.discount_value,
            minimum_subtotal: promotion.minimum_subtotal,
            category_id: promotion.category_id ?? '',
            customer_only: promotion.customer_only,
            buy_quantity: promotion.buy_quantity || 2,
            free_quantity: promotion.free_quantity || 1,
            maximum_uses: promotion.maximum_uses ?? '',
            outlet_id: promotion.outlet_id ?? '',
            starts_at: toJakartaInput(promotion.starts_at),
            ends_at: toJakartaInput(promotion.ends_at),
            is_active: promotion.is_active,
        });
        form.clearErrors();
        setOpen(true);
    }

    function submit(event: FormEvent) {
        event.preventDefault();
        const payload = {
            ...form.data,
            code: form.data.code.toUpperCase().trim(),
            maximum_uses: form.data.maximum_uses === '' ? null : Number(form.data.maximum_uses),
            outlet_id: form.data.outlet_id === '' ? null : Number(form.data.outlet_id),
            category_id: form.data.category_id === '' ? null : Number(form.data.category_id),
            starts_at: form.data.starts_at || null,
            ends_at: form.data.ends_at || null,
        };
        const options = { onSuccess: () => setOpen(false) };
        form.transform(() => payload);
        if (selected) form.put(`/promotions/${selected.id}`, options);
        else form.post('/promotions', options);
    }

    return (
        <AppLayout title="Promosi dan voucher">
            <Head title="Promosi dan voucher" />
            <div className="mb-6 flex flex-col justify-between gap-4 sm:flex-row sm:items-end">
                <div>
                    <h2 className="font-display text-2xl font-semibold tracking-[-0.025em]">Promosi dan voucher</h2>
                    <p className="mt-1 text-sm text-[var(--pos-secondary)]">
                        Atur kode diskon yang divalidasi ulang saat transaksi.
                    </p>
                </div>
                <button type="button" onClick={create} className="pos-button">
                    Tambah promosi
                </button>
            </div>

            <section className="overflow-hidden sm:rounded-xl sm:border sm:border-[var(--pos-border)] sm:bg-[var(--pos-surface)]">
                <div className="grid gap-3 p-3 sm:hidden">
                    {promotions.map((promotion) => (
                        <article key={promotion.id} className="rounded-lg border border-[var(--pos-border)] p-4">
                            <div className="flex items-start justify-between gap-3">
                                <div className="min-w-0">
                                    <h3 className="font-semibold">{promotion.name}</h3>
                                    <p className="mt-1 text-xs tracking-wide text-[var(--pos-secondary)]">
                                        {promotion.code}
                                    </p>
                                </div>
                                <Status active={promotion.is_active} />
                            </div>
                            <dl className="mt-3 grid grid-cols-2 gap-3 border-t border-[var(--pos-border)] pt-3 text-sm">
                                <div>
                                    <dt className="text-xs text-[var(--pos-muted)]">Promo</dt>
                                    <dd className="mt-0.5 tabular-nums">
                                        {promotion.kind === 'bogo'
                                            ? `Beli ${promotion.buy_quantity} gratis ${promotion.free_quantity}`
                                            : promotion.discount_type === 'percent'
                                              ? `${promotion.discount_value}%`
                                              : money.format(promotion.discount_value)}
                                    </dd>
                                    {promotion.category_id && (
                                        <dd className="mt-1 text-xs text-[var(--pos-muted)]">
                                            {categories.find((category) => category.id === promotion.category_id)
                                                ?.name ?? 'Kategori'}
                                        </dd>
                                    )}
                                    {promotion.minimum_subtotal > 0 && (
                                        <dd className="mt-1 text-xs text-[var(--pos-muted)]">
                                            Min. {money.format(promotion.minimum_subtotal)}
                                        </dd>
                                    )}
                                </div>
                                <div className="text-right">
                                    <dt className="text-xs text-[var(--pos-muted)]">Penggunaan</dt>
                                    <dd className="mt-0.5 tabular-nums">
                                        {promotion.usage_count.toLocaleString('id-ID')} /{' '}
                                        {promotion.maximum_uses ?? '∞'}
                                    </dd>
                                </div>
                                <div className="col-span-2 border-t border-[var(--pos-border)] pt-3">
                                    <dt className="text-xs text-[var(--pos-muted)]">Outlet</dt>
                                    <dd className="mt-0.5">
                                        {promotion.outlet_id
                                            ? (outlets.find((outlet) => outlet.id === promotion.outlet_id)?.name ??
                                              'Outlet nonaktif')
                                            : 'Semua outlet'}
                                    </dd>
                                </div>
                            </dl>
                            <button
                                type="button"
                                onClick={() => edit(promotion)}
                                className="mt-3 min-h-11 w-full rounded-lg border border-[var(--pos-border)] px-3 text-sm font-semibold hover:bg-[var(--pos-raised)]"
                            >
                                {promotion.is_active ? 'Edit promosi' : 'Edit / aktifkan'}
                            </button>
                        </article>
                    ))}
                    {promotions.length === 0 && (
                        <div className="rounded-lg border border-[var(--pos-border)] px-4 py-10 text-center">
                            <h3 className="font-display text-lg font-semibold">Belum ada promosi</h3>
                            <p className="mt-1 text-sm text-[var(--pos-secondary)]">
                                Buat kode promo untuk mulai menerapkan diskon pada checkout.
                            </p>
                        </div>
                    )}
                </div>
                <div className="hidden overflow-x-auto sm:block">
                    <table className="w-full min-w-[800px] text-left text-sm">
                        <thead className="border-b border-[var(--pos-border)] bg-[var(--pos-raised)]/60 text-xs text-[var(--pos-secondary)]">
                            <tr>
                                <th className="px-5 py-3 font-semibold">Promosi</th>
                                <th className="px-5 py-3 font-semibold">Diskon</th>
                                <th className="px-5 py-3 font-semibold">Outlet</th>
                                <th className="px-5 py-3 text-right font-semibold">Penggunaan</th>
                                <th className="px-5 py-3 font-semibold">Status</th>
                                <th className="px-5 py-3 text-right font-semibold">Aksi</th>
                            </tr>
                        </thead>
                        <tbody className="divide-y divide-[var(--pos-border)]">
                            {promotions.map((promotion) => (
                                <tr key={promotion.id}>
                                    <td className="px-5 py-4">
                                        <p className="font-semibold">{promotion.name}</p>
                                        <p className="mt-1 text-xs tracking-wide text-[var(--pos-secondary)]">
                                            {promotion.code}
                                        </p>
                                    </td>
                                    <td className="px-5 py-4 tabular-nums">
                                        {promotion.kind === 'bogo'
                                            ? `Beli ${promotion.buy_quantity} gratis ${promotion.free_quantity}`
                                            : promotion.discount_type === 'percent'
                                              ? `${promotion.discount_value}%`
                                              : money.format(promotion.discount_value)}
                                        {promotion.category_id && (
                                            <p className="mt-1 text-xs text-[var(--pos-muted)]">
                                                {categories.find((category) => category.id === promotion.category_id)
                                                    ?.name ?? 'Kategori'}
                                            </p>
                                        )}
                                        {promotion.minimum_subtotal > 0 && (
                                            <p className="mt-1 text-xs text-[var(--pos-muted)]">
                                                Min. {money.format(promotion.minimum_subtotal)}
                                            </p>
                                        )}
                                    </td>
                                    <td className="px-5 py-4">
                                        {promotion.outlet_id
                                            ? (outlets.find((outlet) => outlet.id === promotion.outlet_id)?.name ??
                                              'Outlet nonaktif')
                                            : 'Semua outlet'}
                                    </td>
                                    <td className="px-5 py-4 text-right tabular-nums">
                                        {promotion.usage_count.toLocaleString('id-ID')} /{' '}
                                        {promotion.maximum_uses ?? '∞'}
                                    </td>
                                    <td className="px-5 py-4">
                                        <Status active={promotion.is_active} />
                                    </td>
                                    <td className="px-5 py-4 text-right">
                                        <button
                                            type="button"
                                            onClick={() => edit(promotion)}
                                            className="rounded-lg border border-[var(--pos-border)] px-3 py-1.5 text-xs font-semibold hover:bg-[var(--pos-raised)]"
                                        >
                                            {promotion.is_active ? 'Edit' : 'Edit / aktifkan'}
                                        </button>
                                    </td>
                                </tr>
                            ))}
                            {promotions.length === 0 && (
                                <tr>
                                    <td colSpan={6} className="px-5 py-14 text-center">
                                        <h3 className="font-display text-lg font-semibold">Belum ada promosi</h3>
                                        <p className="mt-1 text-sm text-[var(--pos-secondary)]">
                                            Buat kode promo untuk mulai menerapkan diskon pada checkout.
                                        </p>
                                    </td>
                                </tr>
                            )}
                        </tbody>
                    </table>
                </div>
            </section>

            <SideSheet
                open={open}
                onClose={() => setOpen(false)}
                title={selected ? 'Edit promosi' : 'Tambah promosi'}
                description="Kode dan nilai promo terkunci setelah pemakaian pertama. Promo nonaktif tetap dapat diedit dan diaktifkan kembali."
            >
                <form onSubmit={submit} className="space-y-4">
                    <Field label="Kode promo" error={errors.code?.[0]}>
                        <input
                            className="pos-input uppercase"
                            value={form.data.code}
                            onChange={(event) => form.setData('code', event.target.value.toUpperCase())}
                            maxLength={40}
                            required
                        />
                    </Field>
                    <Field label="Nama promosi" error={errors.name?.[0]}>
                        <input
                            className="pos-input"
                            value={form.data.name}
                            onChange={(event) => form.setData('name', event.target.value)}
                            maxLength={160}
                            required
                        />
                    </Field>
                    <Field label="Jenis promosi">
                        <select
                            className="pos-input"
                            value={form.data.kind}
                            onChange={(event) => {
                                const kind = event.target.value as Form['kind'];
                                form.setData({ ...form.data, kind, discount_value: kind === 'bogo' ? 1 : 10 });
                            }}
                        >
                            <option value="discount">Diskon nominal atau persentase</option>
                            <option value="bogo">Beli X gratis Y</option>
                        </select>
                    </Field>
                    {form.data.kind === 'discount' ? (
                        <div className="grid grid-cols-2 gap-3">
                            <Field label="Jenis diskon">
                                <select
                                    className="pos-input"
                                    value={form.data.discount_type}
                                    onChange={(event) =>
                                        form.setData('discount_type', event.target.value as Form['discount_type'])
                                    }
                                >
                                    <option value="percent">Persentase</option>
                                    <option value="fixed">Nominal (Rp)</option>
                                </select>
                            </Field>
                            <Field
                                label={form.data.discount_type === 'percent' ? 'Persentase' : 'Nominal (Rp)'}
                                error={errors.discount_value?.[0]}
                            >
                                {form.data.discount_type === 'fixed' ? (
                                    <RupiahInput
                                        className="pos-input text-right tabular-nums"
                                        value={form.data.discount_value}
                                        onValueChange={(amount) => form.setData('discount_value', amount)}
                                        required
                                    />
                                ) : (
                                    <input
                                        className="pos-input text-right tabular-nums"
                                        type="number"
                                        min="1"
                                        max="99"
                                        step="1"
                                        value={form.data.discount_value}
                                        onChange={(event) => form.setData('discount_value', Number(event.target.value))}
                                        required
                                    />
                                )}
                            </Field>
                        </div>
                    ) : (
                        <div className="grid grid-cols-2 gap-3">
                            <Field label="Beli sejumlah" error={errors.buy_quantity?.[0]}>
                                <input
                                    className="pos-input text-right tabular-nums"
                                    type="number"
                                    min="1"
                                    max="1000000"
                                    step="1"
                                    value={form.data.buy_quantity}
                                    onChange={(event) => form.setData('buy_quantity', Number(event.target.value))}
                                    required
                                />
                            </Field>
                            <Field label="Gratis sejumlah" error={errors.free_quantity?.[0]}>
                                <input
                                    className="pos-input text-right tabular-nums"
                                    type="number"
                                    min="1"
                                    max="1000000"
                                    step="1"
                                    value={form.data.free_quantity}
                                    onChange={(event) => form.setData('free_quantity', Number(event.target.value))}
                                    required
                                />
                            </Field>
                        </div>
                    )}
                    {form.data.kind === 'bogo' && (
                        <>
                            <Field label="Batasi ke kategori (opsional)" error={errors.category_id?.[0]}>
                                <select
                                    className="pos-input"
                                    value={form.data.category_id}
                                    onChange={(event) =>
                                        form.setData(
                                            'category_id',
                                            event.target.value ? Number(event.target.value) : '',
                                        )
                                    }
                                >
                                    <option value="">Semua produk</option>
                                    {categories.map((category) => (
                                        <option key={category.id} value={category.id}>
                                            {category.name}
                                        </option>
                                    ))}
                                </select>
                            </Field>
                            <label className="flex items-center gap-3 rounded-lg border border-[var(--pos-border)] px-3 py-3 text-sm font-semibold">
                                <input
                                    type="checkbox"
                                    checked={form.data.customer_only}
                                    onChange={(event) => form.setData('customer_only', event.target.checked)}
                                    className="size-4 accent-[var(--pos-primary)]"
                                />
                                Wajib memilih pelanggan pada transaksi
                            </label>
                            <p className="text-xs leading-5 text-[var(--pos-muted)]">
                                Produk gratis dihitung dari item termurah yang memenuhi syarat. Kuantitas pecahan tidak
                                dapat menggunakan promo ini.
                            </p>
                        </>
                    )}
                    <Field label="Minimum belanja (Rp)" error={errors.minimum_subtotal?.[0]}>
                        <RupiahInput
                            className="pos-input text-right tabular-nums"
                            value={form.data.minimum_subtotal}
                            onValueChange={(amount) => form.setData('minimum_subtotal', amount)}
                        />
                    </Field>
                    <div className="grid grid-cols-2 gap-3">
                        <Field label="Mulai (opsional)" error={errors.starts_at?.[0]}>
                            <input
                                className="pos-input"
                                type="datetime-local"
                                value={form.data.starts_at}
                                onChange={(event) => form.setData('starts_at', event.target.value)}
                            />
                        </Field>
                        <Field label="Berakhir (opsional)" error={errors.ends_at?.[0]}>
                            <input
                                className="pos-input"
                                type="datetime-local"
                                value={form.data.ends_at}
                                onChange={(event) => form.setData('ends_at', event.target.value)}
                            />
                        </Field>
                    </div>
                    <Field label="Batas pemakaian (opsional)" error={errors.maximum_uses?.[0]}>
                        <input
                            className="pos-input text-right tabular-nums"
                            type="number"
                            min="1"
                            step="1"
                            value={form.data.maximum_uses}
                            onChange={(event) =>
                                form.setData('maximum_uses', event.target.value ? Number(event.target.value) : '')
                            }
                        />
                    </Field>
                    <Field label="Berlaku di outlet" error={errors.outlet_id?.[0]}>
                        <select
                            className="pos-input"
                            value={form.data.outlet_id}
                            onChange={(event) =>
                                form.setData('outlet_id', event.target.value ? Number(event.target.value) : '')
                            }
                        >
                            <option value="">Semua outlet</option>
                            {outlets.map((outlet) => (
                                <option key={outlet.id} value={outlet.id}>
                                    {outlet.name}
                                </option>
                            ))}
                        </select>
                    </Field>
                    <label className="flex items-center gap-3 rounded-lg border border-[var(--pos-border)] px-3 py-3 text-sm font-semibold">
                        <input
                            type="checkbox"
                            checked={form.data.is_active}
                            onChange={(event) => form.setData('is_active', event.target.checked)}
                            className="size-4 accent-[var(--pos-primary)]"
                        />
                        Promosi aktif dan tersedia di POS
                    </label>
                    <button disabled={form.processing} className="pos-button w-full disabled:opacity-60">
                        {form.processing ? 'Menyimpan…' : selected ? 'Simpan perubahan' : 'Buat promosi'}
                    </button>
                </form>
            </SideSheet>
        </AppLayout>
    );
}

function toJakartaInput(value: string | null) {
    if (!value) return '';
    const parts = new Intl.DateTimeFormat('sv-SE', {
        timeZone: 'Asia/Jakarta',
        year: 'numeric',
        month: '2-digit',
        day: '2-digit',
        hour: '2-digit',
        minute: '2-digit',
        hourCycle: 'h23',
    }).format(new Date(value));
    return parts.replace(' ', 'T');
}

function Status({ active }: { active: boolean }) {
    return (
        <span
            className={`inline-flex rounded-md border px-2 py-1 text-xs font-semibold ${active ? 'border-emerald-800/20 bg-emerald-100 text-emerald-900' : 'border-stone-400 bg-stone-200 text-stone-800'}`}
        >
            {active ? 'Aktif' : 'Nonaktif'}
        </span>
    );
}

function Field({ label, error, children }: { label: string; error?: string; children: ReactNode }) {
    return (
        <label className="block space-y-1.5 text-sm font-semibold">
            {label}
            {children}
            {error && <span className="block text-xs font-normal text-red-800">{error}</span>}
        </label>
    );
}
