import { Head, Link, router, useForm, usePage } from '@inertiajs/react';
import type { FormEvent } from 'react';
import { useState } from 'react';
import AppLayout from '../../layouts/AppLayout';
import SideSheet from '../../components/SideSheet';
import RupiahInput from '../../components/RupiahInput';

type Product = {
    id: number;
    name: string;
    sku: string;
    barcode: string | null;
    image_url: string | null;
    category_id: number | null;
    brand_id: number | null;
    unit_id: number | null;
    parent_product_id: number | null;
    variant_label: string | null;
    cost_price: number;
    selling_price: number;
    minimum_stock: string;
    stock_tracked: boolean;
    tracks_expiry: boolean;
    is_active: boolean;
};
type Category = { id: number; name: string };
type CatalogAttribute = { id: number; name: string; is_active: boolean };
type Unit = CatalogAttribute & { abbreviation: string };
type ParentOption = { id: number; name: string };
type Props = {
    products: { data: Product[]; links: { url: string | null; label: string; active: boolean }[]; total: number };
    categories: Category[];
    brands: CatalogAttribute[];
    units: Unit[];
    variantParents: ParentOption[];
    stockByProduct: Record<string, string>;
    search: string;
    canManage: boolean;
    errors: Record<string, string[]>;
};
type FormData = {
    name: string;
    sku: string;
    barcode: string;
    category_id: string;
    brand_id: string;
    unit_id: string;
    parent_product_id: string;
    variant_label: string;
    cost_price: number;
    selling_price: number;
    minimum_stock: string;
    stock_quantity: string;
    stock_tracked: boolean;
    tracks_expiry: boolean;
    is_active: boolean;
    image: File | null;
};

const money = new Intl.NumberFormat('id-ID', { style: 'currency', currency: 'IDR', maximumFractionDigits: 0 });
const emptyForm: FormData = {
    name: '',
    sku: '',
    barcode: '',
    category_id: '',
    brand_id: '',
    unit_id: '',
    parent_product_id: '',
    variant_label: '',
    cost_price: 0,
    selling_price: 0,
    minimum_stock: '0',
    stock_quantity: '0',
    stock_tracked: true,
    tracks_expiry: false,
    is_active: true,
    image: null,
};

