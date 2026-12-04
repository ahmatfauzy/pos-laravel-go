import { Head, useForm, usePage } from '@inertiajs/react';
import type { FormEvent, ReactNode } from 'react';
import { useState } from 'react';
import SideSheet from '../../components/SideSheet';
import RupiahInput from '../../components/RupiahInput';
import AppLayout from '../../layouts/AppLayout';

type Business = {
    id: number;
    name: string;
    currency: string;
    timezone: string;
    tax_enabled: boolean;
    tax_rate: string;
};
type PaymentMethod = {
    id: number;
    code: string;
    name: string;
    kind: 'cash' | 'manual';
    is_active: boolean;
};
type Loyalty = { id: number; is_enabled: boolean; earn_amount: number; point_value: number };
type Props = {
    business: Business;
    paymentMethods: PaymentMethod[];
    loyalty: Loyalty;
    errors: Record<string, string[]>;
};
type BusinessForm = { name: string; tax_enabled: boolean; tax_rate: string };
type MethodForm = { name: string; is_active: boolean };
type LoyaltyForm = { is_enabled: boolean; earn_amount: number; point_value: number };
const money = new Intl.NumberFormat('id-ID', { style: 'currency', currency: 'IDR', maximumFractionDigits: 0 });

export default function SettingsIndex() {
    const { business, paymentMethods, loyalty, errors } = usePage<Props>().props;
    const [businessSheetOpen, setBusinessSheetOpen] = useState(false);
    const [methodSheetOpen, setMethodSheetOpen] = useState(false);
    const [loyaltySheetOpen, setLoyaltySheetOpen] = useState(false);
    const [editingMethod, setEditingMethod] = useState<PaymentMethod | null>(null);
    const businessForm = useForm<BusinessForm>({
        name: business.name,
        tax_enabled: business.tax_enabled,
        tax_rate: business.tax_rate,
    });
    const methodForm = useForm<MethodForm>({ name: '', is_active: true });
    const loyaltyForm = useForm<LoyaltyForm>({
        is_enabled: loyalty.is_enabled,
        earn_amount: loyalty.earn_amount,
        point_value: loyalty.point_value,
    });

    function closeBusinessSheet() {
        setBusinessSheetOpen(false);
        businessForm.clearErrors();
    }

    function closeMethodSheet() {
        setMethodSheetOpen(false);
        setEditingMethod(null);
        methodForm.reset();
        methodForm.clearErrors();
    }

    function editMethod(method: PaymentMethod) {
        setEditingMethod(method);
        methodForm.setData({ name: method.name, is_active: method.is_active });
        methodForm.clearErrors();
        setMethodSheetOpen(true);
    }

    function saveBusiness(event: FormEvent<HTMLFormElement>) {
        event.preventDefault();
        businessForm.put('/settings/business', { onSuccess: closeBusinessSheet });
    }

    function saveMethod(event: FormEvent<HTMLFormElement>) {
        event.preventDefault();
        const options = { onSuccess: closeMethodSheet };
        if (editingMethod) methodForm.put(`/settings/payment-methods/${editingMethod.id}`, options);
        else methodForm.post('/settings/payment-methods', options);
    }

    function saveLoyalty(event: FormEvent<HTMLFormElement>) {
        event.preventDefault();
        loyaltyForm.put('/settings/loyalty', { onSuccess: () => setLoyaltySheetOpen(false) });
    }

    return (
        <AppLayout title="Pengaturan bisnis">
            <Head title="Pengaturan bisnis" />
            <div className="mb-7 flex flex-wrap items-end justify-between gap-4">
                <div>
                    <h2 className="font-display text-2xl font-semibold tracking-[-0.025em]">Pengaturan bisnis</h2>
                    <p className="mt-1 max-w-[65ch] text-sm leading-6 text-[var(--pos-secondary)]">
                        Informasi toko, pajak, dan metode pembayaran yang tersedia di kasir.
                    </p>
                </div>
                <button
                    type="button"
                    onClick={() => {
                        businessForm.setData({
                            name: business.name,
                            tax_enabled: business.tax_enabled,
                            tax_rate: business.tax_rate,
                        });
                        businessForm.clearErrors();
                        setBusinessSheetOpen(true);
                    }}
                    className="pos-button"
                >
                    Ubah pengaturan
                </button>
            </div>

            <section className="mb-8 overflow-hidden rounded-xl border border-[var(--pos-border)] bg-[var(--pos-surface)]">
                <header className="border-b border-[var(--pos-border)] px-5 py-4">
                    <h3 className="font-semibold">Profil dan pajak</h3>
                    <p className="mt-1 text-sm text-[var(--pos-secondary)]">
                        Tarif ini dipakai server saat menghitung total transaksi.
                    </p>
                </header>
                <dl className="grid gap-x-8 gap-y-5 px-5 py-5 sm:grid-cols-2">
                    <Summary label="Nama bisnis" value={business.name} />
                    <Summary label="Mata uang" value="Rupiah Indonesia (IDR)" />
                    <Summary label="Zona waktu" value="Asia/Jakarta" />
                    <Summary
                        label="Pajak penjualan"
                        value={business.tax_enabled ? `Aktif · ${business.tax_rate}%` : 'Tidak aktif'}
                    />
                </dl>
            </section>

            <section className="mb-8 overflow-hidden rounded-xl border border-[var(--pos-border)] bg-[var(--pos-surface)]">
                <header className="flex flex-wrap items-end justify-between gap-3 border-b border-[var(--pos-border)] px-5 py-4">
                    <div>
                        <h3 className="font-semibold">Poin loyalti</h3>
                        <p className="mt-1 max-w-[65ch] text-sm text-[var(--pos-secondary)]">
                            Poin didapat dari nilai belanja bersih dan penukaran mengurangi total sebelum pajak.
                        </p>
                    </div>
                    <button
                        type="button"
                        className="pos-button shrink-0"
                        onClick={() => {
                            loyaltyForm.setData({
                                is_enabled: loyalty.is_enabled,
                                earn_amount: loyalty.earn_amount,
                                point_value: loyalty.point_value,
                            });
                            loyaltyForm.clearErrors();
                            setLoyaltySheetOpen(true);
                        }}
                    >
                        Ubah program poin
                    </button>
                </header>
                <dl className="grid gap-x-8 gap-y-5 px-5 py-5 sm:grid-cols-3">
                    <Summary label="Status program" value={loyalty.is_enabled ? 'Aktif' : 'Nonaktif'} />
                    <Summary
                        label="Perolehan"
                        value={`1 poin tiap ${money.format(loyalty.earn_amount)} belanja bersih`}
                    />
                    <Summary label="Nilai penukaran" value={`1 poin = ${money.format(loyalty.point_value)}`} />
                </dl>
            </section>

            <section className="overflow-hidden sm:rounded-xl sm:border sm:border-[var(--pos-border)] sm:bg-[var(--pos-surface)]">
                <header className="flex flex-wrap items-end justify-between gap-3 border-b border-[var(--pos-border)] px-5 py-4">
                    <div>
                        <h3 className="font-semibold">Metode pembayaran</h3>
                        <p className="mt-1 max-w-[65ch] text-sm text-[var(--pos-secondary)]">
                            Pembayaran non-tunai dicatat manual oleh kasir. Belum ada gateway yang memverifikasi
                            penerimaan dana.
                        </p>
                    </div>
                    <button
                        type="button"
                        className="pos-button shrink-0"
                        onClick={() => {
                            setEditingMethod(null);
                            methodForm.setData({ name: '', is_active: true });
                            methodForm.clearErrors();
                            setMethodSheetOpen(true);
                        }}
                    >
                        Tambah metode
                    </button>
                </header>
                <div className="grid gap-3 p-3 sm:hidden">
                    {paymentMethods.map((method) => (
                        <article key={method.id} className="rounded-lg border border-[var(--pos-border)] p-4">
                            <div className="flex items-start justify-between gap-3">
                                <div className="min-w-0">
                                    <h4 className="break-words font-semibold">{method.name}</h4>
                                    <p className="mt-0.5 text-xs text-[var(--pos-muted)]">{method.code}</p>
                                </div>
                                <span
                                    className={`shrink-0 text-xs font-semibold ${method.is_active ? 'text-green-800' : 'text-[var(--pos-muted)]'}`}
                                >
                                    {method.is_active ? 'Aktif' : 'Nonaktif'}
                                </span>
                            </div>
                            <div className="mt-3 flex items-center justify-between gap-3 border-t border-[var(--pos-border)] pt-3 text-sm">
                                <span className="text-[var(--pos-secondary)]">
                                    {method.kind === 'cash' ? 'Tunai' : 'Manual'}
                                </span>
                                <button
                                    type="button"
                                    onClick={() => editMethod(method)}
                                    className="min-h-11 rounded-lg px-3 font-semibold text-[var(--pos-primary)] hover:bg-[var(--pos-primary-soft)] focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-[var(--pos-primary)]"
                                >
                                    {method.is_active ? 'Ubah' : 'Ubah / aktifkan'}
                                </button>
                            </div>
                        </article>
                    ))}
                </div>
                <div className="hidden overflow-x-auto sm:block">
                    <table className="w-full min-w-[620px] text-left text-sm">
                        <thead className="bg-[var(--pos-raised)] text-xs uppercase tracking-wide text-[var(--pos-secondary)]">
                            <tr>
                                <th className="px-5 py-3">Metode</th>
                                <th className="px-4 py-3">Pencatatan</th>
                                <th className="px-4 py-3">Status</th>
                                <th className="px-5 py-3 text-right">Aksi</th>
                            </tr>
                        </thead>
                        <tbody className="divide-y divide-[var(--pos-border)]">
                            {paymentMethods.map((method) => (
                                <tr key={method.id}>
                                    <td className="px-5 py-4">
                                        <p className="font-semibold">{method.name}</p>
                                        <p className="mt-0.5 text-xs text-[var(--pos-muted)]">{method.code}</p>
                                    </td>
                                    <td className="px-4 py-4 text-[var(--pos-secondary)]">
                                        {method.kind === 'cash' ? 'Tunai' : 'Manual'}
                                    </td>
                                    <td className="px-4 py-4">
                                        <span
                                            className={method.is_active ? 'text-green-800' : 'text-[var(--pos-muted)]'}
                                        >
                                            {method.is_active ? 'Aktif' : 'Nonaktif'}
                                        </span>
                                    </td>
                                    <td className="px-5 py-4 text-right">
                                        <button
                                            type="button"
                                            onClick={() => editMethod(method)}
                                            className="min-h-9 rounded-lg px-3 font-semibold text-[var(--pos-primary)] hover:bg-[var(--pos-primary-soft)] focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-[var(--pos-primary)]"
                                        >
                                            {method.is_active ? 'Ubah' : 'Ubah / aktifkan'}
                                        </button>
                                    </td>
                                </tr>
                            ))}
                            {paymentMethods.length === 0 && (
                                <tr>
                                    <td colSpan={4} className="px-5 py-12 text-center text-[var(--pos-secondary)]">
                                        Belum ada metode pembayaran. Tambahkan metode agar kasir dapat menerima
                                        transaksi.
                                    </td>
                                </tr>
                            )}
                        </tbody>
                    </table>
                </div>
            </section>

            <SideSheet
                open={businessSheetOpen}
                onClose={closeBusinessSheet}
                title="Ubah pengaturan bisnis"
                description="Pembaruan pajak langsung memengaruhi transaksi baru di POS."
            >
                <form onSubmit={saveBusiness} className="space-y-5">
                    <Field label="Nama bisnis" error={errors.name?.[0] || businessForm.errors.name}>
                        <input
                            className="pos-input"
                            value={businessForm.data.name}
                            onChange={(event) => businessForm.setData('name', event.target.value)}
                            maxLength={255}
                            required
                        />
                    </Field>
                    <div className="rounded-lg border border-[var(--pos-border)] bg-[var(--pos-page)] px-4 py-3 text-sm text-[var(--pos-secondary)]">
                        Operasional menggunakan IDR dan zona waktu Asia/Jakarta.
                    </div>
                    <label className="flex min-h-11 items-center gap-3 text-sm font-semibold">
                        <input
                            type="checkbox"
                            checked={businessForm.data.tax_enabled}
                            onChange={(event) => businessForm.setData('tax_enabled', event.target.checked)}
                            className="size-4 accent-[var(--pos-primary)] focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-[var(--pos-primary)]"
                        />
                        Terapkan pajak pada transaksi baru
                    </label>
                    <Field label="Tarif pajak (%)" error={errors.tax_rate?.[0] || businessForm.errors.tax_rate}>
                        <input
                            className="pos-input tabular-nums"
                            type="number"
                            inputMode="decimal"
                            min="0"
                            max="100"
                            step="0.01"
                            value={businessForm.data.tax_rate}
                            onChange={(event) => businessForm.setData('tax_rate', event.target.value)}
                            disabled={!businessForm.data.tax_enabled}
                            required
                        />
                    </Field>
                    <SheetActions busy={businessForm.processing} onCancel={closeBusinessSheet} />
                </form>
            </SideSheet>

            <SideSheet
                open={loyaltySheetOpen}
                onClose={() => setLoyaltySheetOpen(false)}
                title="Ubah program poin"
                description="Perubahan berlaku untuk transaksi mendatang. Riwayat dan saldo poin pelanggan tetap tersimpan."
            >
                <form onSubmit={saveLoyalty} className="space-y-5">
                    <label className="flex min-h-11 items-center gap-3 text-sm font-semibold">
                        <input
                            type="checkbox"
                            checked={loyaltyForm.data.is_enabled}
                            onChange={(event) => loyaltyForm.setData('is_enabled', event.target.checked)}
                            className="size-4 accent-[var(--pos-primary)] focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-[var(--pos-primary)]"
                        />
                        Aktifkan perolehan dan penukaran poin
                    </label>
                    <Field
                        label="Belanja bersih untuk mendapat 1 poin (Rp)"
                        error={errors.earn_amount?.[0] || loyaltyForm.errors.earn_amount}
                    >
                        <RupiahInput
                            className="pos-input tabular-nums"
                            value={loyaltyForm.data.earn_amount}
                            onValueChange={(amount) => loyaltyForm.setData('earn_amount', amount)}
                            required
                        />
                    </Field>
                    <Field
                        label="Nilai 1 poin saat ditukar (Rp)"
                        error={errors.point_value?.[0] || loyaltyForm.errors.point_value}
                    >
                        <RupiahInput
                            className="pos-input tabular-nums"
                            value={loyaltyForm.data.point_value}
                            onValueChange={(amount) => loyaltyForm.setData('point_value', amount)}
                            required
                        />
                    </Field>
                    <SheetActions busy={loyaltyForm.processing} onCancel={() => setLoyaltySheetOpen(false)} />
                </form>
            </SideSheet>

            <SideSheet
                open={methodSheetOpen}
                onClose={closeMethodSheet}
                title={editingMethod ? 'Ubah metode pembayaran' : 'Tambah metode pembayaran'}
                description="Metode yang dinonaktifkan tetap tersimpan untuk menjaga histori transaksi dan dapat diaktifkan kembali."
            >
                <form onSubmit={saveMethod} className="space-y-5">
                    <Field label="Nama metode" error={errors.name?.[0] || methodForm.errors.name}>
                        <input
                            className="pos-input"
                            value={methodForm.data.name}
                            onChange={(event) => methodForm.setData('name', event.target.value)}
                            maxLength={80}
                            placeholder="Contoh: QRIS"
                            required
                        />
                    </Field>
                    <label className="flex min-h-11 items-center gap-3 text-sm font-semibold">
                        <input
                            type="checkbox"
                            checked={methodForm.data.is_active}
                            onChange={(event) => methodForm.setData('is_active', event.target.checked)}
                            className="size-4 accent-[var(--pos-primary)] focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-[var(--pos-primary)]"
                        />
                        Tersedia untuk transaksi baru
                    </label>
                    {methodForm.errors.is_active && (
                        <p role="alert" className="text-sm text-red-800">
                            {methodForm.errors.is_active}
                        </p>
                    )}
                    <SheetActions busy={methodForm.processing} onCancel={closeMethodSheet} />
                </form>
            </SideSheet>
        </AppLayout>
    );
}

function Summary({ label, value }: { label: string; value: string }) {
    return (
        <div>
            <dt className="text-sm text-[var(--pos-muted)]">{label}</dt>
            <dd className="mt-1 font-semibold">{value}</dd>
        </div>
    );
}

function Field({ label, error, children }: { label: string; error?: string; children: ReactNode }) {
    return (
        <label className="block space-y-1.5 text-sm font-semibold">
            <span>{label}</span>
            {children}
            {error && (
                <span role="alert" className="block font-normal text-red-800">
                    {error}
                </span>
            )}
        </label>
    );
}

function SheetActions({ busy, onCancel }: { busy: boolean; onCancel: () => void }) {
    return (
        <div className="flex justify-end gap-3 border-t border-[var(--pos-border)] pt-5">
            <button type="button" onClick={onCancel} className="pos-button-secondary">
                Batal
            </button>
            <button type="submit" disabled={busy} className="pos-button disabled:cursor-wait disabled:opacity-60">
                {busy ? 'Menyimpan…' : 'Simpan perubahan'}
            </button>
        </div>
    );
}