export default function ProductsIndex() {
    const { products, categories, brands, units, variantParents, stockByProduct, search, canManage, errors } =
        usePage<Props>().props;
    const [editing, setEditing] = useState<number | null>(null);
    const [sheetOpen, setSheetOpen] = useState(false);
    const [term, setTerm] = useState(search);
    const form = useForm<FormData>(emptyForm);
    const importForm = useForm({ csv: '' });

    function closeSheet() {
        setSheetOpen(false);
        setEditing(null);
        form.reset();
    }

    function submit(event: FormEvent<HTMLFormElement>) {
        event.preventDefault();
        const payload = {
            ...form.data,
            category_id: form.data.category_id ? Number(form.data.category_id) : null,
            brand_id: form.data.brand_id ? Number(form.data.brand_id) : null,
            unit_id: form.data.unit_id ? Number(form.data.unit_id) : null,
            parent_product_id: form.data.parent_product_id ? Number(form.data.parent_product_id) : null,
            barcode: form.data.barcode || null,
        };
        if (editing) {
            router.put(
                `/products/${editing}`,
                { ...payload, image: form.data.image },
                {
                    forceFormData: true,
                    onSuccess: () => {
                        closeSheet();
                    },
                },
            );
        } else {
            router.post(
                '/products',
                { ...payload, image: form.data.image },
                { forceFormData: true, onSuccess: closeSheet },
            );
        }
    }

    function edit(product: Product) {
        setEditing(product.id);
        form.setData({
            name: product.name,
            sku: product.sku,
            barcode: product.barcode ?? '',
            image: null,
            category_id: product.category_id ? String(product.category_id) : '',
            brand_id: product.brand_id ? String(product.brand_id) : '',
            unit_id: product.unit_id ? String(product.unit_id) : '',
            parent_product_id: product.parent_product_id ? String(product.parent_product_id) : '',
            variant_label: product.variant_label ?? '',
            cost_price: product.cost_price,
            selling_price: product.selling_price,
            minimum_stock: product.minimum_stock,
            stock_quantity: stockByProduct[String(product.id)] ?? '0',
            stock_tracked: product.stock_tracked,
            tracks_expiry: product.tracks_expiry,
            is_active: product.is_active,
        });
        setSheetOpen(true);
    }

    function importCSV(event: FormEvent<HTMLFormElement>) {
        event.preventDefault();
        importForm.post('/products/import', { onSuccess: () => importForm.reset() });
    }

    return (
        <AppLayout title="Produk">
            <Head title="Produk" />
            <div className="mb-6 flex flex-col justify-between gap-4 sm:flex-row sm:items-end">
                <div>
                    <h2 className="text-2xl font-semibold tracking-[-0.025em]">Produk</h2>
                    <p className="mt-1 text-sm text-[var(--pos-secondary)]">
                        Katalog dan harga jual bisnis · {products.total.toLocaleString('id-ID')} produk
                    </p>
                </div>
                <form
                    onSubmit={(event) => {
                        event.preventDefault();
                        router.get('/products', { q: term }, { preserveState: true });
                    }}
                    className="flex gap-2"
                >
                    <label htmlFor="product-search" className="sr-only">
                        Cari nama, SKU, atau barcode
                    </label>
                    <input
                        id="product-search"
                        value={term}
                        onChange={(event) => setTerm(event.target.value)}
                        placeholder="Cari nama, SKU, barcode"
                        className="pos-input min-h-10 w-full sm:w-64"
                    />
                    <button className="rounded-lg border border-[var(--pos-border)] bg-[var(--pos-surface)] px-4 text-sm font-semibold hover:bg-[var(--pos-raised)] focus-visible:outline-2 focus-visible:outline-[var(--pos-primary)]">
                        Cari
                    </button>
                </form>
                {canManage && (
                    <button
                        type="button"
                        onClick={() => {
                            setEditing(null);
                            form.reset();
                            setSheetOpen(true);
                        }}
                        className="pos-button shrink-0"
                    >
                        Tambah produk
                    </button>
                )}
            </div>

            <div className="mb-6 flex flex-col gap-3 rounded-xl border border-[var(--pos-border)] bg-[var(--pos-surface)] p-4 sm:flex-row sm:items-center sm:justify-between">
                <div>
                    <h3 className="font-semibold">Berkas katalog</h3>
                    <p className="mt-1 text-sm text-[var(--pos-secondary)]">
                        CSV memuat nama, SKU, barcode, ID kategori, harga, batas stok, dan status produk.
                    </p>
                </div>
                <div className="flex flex-wrap gap-2">
                    <a
                        href="/products/export"
                        className="rounded-lg border border-[var(--pos-border)] bg-[var(--pos-surface)] px-4 py-2 text-sm font-semibold hover:bg-[var(--pos-raised)] focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-[var(--pos-accent)]"
                    >
                        Ekspor CSV
                    </a>
                    {canManage && (
                        <label className="rounded-lg border border-[var(--pos-border)] bg-[var(--pos-surface)] px-4 py-2 text-sm font-semibold hover:bg-[var(--pos-raised)] focus-within:outline-2 focus-within:outline-offset-2 focus-within:outline-[var(--pos-accent)]">
                            Pilih CSV untuk impor
                            <input
                                className="sr-only"
                                type="file"
                                accept=".csv,text/csv"
                                onChange={(event) => {
                                    const file = event.target.files?.[0];
                                    if (!file) return;
                                    if (file.size > 1_000_000) {
                                        importForm.setError('csv', 'Ukuran CSV maksimal 1 MB.');
                                        event.target.value = '';
                                        return;
                                    }
                                    const reader = new FileReader();
                                    reader.onload = () => {
                                        importForm.clearErrors('csv');
                                        importForm.setData(
                                            'csv',
                                            typeof reader.result === 'string' ? reader.result : '',
                                        );
                                    };
                                    reader.onerror = () => importForm.setError('csv', 'File CSV tidak dapat dibaca.');
                                    reader.readAsText(file);
                                }}
                            />
                        </label>
                    )}
                </div>
                {canManage && importForm.data.csv && (
                    <form onSubmit={importCSV} className="flex flex-col gap-2 sm:flex-row sm:items-center">
                        <span className="text-sm text-[var(--pos-secondary)]">File siap diimpor</span>
                        <button disabled={importForm.processing} className="pos-button">
                            {importForm.processing ? 'Mengimpor…' : 'Impor katalog'}
                        </button>
                    </form>
                )}
                {importForm.errors.csv && (
                    <p role="alert" className="text-sm text-red-700">
                        {importForm.errors.csv}
                    </p>
                )}
            </div>

            {canManage && (
                <SideSheet
                    open={sheetOpen}
                    onClose={closeSheet}
                    title={editing ? 'Ubah produk' : 'Tambah produk'}
                    description="Harga dicatat dalam rupiah. Perubahan harga tersimpan dalam histori."
                >
                    <form onSubmit={submit} className="grid gap-4 sm:grid-cols-2">
                        <Field
                            label="Foto produk (opsional, maks. 5 MB)"
                            error={errors.image?.[0] || form.errors.image}
                        >
                            <input
                                type="file"
                                accept="image/jpeg,image/png,image/gif,image/bmp,image/webp"
                                className="pos-input file:mr-3 file:rounded-md file:border-0 file:bg-[var(--pos-raised)] file:px-3 file:py-1.5"
                                onChange={(event) => form.setData('image', event.target.files?.[0] ?? null)}
                            />
                            {editing && products.data.find((product) => product.id === editing)?.image_url && (
                                <img
                                    src={
                                        products.data.find((product) => product.id === editing)?.image_url ?? undefined
                                    }
                                    alt="Foto produk saat ini"
                                    className="mt-2 h-16 w-16 rounded-lg border border-[var(--pos-border)] object-cover"
                                />
                            )}
                        </Field>
                        <Field label="Nama produk" error={errors.name?.[0] || form.errors.name}>
                            <input
                                className="pos-input"
                                value={form.data.name}
                                onChange={(e) => form.setData('name', e.target.value)}
                                readOnly={Boolean(form.data.parent_product_id)}
                                aria-describedby={form.data.parent_product_id ? 'variant-name-help' : undefined}
                                required
                                maxLength={255}
                            />
                            {form.data.parent_product_id && (
                                <span id="variant-name-help" className="mt-1 block text-xs text-[var(--pos-secondary)]">
                                    Nama mengikuti produk induk yang dipilih.
                                </span>
                            )}
                        </Field>
                        <Field label="SKU" error={errors.sku?.[0] || form.errors.sku}>
                            <input
                                className="pos-input uppercase"
                                value={form.data.sku}
                                onChange={(e) => form.setData('sku', e.target.value.toUpperCase())}
                                required
                                maxLength={80}
                            />
                        </Field>
                        <Field label="Barcode" error={errors.barcode?.[0] || form.errors.barcode}>
                            <input
                                className="pos-input"
                                value={form.data.barcode}
                                onChange={(e) => form.setData('barcode', e.target.value)}
                            />
                        </Field>
                        <Field label="Kategori">
                            <select
                                className="pos-input"
                                value={form.data.category_id}
                                onChange={(e) => form.setData('category_id', e.target.value)}
                            >
                                <option value="">Tanpa kategori</option>
                                {categories.map((category) => (
                                    <option key={category.id} value={category.id}>
                                        {category.name}
                                    </option>
                                ))}
                            </select>
                        </Field>
                        <Field label="Merek" error={errors.brand_id?.[0] || form.errors.brand_id}>
                            <select
                                className="pos-input"
                                value={form.data.brand_id}
                                onChange={(e) => form.setData('brand_id', e.target.value)}
                            >
                                <option value="">Tanpa merek</option>
                                {brands.map((brand) => (
                                    <option key={brand.id} value={brand.id} disabled={!brand.is_active}>
                                        {brand.name}
                                        {brand.is_active ? '' : ' · Nonaktif'}
                                    </option>
                                ))}
                            </select>
                        </Field>
                        <Field label="Satuan" error={errors.unit_id?.[0] || form.errors.unit_id}>
                            <select
                                className="pos-input"
                                value={form.data.unit_id}
                                onChange={(e) => form.setData('unit_id', e.target.value)}
                            >
                                <option value="">Tanpa satuan</option>
                                {units.map((unit) => (
                                    <option key={unit.id} value={unit.id} disabled={!unit.is_active}>
                                        {unit.name} ({unit.abbreviation}){unit.is_active ? '' : ' · Nonaktif'}
                                    </option>
                                ))}
                            </select>
                        </Field>
                        <Field
                            label="Produk induk (opsional)"
                            error={errors.parent_product_id?.[0] || form.errors.parent_product_id}
                        >
                            <select
                                className="pos-input"
                                value={form.data.parent_product_id}
                                onChange={(event) => {
                                    const parentID = event.target.value;
                                    const parent = variantParents.find(
                                        (candidate) => String(candidate.id) === parentID,
                                    );
                                    form.setData({
                                        ...form.data,
                                        parent_product_id: parentID,
                                        name: parent?.name ?? form.data.name,
                                        variant_label: parentID ? form.data.variant_label : '',
                                    });
                                }}
                            >
                                <option value="">Produk utama</option>
                                {variantParents
                                    .filter((parent) => parent.id !== editing)
                                    .map((parent) => (
                                        <option key={parent.id} value={parent.id}>
                                            {parent.name}
                                        </option>
                                    ))}
                            </select>
                        </Field>
                        {form.data.parent_product_id && (
                            <Field label="Label varian" error={errors.variant_label?.[0] || form.errors.variant_label}>
                                <input
                                    className="pos-input"
                                    value={form.data.variant_label}
                                    onChange={(event) => form.setData('variant_label', event.target.value)}
                                    placeholder="Contoh: 500 g, Merah, Ukuran L"
                                    maxLength={80}
                                    required
                                />
                            </Field>
                        )}
                        <Field label="Harga beli (Rp)" error={errors.cost_price?.[0] || form.errors.cost_price}>
                            <RupiahInput
                                className="pos-input tabular-nums"
                                value={form.data.cost_price}
                                onValueChange={(amount) => form.setData('cost_price', amount)}
                                required
                            />
                        </Field>
                        <Field label="Harga jual (Rp)" error={errors.selling_price?.[0] || form.errors.selling_price}>
                            <RupiahInput
                                className="pos-input tabular-nums"
                                value={form.data.selling_price}
                                onValueChange={(amount) => form.setData('selling_price', amount)}
                                required
                            />
                        </Field>
                        {form.data.stock_tracked && (
                            <Field
                                label="Stok outlet aktif"
                                error={errors.stock_quantity?.[0] || form.errors.stock_quantity}
                            >
                                <input
                                    className="pos-input tabular-nums"
                                    type="number"
                                    min="0"
                                    step="0.001"
                                    value={form.data.stock_quantity}
                                    onChange={(event) => form.setData('stock_quantity', event.target.value)}
                                    required
                                />
                                <span className="mt-1 block text-xs leading-5 text-[var(--pos-secondary)]">
                                    Untuk outlet aktif; perubahan stok dicatat ke ledger.
                                </span>
                            </Field>
                        )}
                        <Field
                            label="Batas stok minimum"
                            error={errors.minimum_stock?.[0] || form.errors.minimum_stock}
                        >
                            <input
                                className="pos-input tabular-nums"
                                type="number"
                                min="0"
                                step="0.001"
                                value={form.data.minimum_stock}
                                onChange={(e) => form.setData('minimum_stock', e.target.value)}
                            />
                        </Field>
                        <div className="flex flex-wrap items-end gap-x-5 gap-y-2 pb-2 text-sm sm:col-span-2">
                            <label className="flex items-center gap-2">
                                <input
                                    type="checkbox"
                                    checked={form.data.stock_tracked}
                                    onChange={(e) => {
                                        form.setData({
                                            ...form.data,
                                            stock_tracked: e.target.checked,
                                            stock_quantity: e.target.checked ? form.data.stock_quantity : '0',
                                        });
                                    }}
                                    className="size-4 accent-[var(--pos-primary)]"
                                />{' '}
                                Lacak stok
                            </label>
                            <label className="flex items-center gap-2">
                                <input
                                    type="checkbox"
                                    checked={form.data.tracks_expiry}
                                    onChange={(e) => form.setData('tracks_expiry', e.target.checked)}
                                    className="size-4 accent-[var(--pos-primary)]"
                                />{' '}
                                Lacak batch kedaluwarsa
                            </label>
                            <label className="flex items-center gap-2">
                                <input
                                    type="checkbox"
                                    checked={form.data.is_active}
                                    onChange={(e) => form.setData('is_active', e.target.checked)}
                                    className="size-4 accent-[var(--pos-primary)]"
                                />{' '}
                                Produk aktif
                            </label>
                            <button
                                type="submit"
                                disabled={form.processing}
                                className="pos-button ml-auto min-w-40 disabled:opacity-60"
                            >
                                {form.processing ? 'Menyimpan…' : editing ? 'Simpan perubahan' : 'Tambah produk'}
                            </button>
                        </div>
                        {form.data.tracks_expiry && (
                            <p className="text-xs leading-5 text-[var(--pos-secondary)] sm:col-span-2">
                                Stok awal harus nol. Tambahkan stok melalui penerimaan atau pergerakan dengan tanggal
                                lot; checkout akan memakai batch yang paling dekat kedaluwarsa dan menolak lot yang
                                sudah lewat.
                            </p>
                        )}
                        {(errors.tracks_expiry?.[0] || form.errors.tracks_expiry) && (
                            <p role="alert" className="text-sm text-red-700 sm:col-span-2">
                                {errors.tracks_expiry?.[0] || form.errors.tracks_expiry}
                            </p>
                        )}
                        {errors.product?.[0] && (
                            <p role="alert" className="sm:col-span-2 text-sm text-red-700">
                                {errors.product[0]}
                            </p>
                        )}
                    </form>
                </SideSheet>
            )}

            <section className="overflow-hidden sm:rounded-xl sm:border sm:border-[var(--pos-border)] sm:bg-[var(--pos-surface)]">
                <div className="grid gap-3 p-3 sm:hidden">
                    {products.data.map((product) => (
                        <article key={product.id} className="rounded-lg border border-[var(--pos-border)] p-4">
                            <div className="flex items-start gap-3">
                                {product.image_url && (
                                    <img src={product.image_url} alt="" className="size-12 rounded-md object-cover" />
                                )}
                                <div className="min-w-0 flex-1">
                                    <h3 className="break-words font-semibold">{product.name}</h3>
                                    {product.variant_label && (
                                        <p className="mt-0.5 text-xs text-[var(--pos-secondary)]">
                                            Varian · {product.variant_label}
                                        </p>
                                    )}
                                    <p className="mt-1 text-xs text-[var(--pos-muted)]">
                                        {product.sku} · {product.barcode || 'Tanpa barcode'}
                                    </p>
                                </div>
                                <span
                                    className={`shrink-0 text-xs font-semibold ${product.is_active ? 'text-green-800' : 'text-[var(--pos-muted)]'}`}
                                >
                                    {product.is_active ? 'Aktif' : 'Nonaktif'}
                                </span>
                            </div>
                            <dl className="mt-4 grid grid-cols-2 gap-x-4 gap-y-3 border-t border-[var(--pos-border)] pt-3 text-sm">
                                <div>
                                    <dt className="text-xs text-[var(--pos-muted)]">Harga jual</dt>
                                    <dd className="mt-0.5 font-semibold tabular-nums">
                                        {money.format(product.selling_price)}
                                    </dd>
                                </div>
                                <div className="text-right">
                                    <dt className="text-xs text-[var(--pos-muted)]">Stok outlet</dt>
                                    <dd className="mt-0.5 font-semibold tabular-nums">
                                        {product.stock_tracked
                                            ? Number(stockByProduct[String(product.id)] ?? 0).toLocaleString('id-ID')
                                            : 'Tidak dilacak'}
                                    </dd>
                                </div>
                                <div>
                                    <dt className="text-xs text-[var(--pos-muted)]">Stok minimum</dt>
                                    <dd className="mt-0.5 tabular-nums">
                                        {Number(product.minimum_stock).toLocaleString('id-ID')}
                                    </dd>
                                </div>
                                {(product.brand_id || product.unit_id) && (
                                    <div className="text-right">
                                        <dt className="text-xs text-[var(--pos-muted)]">Merek / satuan</dt>
                                        <dd className="mt-0.5">
                                            {brands.find((brand) => brand.id === product.brand_id)?.name}
                                            {product.brand_id && product.unit_id ? ' · ' : ''}
                                            {units.find((unit) => unit.id === product.unit_id)?.abbreviation}
                                        </dd>
                                    </div>
                                )}
                            </dl>
                            <div className="mt-4 flex flex-wrap gap-2 border-t border-[var(--pos-border)] pt-3">
                                <Link href={`/products/${product.id}/prices`} className="pos-button-secondary min-h-11">
                                    Riwayat harga
                                </Link>
                                <Link href={`/products/${product.id}/label`} className="pos-button-secondary min-h-11">
                                    Label
                                </Link>
                                {canManage && (
                                    <button type="button" onClick={() => edit(product)} className="pos-button min-h-11">
                                        {product.is_active ? 'Ubah' : 'Ubah / aktifkan'}
                                    </button>
                                )}
                                {canManage && product.is_active && (
                                    <button
                                        type="button"
                                        onClick={() => {
                                            if (window.confirm(`Nonaktifkan ${product.name}?`))
                                                router.delete(`/products/${product.id}`);
                                        }}
                                        className="min-h-11 rounded-lg px-3 font-semibold text-red-800 hover:bg-red-50 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-red-700"
                                    >
                                        Nonaktifkan
                                    </button>
                                )}
                            </div>
                        </article>
                    ))}
                    {products.data.length === 0 && (
                        <div className="rounded-xl border border-[var(--pos-border)] bg-[var(--pos-surface)] px-3 py-10 text-center">
                            <p className="font-semibold">Belum ada produk</p>
                            <p className="mt-1 text-sm text-[var(--pos-secondary)]">
                                Tambahkan produk pertama untuk mulai menyiapkan katalog dan stok outlet.
                            </p>
                        </div>
                    )}
                </div>
                <div className="hidden overflow-x-auto sm:block">
                    <table className="w-full min-w-[760px] border-collapse text-left text-sm">
                        <thead className="bg-[var(--pos-raised)] text-xs uppercase tracking-wide text-[var(--pos-secondary)]">
                            <tr>
                                <th className="px-5 py-3 font-semibold">Produk</th>
                                <th className="px-4 py-3 font-semibold">SKU / Barcode</th>
                                <th className="px-4 py-3 text-right font-semibold">Harga jual</th>
                                <th className="px-4 py-3 text-right font-semibold">Stok outlet</th>
                                <th className="px-4 py-3 font-semibold">Status</th>
                                <th className="px-5 py-3 text-right font-semibold">Aksi</th>
                            </tr>
                        </thead>
                        <tbody className="divide-y divide-[var(--pos-border)]">
                            {products.data.map((product) => (
                                <tr key={product.id} className="hover:bg-[var(--pos-page)]">
                                    <td className="px-5 py-4">
                                        <div className="flex items-center gap-3">
                                            {product.image_url && (
                                                <img
                                                    src={product.image_url}
                                                    alt=""
                                                    className="h-10 w-10 rounded-md object-cover"
                                                />
                                            )}
                                            <p className="font-semibold">{product.name}</p>
                                        </div>
                                        {product.variant_label && (
                                            <p className="mt-0.5 text-xs text-[var(--pos-secondary)]">
                                                Varian · {product.variant_label}
                                            </p>
                                        )}
                                        <p className="mt-0.5 text-xs text-[var(--pos-muted)]">
                                            Min. {Number(product.minimum_stock).toLocaleString('id-ID')}
                                        </p>
                                        {(product.brand_id || product.unit_id) && (
                                            <p className="mt-0.5 text-xs text-[var(--pos-secondary)]">
                                                {brands.find((brand) => brand.id === product.brand_id)?.name}
                                                {product.brand_id && product.unit_id ? ' · ' : ''}
                                                {units.find((unit) => unit.id === product.unit_id)?.abbreviation}
                                            </p>
                                        )}
                                    </td>
                                    <td className="px-4 py-4">
                                        <p className="font-mono text-xs">{product.sku}</p>
                                        <p className="mt-1 text-xs text-[var(--pos-muted)]">{product.barcode || '—'}</p>
                                    </td>
                                    <td className="px-4 py-4 text-right font-medium tabular-nums">
                                        {money.format(product.selling_price)}
                                    </td>
                                    <td className="px-4 py-4 text-right tabular-nums">
                                        {product.stock_tracked
                                            ? Number(stockByProduct[String(product.id)] ?? 0).toLocaleString('id-ID')
                                            : '—'}
                                    </td>
                                    <td className="px-4 py-4">
                                        <span
                                            className={product.is_active ? 'text-green-800' : 'text-[var(--pos-muted)]'}
                                        >
                                            {product.is_active ? 'Aktif' : 'Nonaktif'}
                                        </span>
                                    </td>
                                    <td className="px-5 py-4 text-right">
                                        <div className="inline-flex gap-1">
                                            <Link
                                                href={`/products/${product.id}/prices`}
                                                className="rounded-md px-2.5 py-1.5 font-semibold text-[var(--pos-secondary)] hover:bg-[var(--pos-raised)] focus-visible:outline-2 focus-visible:outline-[var(--pos-primary)]"
                                            >
                                                Riwayat harga
                                            </Link>
                                            <Link
                                                href={`/products/${product.id}/label`}
                                                className="rounded-md px-2.5 py-1.5 font-semibold text-[var(--pos-secondary)] hover:bg-[var(--pos-raised)] focus-visible:outline-2 focus-visible:outline-[var(--pos-primary)]"
                                            >
                                                Label
                                            </Link>
                                            {canManage && (
                                                <>
                                                    <button
                                                        type="button"
                                                        onClick={() => edit(product)}
                                                        className="rounded-md px-2.5 py-1.5 font-semibold text-[var(--pos-primary)] hover:bg-[var(--pos-primary-soft)] focus-visible:outline-2 focus-visible:outline-[var(--pos-primary)]"
                                                    >
                                                        {product.is_active ? 'Ubah' : 'Ubah / aktifkan'}
                                                    </button>
                                                    {product.is_active && (
                                                        <button
                                                            type="button"
                                                            onClick={() => {
                                                                if (window.confirm(`Nonaktifkan ${product.name}?`))
                                                                    router.delete(`/products/${product.id}`);
                                                            }}
                                                            className="rounded-md px-2.5 py-1.5 font-semibold text-red-800 hover:bg-red-50 focus-visible:outline-2 focus-visible:outline-red-700"
                                                        >
                                                            Nonaktifkan
                                                        </button>
                                                    )}
                                                </>
                                            )}
                                        </div>
                                    </td>
                                </tr>
                            ))}
                            {products.data.length === 0 && (
                                <tr>
                                    <td colSpan={6} className="px-5 py-14 text-center">
                                        <p className="font-semibold">Belum ada produk</p>
                                        <p className="mt-1 text-sm text-[var(--pos-secondary)]">
                                            Tambahkan produk pertama untuk mulai menyiapkan katalog dan stok outlet.
                                        </p>
                                    </td>
                                </tr>
                            )}
                        </tbody>
                    </table>
                </div>
                {products.links.length > 3 && (
                    <nav
                        aria-label="Halaman produk"
                        className="flex flex-wrap justify-end gap-1 border-t border-[var(--pos-border)] px-4 py-3"
                    >
                        {products.links.map((link, i) => (
                            <button
                                key={`${link.label}-${i}`}
                                disabled={!link.url || link.active}
                                onClick={() => link.url && router.get(link.url, {}, { preserveState: true })}
                                className={`min-h-9 min-w-9 rounded-md px-3 text-sm ${link.active ? 'bg-[var(--pos-primary)] text-[var(--pos-surface)]' : 'text-[var(--pos-secondary)] hover:bg-[var(--pos-raised)]'} disabled:cursor-default disabled:opacity-50`}
                                dangerouslySetInnerHTML={{ __html: link.label }}
                            />
                        ))}
                    </nav>
                )}
            </section>
        </AppLayout>
    );
}

function Field({ label, error, children }: { label: string; error?: string; children: React.ReactNode }) {
    return (
        <label className="block text-sm font-semibold">
            {label}
            <div className="mt-1.5 font-normal">{children}</div>
            {error && (
                <span role="alert" className="mt-1 block text-xs font-normal text-red-700">
                    {error}
                </span>
            )}
        </label>
    );
}
