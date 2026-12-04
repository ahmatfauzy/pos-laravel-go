import { Head, router, useForm, usePage } from '@inertiajs/react';
import type { FormEvent } from 'react';
import { useEffect, useRef, useState } from 'react';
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
    parent_product_id: number | null;
    variant_label: string | null;
    selling_price: number;
    minimum_stock: string;
    stock_tracked: boolean;
    is_active: boolean;
    quantity: string;
};
type Category = { id: number; name: string };
type Method = { id: number; name: string; kind: 'cash' | 'manual' };
type Customer = { id: number; name: string; membership_number: string | null; loyalty_points: number };
type Loyalty = { is_enabled: boolean; earn_amount: number; point_value: number };
type Promotion = {
    code: string;
    name: string;
    kind: 'discount' | 'bogo';
    category_id: number | null;
    customer_only: boolean;
    discount_type: 'fixed' | 'percent';
    discount_value: number;
    minimum_subtotal: number;
    buy_quantity: number;
    free_quantity: number;
};
type ProductPage = { data: Product[]; links: { url: string | null; label: string; active: boolean }[]; total: number };
type HeldTransaction = {
    id: number;
    customer_id: number | null;
    discount_amount: number;
    loyalty_points_redeemed: number;
    note: string | null;
    updated_at: string;
    items: { product: Product; quantity: string }[];
};
type Props = {
    products: ProductPage;
    categories: Category[];
    customers: Customer[];
    paymentMethods: Method[];
    promotions: Promotion[];
    search: string;
    selectedCategory: number | null;
    canDiscount: boolean;
    taxEnabled: boolean;
    taxRate: string;
    loyalty: Loyalty;
    hasShift: boolean;
    shift: { id: number; expected_cash: number } | null;
    heldTransactions: HeldTransaction[];
    resumedHold: HeldTransaction | null;
    errors: Record<string, string[]>;
};
type Payment = { payment_method_id: number; amount: number; reference: string };
type CartLine = { product: Product; quantity: number };
const money = new Intl.NumberFormat('id-ID', { style: 'currency', currency: 'IDR', maximumFractionDigits: 0 });

export default function POSIndex() {
    const {
        products,
        categories,
        paymentMethods,
        promotions,
        customers,
        search,
        selectedCategory,
        canDiscount,
        taxEnabled,
        taxRate,
        loyalty,
        hasShift,
        heldTransactions,
        resumedHold,
        errors,
    } = usePage<Props>().props;
    const [query, setQuery] = useState(search);
    const [category, setCategory] = useState<number | null>(selectedCategory);
    const [cart, setCart] = useState<CartLine[]>([]);
    const [payments, setPayments] = useState<Payment[]>(
        paymentMethods.length ? [{ payment_method_id: paymentMethods[0].id, amount: 0, reference: '' }] : [],
    );
    const [processing, setProcessing] = useState(false);
    const [holding, setHolding] = useState(false);
    const [fullscreen, setFullscreen] = useState(false);
    const [openShiftSheet, setOpenShiftSheet] = useState(false);
    const [note, setNote] = useState('');
    const [discountAmount, setDiscountAmount] = useState(0);
    const [promotionCode, setPromotionCode] = useState('');
    const [customerID, setCustomerID] = useState<number | null>(null);
    const [loyaltyPointsRedeemed, setLoyaltyPointsRedeemed] = useState(0);
    const searchRef = useRef<HTMLInputElement>(null);
    const customerRef = useRef<HTMLSelectElement>(null);
    const holdRef = useRef<HTMLButtonElement>(null);
    const submitRef = useRef<HTMLButtonElement>(null);
    const submitLock = useRef(false);
    const checkoutKey = useRef<string | null>(null);
    const appliedHoldID = useRef<number | null>(null);
    const previousTotal = useRef(0);
    const opening = useForm({ opening_cash: 0, note: '' });
    const filtered = products.data;

    useEffect(() => {
        if (!resumedHold || appliedHoldID.current === resumedHold.id) return;
        setCart(resumedHold.items.map((item) => ({ product: item.product, quantity: Number(item.quantity) })));
        setCustomerID(resumedHold.customer_id);
        setLoyaltyPointsRedeemed(resumedHold.loyalty_points_redeemed);
        setDiscountAmount(resumedHold.discount_amount);
        setNote(resumedHold.note ?? '');
        appliedHoldID.current = resumedHold.id;
    }, [resumedHold]);

    useEffect(() => {
        function syncFullscreen() {
            setFullscreen(document.fullscreenElement === document.documentElement);
        }
        function exitFallback(event: KeyboardEvent) {
            if (event.key === 'Escape' && fullscreen && !document.fullscreenElement && !event.defaultPrevented) {
                setFullscreen(false);
            }
        }
        document.addEventListener('fullscreenchange', syncFullscreen);
        window.addEventListener('keydown', exitFallback);
        return () => {
            document.removeEventListener('fullscreenchange', syncFullscreen);
            window.removeEventListener('keydown', exitFallback);
        };
    }, [fullscreen]);

    async function toggleFullscreen() {
        if (fullscreen) {
            if (document.fullscreenElement) {
                await document.exitFullscreen().catch(() => undefined);
            }
            setFullscreen(false);
            return;
        }

        setFullscreen(true);
        if (!document.fullscreenElement && document.documentElement.requestFullscreen) {
            await document.documentElement.requestFullscreen().catch(() => setFullscreen(true));
        }
    }

    const subtotal = cart.reduce((sum, line) => sum + Math.round(line.product.selling_price * line.quantity), 0);
    const normalizedPromoCode = promotionCode.trim().toUpperCase();
    const selectedPromotion = promotions.find((promotion) => promotion.code === normalizedPromoCode);
    const selectedCustomer = customers.find((customer) => customer.id === customerID);
    const eligibleLines = selectedPromotion
        ? cart.filter(
              (line) =>
                  selectedPromotion.category_id === null || line.product.category_id === selectedPromotion.category_id,
          )
        : [];
    const eligibleSubtotal = eligibleLines.reduce(
        (sum, line) => sum + Math.round(line.product.selling_price * line.quantity),
        0,
    );
    let promotionDiscount = 0;
    if (
        selectedPromotion &&
        subtotal >= selectedPromotion.minimum_subtotal &&
        (!selectedPromotion.customer_only || selectedCustomer)
    ) {
        if (selectedPromotion.kind === 'bogo') {
            const eligibleUnits = eligibleLines.reduce(
                (sum, line) => sum + (Number.isInteger(line.quantity) ? line.quantity : 0),
                0,
            );
            let freeUnits =
                Math.floor(eligibleUnits / (selectedPromotion.buy_quantity + selectedPromotion.free_quantity)) *
                selectedPromotion.free_quantity;
            for (const line of [...eligibleLines].sort(
                (left, right) => left.product.selling_price - right.product.selling_price,
            )) {
                const units = Number.isInteger(line.quantity) ? line.quantity : 0;
                const discountedUnits = Math.min(units, freeUnits);
                promotionDiscount += discountedUnits * line.product.selling_price;
                freeUnits -= discountedUnits;
                if (freeUnits === 0) break;
            }
        } else {
            promotionDiscount =
                selectedPromotion.discount_type === 'percent'
                    ? Math.round((eligibleSubtotal * selectedPromotion.discount_value) / 100)
                    : selectedPromotion.discount_value;
            promotionDiscount = Math.min(promotionDiscount, Math.max(eligibleSubtotal - 1, 0));
        }
    }
    const discountBeforeLoyalty = normalizedPromoCode
        ? promotionDiscount
        : canDiscount
          ? Math.min(Math.max(discountAmount, 0), Math.max(subtotal - 1, 0))
          : 0;
    const maxRedeemablePoints =
        loyalty.is_enabled && selectedCustomer
            ? Math.min(
                  selectedCustomer.loyalty_points,
                  Math.floor(Math.max(subtotal - discountBeforeLoyalty - 1, 0) / loyalty.point_value),
              )
            : 0;
    const pointsToRedeem = Math.min(Math.max(Math.floor(loyaltyPointsRedeemed), 0), maxRedeemablePoints);
    const loyaltyDiscount = pointsToRedeem * loyalty.point_value;
    const discount = discountBeforeLoyalty + loyaltyDiscount;
    const taxableSubtotal = subtotal - discount;
    const tax = taxEnabled ? Math.round((taxableSubtotal * Number(taxRate)) / 100) : 0;
    const total = taxableSubtotal + tax;
    const tendered = payments.reduce((sum, payment) => sum + (Number.isFinite(payment.amount) ? payment.amount : 0), 0);
    const change = Math.max(tendered - total, 0);
    useEffect(() => {
        setPayments((rows) =>
            rows.map((row) =>
                row.amount === 0 || row.amount === previousTotal.current ? { ...row, amount: total } : row,
            ),
        );
        previousTotal.current = total;
    }, [total]);

    useEffect(() => {
        const term = query.trim();
        if (term === search && category === selectedCategory) return;
        const timeout = window.setTimeout(() => {
            router.get(
                '/pos',
                { q: term || undefined, category_id: category ?? undefined },
                {
                    only: ['products', 'search', 'selectedCategory'],
                    preserveState: true,
                    preserveScroll: true,
                    replace: true,
                },
            );
        }, 220);
        return () => window.clearTimeout(timeout);
    }, [query, category, search, selectedCategory]);

    useEffect(() => {
        function shortcut(event: globalThis.KeyboardEvent) {
            const target = event.target as HTMLElement | null;
            const typing =
                target instanceof HTMLInputElement ||
                target instanceof HTMLTextAreaElement ||
                target instanceof HTMLSelectElement ||
                target?.isContentEditable;
            if (event.key === 'F2' && !typing) {
                event.preventDefault();
                searchRef.current?.focus();
            }
            if (event.key === 'F4' && !typing) {
                event.preventDefault();
                customerRef.current?.focus();
            }
            if (event.key === 'F8' && !typing) {
                event.preventDefault();
                holdRef.current?.click();
            }
            if (event.key === 'F9' && !typing) {
                event.preventDefault();
                submitRef.current?.click();
            }
        }
        window.addEventListener('keydown', shortcut);
        return () => window.removeEventListener('keydown', shortcut);
    }, []);

    function add(product: Product) {
        if (product.stock_tracked && Number(product.quantity) <= 0) return;
        setCart((existing) => {
            const match = existing.find((line) => line.product.id === product.id);
            if (!match) return [...existing, { product, quantity: 1 }];
            if (product.stock_tracked && match.quantity + 1 > Number(product.quantity)) return existing;
            return existing.map((line) =>
                line.product.id === product.id ? { ...line, quantity: line.quantity + 1 } : line,
            );
        });
    }

    function setQuantity(productId: number, quantity: number) {
        setCart((existing) =>
            existing.flatMap((line) => {
                if (line.product.id !== productId) return [line];
                if (quantity <= 0) return [];
                if (line.product.stock_tracked && quantity > Number(line.product.quantity)) return [line];
                return [{ ...line, quantity }];
            }),
        );
    }

    function addPayment() {
        const selected =
            paymentMethods.find((method) => !payments.some((payment) => payment.payment_method_id === method.id)) ??
            paymentMethods[0];
        if (!selected) return;
        setPayments((rows) => [
            ...rows,
            { payment_method_id: selected.id, amount: Math.max(total - tendered, 0), reference: '' },
        ]);
    }

    function updatePayment(index: number, patch: Partial<Payment>) {
        setPayments((rows) => rows.map((row, i) => (i === index ? { ...row, ...patch } : row)));
    }

    function checkout(event: FormEvent) {
        event.preventDefault();
        if (!cart.length || !payments.length || submitLock.current) return;
        submitLock.current = true;
        setProcessing(true);
        const key =
            checkoutKey.current ??
            (typeof crypto !== 'undefined' && 'randomUUID' in crypto
                ? crypto.randomUUID()
                : `${Date.now()}-${Math.random().toString(36).slice(2)}`);
        checkoutKey.current = key;
        router.post(
            '/pos/checkout',
            {
                idempotency_key: key,
                items: cart.map((line) => ({ product_id: line.product.id, quantity: String(line.quantity) })),
                payments: payments.map((payment) => ({
                    payment_method_id: payment.payment_method_id,
                    amount: payment.amount,
                    reference: payment.reference || null,
                })),
                discount_amount: normalizedPromoCode ? 0 : discountBeforeLoyalty,
                promotion_code: normalizedPromoCode || null,
                customer_id: customerID,
                loyalty_points_redeemed: pointsToRedeem,
                note: note || null,
            },
            {
                onSuccess: () => {
                    checkoutKey.current = null;
                },
                onFinish: () => {
                    submitLock.current = false;
                    setProcessing(false);
                },
            },
        );
    }

    function holdTransaction() {
        if (!cart.length || holding) return;
        setHolding(true);
        router.post(
            '/pos/holds',
            {
                items: cart.map((line) => ({ product_id: line.product.id, quantity: String(line.quantity) })),
                customer_id: customerID,
                discount_amount: normalizedPromoCode ? 0 : discountBeforeLoyalty,
                loyalty_points_redeemed: pointsToRedeem,
                note: note || null,
            },
            {
                preserveScroll: true,
                onSuccess: () => {
                    setCart([]);
                    setCustomerID(null);
                    setLoyaltyPointsRedeemed(0);
                    setDiscountAmount(0);
                    setPromotionCode('');
                    setNote('');
                    appliedHoldID.current = null;
                },
                onFinish: () => setHolding(false),
            },
        );
    }

    function resumeTransaction(hold: HeldTransaction) {
        if (cart.length > 0 && !window.confirm('Ganti keranjang saat ini dengan transaksi tertahan?')) return;
        setPromotionCode('');
        router.post(`/pos/holds/${hold.id}/resume`, {}, { preserveScroll: true });
    }

    function discardTransaction(hold: HeldTransaction) {
        if (!window.confirm('Hapus transaksi tertahan ini?')) return;
        router.delete(`/pos/holds/${hold.id}`, { preserveScroll: true });
    }

    if (!hasShift)
        return (
            <AppLayout title="Point of Sale" fullscreen={fullscreen}>
                <Head title="Point of Sale" />
                <div className="mx-auto max-w-xl">
                    <div className="mb-4 flex justify-end">
                        <FullscreenButton fullscreen={fullscreen} onClick={toggleFullscreen} />
                    </div>
                    <div className="rounded-xl border border-[var(--pos-border)] bg-[var(--pos-surface)] p-6 sm:p-8">
                        <h2 className="text-xl font-semibold">Buka shift untuk mulai</h2>
                        <p className="mt-2 text-sm leading-6 text-[var(--pos-secondary)]">
                            Setiap transaksi harus terkait dengan shift kasir aktif agar pergerakan uang dapat
                            direkonsiliasi.
                        </p>
                        <button
                            type="button"
                            onClick={() => setOpenShiftSheet(true)}
                            className="pos-button mt-6 w-full"
                        >
                            Buka shift
                        </button>
                    </div>
                </div>
                <SideSheet
                    open={openShiftSheet}
                    onClose={() => setOpenShiftSheet(false)}
                    title="Buka shift"
                    description="Masukkan saldo awal di laci kas sebelum transaksi pertama."
                >
                    <form
                        onSubmit={(event) => {
                            event.preventDefault();
                            opening.post('/shifts', { onSuccess: () => setOpenShiftSheet(false) });
                        }}
                        className="space-y-4"
                    >
                        <label className="block text-sm font-semibold">
                            Saldo awal kas (Rp)
                            <RupiahInput
                                className="pos-input mt-1.5"
                                required
                                value={opening.data.opening_cash}
                                onValueChange={(amount) => opening.setData('opening_cash', amount)}
                            />
                        </label>
                        <label className="block text-sm font-semibold">
                            Catatan awal
                            <input
                                className="pos-input mt-1.5"
                                value={opening.data.note}
                                onChange={(event) => opening.setData('note', event.target.value)}
                            />
                        </label>
                        <button disabled={opening.processing} className="pos-button w-full">
                            {opening.processing ? 'Membuka shift…' : 'Buka shift dan lanjut'}
                        </button>
                    </form>
                </SideSheet>
            </AppLayout>
        );

    return (
        <AppLayout title="Point of Sale" fullscreen={fullscreen}>
            <Head title="Point of Sale" />
            <div
                className={`mb-4 flex items-center justify-between gap-4 ${fullscreen ? 'sticky top-0 z-20 -mx-4 border-b border-[var(--pos-border)] bg-[var(--pos-page)] px-4 py-3 sm:-mx-6 sm:px-6' : ''}`}
            >
                <h2 className="text-xl font-semibold tracking-[-0.02em]">Point of Sale</h2>
                <FullscreenButton fullscreen={fullscreen} onClick={toggleFullscreen} />
            </div>
            {heldTransactions.length > 0 && (
                <details className="mb-5 rounded-xl border border-[var(--pos-border)] bg-[var(--pos-surface)]">
                    <summary className="cursor-pointer px-5 py-3 font-semibold focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-[var(--pos-primary)]">
                        Transaksi tertahan{' '}
                        <span className="ml-1 text-sm font-normal text-[var(--pos-muted)]">
                            ({heldTransactions.length})
                        </span>
                    </summary>
                    <div className="grid gap-2 border-t border-[var(--pos-border)] p-3 sm:grid-cols-2 xl:grid-cols-3">
                        {heldTransactions.map((hold) => {
                            const itemCount = hold.items.reduce((total, item) => total + Number(item.quantity), 0);
                            const heldTotal = hold.items.reduce(
                                (total, item) => total + Math.round(item.product.selling_price * Number(item.quantity)),
                                0,
                            );
                            const isActive = resumedHold?.id === hold.id;
                            return (
                                <div
                                    key={hold.id}
                                    className="flex min-w-0 items-center justify-between gap-3 rounded-lg border border-[var(--pos-border)] px-3 py-2.5"
                                >
                                    <div className="min-w-0">
                                        <p className="truncate text-sm font-semibold">
                                            {itemCount.toLocaleString('id-ID')} item · {money.format(heldTotal)}
                                        </p>
                                        <p className="truncate text-xs text-[var(--pos-muted)]">
                                            {isActive
                                                ? 'Sedang dilanjutkan'
                                                : new Intl.DateTimeFormat('id-ID', {
                                                      dateStyle: 'short',
                                                      timeStyle: 'short',
                                                  }).format(new Date(hold.updated_at))}
                                        </p>
                                    </div>
                                    <div className="flex shrink-0 items-center gap-1">
                                        {!isActive && (
                                            <button
                                                type="button"
                                                onClick={() => resumeTransaction(hold)}
                                                className="min-h-11 rounded-md px-3 text-sm font-semibold text-[var(--pos-primary)] hover:bg-[var(--pos-primary-soft)]"
                                            >
                                                Lanjutkan
                                            </button>
                                        )}
                                        <button
                                            type="button"
                                            aria-label={`Hapus transaksi tertahan senilai ${money.format(heldTotal)}`}
                                            onClick={() => discardTransaction(hold)}
                                            className="min-h-11 min-w-11 rounded-md px-2 text-sm font-semibold text-red-800 hover:bg-red-50"
                                        >
                                            Hapus
                                        </button>
                                    </div>
                                </div>
                            );
                        })}
                    </div>
                </details>
            )}
            <div className="grid items-start gap-5 xl:grid-cols-[minmax(0,1.8fr)_minmax(360px,1fr)]">
                <section className="min-w-0">
                    <div className="mb-4 flex flex-col gap-3 sm:flex-row">
                        <label className="relative min-w-0 flex-1">
                            <span className="sr-only">Cari produk atau pindai barcode</span>
                            <input
                                ref={searchRef}
                                value={query}
                                onChange={(event) => setQuery(event.target.value)}
                                placeholder="Cari nama, SKU, barcode · F2"
                                className="pos-input min-h-12 pl-4"
                            />
                        </label>
                        <div className="flex items-center rounded-lg border border-[var(--pos-border)] bg-[var(--pos-surface)] px-3 text-sm text-[var(--pos-secondary)]">
                            {products.total.toLocaleString('id-ID')} produk
                        </div>
                    </div>
                    <div role="group" aria-label="Filter kategori" className="mb-4 flex gap-2 overflow-x-auto pb-1">
                        <button
                            type="button"
                            aria-pressed={category === null}
                            onClick={() => setCategory(null)}
                            className={`min-h-11 shrink-0 rounded-full px-4 py-2 text-sm font-semibold ${category === null ? 'bg-[var(--pos-primary)] text-[var(--pos-surface)]' : 'border border-[var(--pos-border)] bg-[var(--pos-surface)] hover:bg-[var(--pos-raised)]'}`}
                        >
                            Semua
                        </button>
                        {categories.map((item) => (
                            <button
                                key={item.id}
                                type="button"
                                aria-pressed={category === item.id}
                                onClick={() => setCategory(item.id)}
                                className={`min-h-11 shrink-0 rounded-full px-4 py-2 text-sm font-semibold ${category === item.id ? 'bg-[var(--pos-primary)] text-[var(--pos-surface)]' : 'border border-[var(--pos-border)] bg-[var(--pos-surface)] hover:bg-[var(--pos-raised)]'}`}
                            >
                                {item.name}
                            </button>
                        ))}
                    </div>
                    <div className="grid grid-cols-2 gap-3 sm:grid-cols-3 2xl:grid-cols-4">
                        {filtered.map((product) => {
                            const soldOut = product.stock_tracked && Number(product.quantity) <= 0;
                            return (
                                <button
                                    key={product.id}
                                    disabled={soldOut}
                                    onClick={() => add(product)}
                                    className="min-h-32 rounded-xl border border-[var(--pos-border)] bg-[var(--pos-surface)] p-4 text-left transition hover:border-[var(--pos-border)] hover:bg-[var(--pos-page)] focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-[var(--pos-primary)] disabled:cursor-not-allowed disabled:opacity-55"
                                >
                                    {product.image_url && (
                                        <img
                                            src={product.image_url}
                                            alt=""
                                            className="mb-2 h-20 w-full rounded-md object-cover"
                                        />
                                    )}
                                    <span className="line-clamp-2 block min-h-10 font-semibold leading-5">
                                        {product.name}
                                    </span>
                                    {product.variant_label && (
                                        <span className="mt-1 block truncate text-xs font-semibold text-[var(--pos-primary)]">
                                            {product.variant_label}
                                        </span>
                                    )}
                                    <span className="mt-2 block font-mono text-[11px] text-[var(--pos-muted)]">
                                        {product.sku}
                                    </span>
                                    <span className="mt-3 flex items-end justify-between gap-2">
                                        <span className="font-semibold tabular-nums">
                                            {money.format(product.selling_price)}
                                        </span>
                                        <span className="text-xs tabular-nums text-[var(--pos-secondary)]">
                                            {product.stock_tracked
                                                ? `${Number(product.quantity).toLocaleString('id-ID')} stok`
                                                : 'Nonstok'}
                                        </span>
                                    </span>
                                </button>
                            );
                        })}
                        {filtered.length === 0 && (
                            <p className="col-span-full rounded-xl border border-dashed border-[var(--pos-border)] px-5 py-12 text-center text-sm text-[var(--pos-secondary)]">
                                Produk tidak ditemukan. Periksa kata kunci atau kategori.
                            </p>
                        )}
                    </div>
                    {products.links.length > 3 && (
                        <nav aria-label="Halaman katalog produk" className="mt-4 flex justify-end gap-1">
                            {products.links.map((link, index) => (
                                <button
                                    type="button"
                                    key={index}
                                    disabled={!link.url || link.active}
                                    onClick={() =>
                                        link.url &&
                                        router.get(link.url, {}, { preserveState: true, preserveScroll: true })
                                    }
                                    className={`min-h-11 min-w-11 rounded-md px-3 text-sm ${link.active ? 'bg-[var(--pos-primary)] text-[var(--pos-surface)]' : 'border border-[var(--pos-border)] bg-[var(--pos-surface)] hover:bg-[var(--pos-raised)]'} disabled:cursor-default disabled:opacity-50`}
                                    dangerouslySetInnerHTML={{ __html: link.label }}
                                />
                            ))}
                        </nav>
                    )}
                </section>

                <aside className={`xl:sticky ${fullscreen ? 'xl:top-4' : 'xl:top-[92px]'}`}>
                    <form
                        onSubmit={checkout}
                        className="rounded-xl border border-[var(--pos-border)] bg-[var(--pos-surface)]"
                    >
                        <div className="flex flex-col gap-2 border-b border-[var(--pos-border)] px-5 py-4 sm:flex-row sm:items-center sm:justify-between">
                            <div>
                                <h2 className="font-semibold">Keranjang</h2>
                                <p className="mt-0.5 text-xs text-[var(--pos-muted)]">
                                    Shift aktif · siap menerima transaksi
                                </p>
                            </div>
                            <div className="flex w-full items-center justify-between gap-1 sm:w-auto sm:justify-end">
                                <button
                                    ref={holdRef}
                                    type="button"
                                    disabled={!cart.length || holding}
                                    onClick={holdTransaction}
                                    className="min-h-11 rounded-md px-3 py-2 text-sm font-semibold text-[var(--pos-primary)] hover:bg-[var(--pos-primary-soft)] disabled:opacity-40"
                                >
                                    {holding ? 'Menyimpan…' : 'Tahan · F8'}
                                </button>
                                <button
                                    type="button"
                                    disabled={!cart.length}
                                    onClick={() => {
                                        if (window.confirm('Kosongkan seluruh keranjang?')) {
                                            setCart([]);
                                            setDiscountAmount(0);
                                            setPromotionCode('');
                                        }
                                    }}
                                    className="min-h-11 rounded-md px-3 text-sm font-semibold text-[var(--pos-secondary)] hover:bg-[var(--pos-raised)] disabled:opacity-40"
                                >
                                    Kosongkan
                                </button>
                            </div>
                        </div>
                        <div className="max-h-[42vh] min-h-28 space-y-3 overflow-y-auto px-5 py-4">
                            {cart.map((line) => (
                                <div
                                    key={line.product.id}
                                    className="border-b border-[var(--pos-border)] pb-3 last:border-0"
                                >
                                    <div className="flex justify-between gap-3">
                                        <div className="min-w-0">
                                            <p className="truncate text-sm font-semibold">
                                                {productLabel(line.product)}
                                            </p>
                                            <p className="mt-0.5 text-xs text-[var(--pos-muted)]">
                                                {money.format(line.product.selling_price)} / unit
                                            </p>
                                        </div>
                                        <button
                                            type="button"
                                            aria-label={`Hapus ${line.product.name}`}
                                            onClick={() => setQuantity(line.product.id, 0)}
                                            className="min-h-11 min-w-11 shrink-0 rounded px-2 text-sm text-red-800 hover:bg-red-50"
                                        >
                                            Hapus
                                        </button>
                                    </div>
                                    <div className="mt-2 flex items-center justify-between">
                                        <div className="inline-flex items-center rounded-md border border-[var(--pos-border)]">
                                            <button
                                                type="button"
                                                aria-label={`Kurangi jumlah ${line.product.name}`}
                                                onClick={() => setQuantity(line.product.id, line.quantity - 1)}
                                                className="size-11 shrink-0 font-semibold hover:bg-[var(--pos-raised)]"
                                            >
                                                −
                                            </button>
                                            <label className="sr-only" htmlFor={`quantity-${line.product.id}`}>
                                                Kuantitas
                                            </label>
                                            <input
                                                id={`quantity-${line.product.id}`}
                                                type="number"
                                                min="0.001"
                                                step="0.001"
                                                value={line.quantity}
                                                onChange={(event) =>
                                                    setQuantity(line.product.id, Number(event.target.value))
                                                }
                                                className="w-16 border-0 bg-transparent p-1 text-center text-sm tabular-nums focus:outline-none"
                                            />
                                            <button
                                                type="button"
                                                aria-label={`Tambah jumlah ${line.product.name}`}
                                                onClick={() => setQuantity(line.product.id, line.quantity + 1)}
                                                className="size-11 shrink-0 font-semibold hover:bg-[var(--pos-raised)]"
                                            >
                                                +
                                            </button>
                                        </div>
                                        <span className="text-sm font-semibold tabular-nums">
                                            {money.format(Math.round(line.product.selling_price * line.quantity))}
                                        </span>
                                    </div>
                                </div>
                            ))}
                            {cart.length === 0 && (
                                <p className="py-7 text-center text-sm text-[var(--pos-muted)]">
                                    Pilih produk untuk memulai transaksi.
                                </p>
                            )}
                        </div>
                        <div className="space-y-2 border-t border-[var(--pos-border)] px-5 py-4 text-sm">
                            <MoneyRow label="Subtotal" amount={subtotal} />
                            {discountBeforeLoyalty > 0 && (
                                <MoneyRow
                                    label={selectedPromotion ? `Promo ${selectedPromotion.code}` : 'Diskon transaksi'}
                                    amount={-discountBeforeLoyalty}
                                />
                            )}
                            {loyaltyDiscount > 0 && (
                                <MoneyRow label={`Penukaran ${pointsToRedeem} poin`} amount={-loyaltyDiscount} />
                            )}
                            <MoneyRow label={`Pajak${taxEnabled ? ` (${taxRate}%)` : ''}`} amount={tax} />
                            <div className="flex justify-between border-t border-[var(--pos-border)] pt-3 text-base font-semibold">
                                <span>Total</span>
                                <span className="tabular-nums">{money.format(total)}</span>
                            </div>
                        </div>
                        <div className="border-t border-[var(--pos-border)] px-5 py-4">
                            {canDiscount && (
                                <label className="mb-4 block text-sm font-semibold">
                                    Diskon transaksi (Rp)
                                    <RupiahInput
                                        aria-describedby="discount-help"
                                        value={discountAmount}
                                        disabled={Boolean(normalizedPromoCode)}
                                        onValueChange={(amount) => setDiscountAmount(Math.max(0, amount))}
                                        className="pos-input mt-1.5 min-h-10 text-right text-sm tabular-nums"
                                    />
                                    <span
                                        id="discount-help"
                                        className="mt-1 block text-xs font-normal text-[var(--pos-muted)]"
                                    >
                                        Diskon diterapkan sebelum pajak.
                                    </span>
                                    {errors.discount_amount?.[0] && (
                                        <span role="alert" className="mt-1 block text-sm font-normal text-red-700">
                                            {errors.discount_amount[0]}
                                        </span>
                                    )}
                                </label>
                            )}
                            <label className="mb-4 block text-sm font-semibold">
                                Kode promo
                                <input
                                    aria-describedby="promotion-help"
                                    value={promotionCode}
                                    onChange={(event) => setPromotionCode(event.target.value.toUpperCase())}
                                    maxLength={40}
                                    autoCapitalize="characters"
                                    className="pos-input mt-1.5 min-h-10 text-sm uppercase"
                                    placeholder="Masukkan kode"
                                />
                                <span
                                    id="promotion-help"
                                    className="mt-1 block text-xs font-normal text-[var(--pos-muted)]"
                                >
                                    {selectedPromotion
                                        ? subtotal < selectedPromotion.minimum_subtotal
                                            ? `Minimum belanja ${money.format(selectedPromotion.minimum_subtotal)}.`
                                            : selectedPromotion.customer_only && !selectedCustomer
                                              ? 'Pilih pelanggan untuk memakai promo ini.'
                                              : selectedPromotion.kind === 'bogo'
                                                ? `${selectedPromotion.name} · beli ${selectedPromotion.buy_quantity} gratis ${selectedPromotion.free_quantity}, diskon ${money.format(promotionDiscount)}.`
                                                : eligibleSubtotal <= 0
                                                  ? 'Keranjang belum berisi produk yang memenuhi promo.'
                                                  : `${selectedPromotion.name} · diskon ${money.format(promotionDiscount)}.`
                                        : normalizedPromoCode
                                          ? 'Kode akan diverifikasi saat checkout.'
                                          : 'Kode promo tidak digabung dengan diskon manual.'}
                                </span>
                                {errors.promotion_code?.[0] && (
                                    <span role="alert" className="mt-1 block text-sm font-normal text-red-700">
                                        {errors.promotion_code[0]}
                                    </span>
                                )}
                            </label>
                            <label className="mb-4 block text-sm font-semibold">
                                Pelanggan <span className="font-normal text-[var(--pos-muted)]">(opsional · F4)</span>
                                <select
                                    ref={customerRef}
                                    value={customerID ?? ''}
                                    onChange={(event) => {
                                        setCustomerID(event.target.value ? Number(event.target.value) : null);
                                        setLoyaltyPointsRedeemed(0);
                                    }}
                                    className="pos-input mt-1.5 min-h-10 text-sm font-normal"
                                >
                                    <option value="">Pelanggan umum</option>
                                    {customers.map((customer) => (
                                        <option key={customer.id} value={customer.id}>
                                            {customer.name} · {customer.loyalty_points} poin
                                            {customer.membership_number ? ` · ${customer.membership_number}` : ''}
                                        </option>
                                    ))}
                                </select>
                            </label>
                            {loyalty.is_enabled && selectedCustomer && (
                                <label className="mb-4 block text-sm font-semibold">
                                    Tukar poin ({selectedCustomer.loyalty_points} tersedia)
                                    <input
                                        type="number"
                                        min="0"
                                        max={maxRedeemablePoints}
                                        step="1"
                                        value={pointsToRedeem}
                                        onChange={(event) => setLoyaltyPointsRedeemed(Number(event.target.value) || 0)}
                                        className="pos-input mt-1.5 min-h-10 text-sm font-normal"
                                    />
                                    <span className="mt-1 block text-xs font-normal text-[var(--pos-muted)]">
                                        1 poin mengurangi {money.format(loyalty.point_value)} dari subtotal sebelum
                                        pajak.
                                    </span>
                                    {errors.loyalty_points_redeemed?.[0] && (
                                        <span role="alert" className="mt-1 block text-xs text-red-700">
                                            {errors.loyalty_points_redeemed[0]}
                                        </span>
                                    )}
                                </label>
                            )}
                            <label className="mb-4 block text-sm font-semibold">
                                Catatan transaksi
                                <input
                                    value={note}
                                    onChange={(event) => setNote(event.target.value)}
                                    maxLength={1000}
                                    className="pos-input mt-1.5 min-h-10 text-sm font-normal"
                                    placeholder="Opsional"
                                />
                            </label>
                            <div className="mb-3 flex items-center justify-between">
                                <h3 className="text-sm font-semibold">Pembayaran</h3>
                                <button
                                    type="button"
                                    onClick={addPayment}
                                    disabled={payments.length >= paymentMethods.length}
                                    className="min-h-11 rounded-md px-3 text-sm font-semibold text-[var(--pos-primary)] hover:bg-[var(--pos-primary-soft)] disabled:opacity-50"
                                >
                                    Tambah metode
                                </button>
                            </div>
                            <div className="space-y-3">
                                {payments.map((payment, index) => (
                                    <div
                                        key={`${index}-${payment.payment_method_id}`}
                                        className="grid grid-cols-[minmax(0,1fr)_minmax(100px,0.8fr)_auto] items-center gap-2"
                                    >
                                        <label className="sr-only" htmlFor={`payment-method-${index}`}>
                                            Metode pembayaran
                                        </label>
                                        <select
                                            id={`payment-method-${index}`}
                                            value={payment.payment_method_id}
                                            onChange={(e) =>
                                                updatePayment(index, { payment_method_id: Number(e.target.value) })
                                            }
                                            className="pos-input min-h-11 px-2 text-sm"
                                        >
                                            {paymentMethods.map((method) => (
                                                <option key={method.id} value={method.id}>
                                                    {method.name}
                                                </option>
                                            ))}
                                        </select>
                                        <label className="sr-only" htmlFor={`payment-amount-${index}`}>
                                            Nominal pembayaran
                                        </label>
                                        <RupiahInput
                                            id={`payment-amount-${index}`}
                                            value={payment.amount}
                                            onValueChange={(amount) => updatePayment(index, { amount })}
                                            className="pos-input min-h-11 px-2 text-right text-sm tabular-nums"
                                        />
                                        {payments.length > 1 ? (
                                            <button
                                                type="button"
                                                aria-label={`Hapus metode pembayaran ${index + 1}`}
                                                onClick={() =>
                                                    setPayments((rows) => rows.filter((_, i) => i !== index))
                                                }
                                                className="min-h-11 min-w-11 rounded p-2 text-red-800 hover:bg-red-50"
                                            >
                                                ×
                                            </button>
                                        ) : (
                                            <span />
                                        )}
                                        {paymentMethods.find((method) => method.id === payment.payment_method_id)
                                            ?.kind === 'manual' && (
                                            <input
                                                aria-label="Referensi pembayaran manual"
                                                placeholder="Referensi (opsional)"
                                                value={payment.reference}
                                                onChange={(e) => updatePayment(index, { reference: e.target.value })}
                                                className="pos-input col-span-3 min-h-9 text-xs"
                                            />
                                        )}
                                    </div>
                                ))}
                            </div>
                            <p className="mt-3 flex justify-between text-xs text-[var(--pos-secondary)]">
                                <span>{tendered < total ? 'Kekurangan pembayaran' : 'Uang kembali'}</span>
                                <strong className="tabular-nums">
                                    {money.format(tendered < total ? total - tendered : change)}
                                </strong>
                            </p>
                            {errors.payments?.[0] && (
                                <p role="alert" className="mt-2 text-sm text-red-700">
                                    {errors.payments[0]}
                                </p>
                            )}
                            {errors.items?.[0] && (
                                <p role="alert" className="mt-2 text-sm text-red-700">
                                    {errors.items[0]}
                                </p>
                            )}
                            {errors.shift?.[0] && (
                                <p role="alert" className="mt-2 text-sm text-red-700">
                                    {errors.shift[0]}
                                </p>
                            )}
                            <button
                                ref={submitRef}
                                type="submit"
                                disabled={!cart.length || tendered < total || processing}
                                className="pos-button mt-4 w-full disabled:cursor-not-allowed disabled:opacity-50"
                            >
                                {processing ? 'Memproses transaksi…' : 'Bayar · F9'}
                            </button>
                            <p className="mt-2 text-center text-[11px] leading-4 text-[var(--pos-muted)]">
                                Metode non-tunai dicatat manual; belum terhubung ke payment gateway.
                            </p>
                        </div>
                    </form>
                </aside>
            </div>
        </AppLayout>
    );
}

function MoneyRow({ label, amount }: { label: string; amount: number }) {
    return (
        <div className="flex justify-between text-[var(--pos-secondary)]">
            <span>{label}</span>
            <span className="tabular-nums">{money.format(amount)}</span>
        </div>
    );
}

function productLabel(product: Product) {
    return product.variant_label ? `${product.name} · ${product.variant_label}` : product.name;
}

function FullscreenButton({ fullscreen, onClick }: { fullscreen: boolean; onClick: () => void }) {
    return (
        <button
            type="button"
            onClick={onClick}
            aria-pressed={fullscreen}
            className="inline-flex min-h-10 shrink-0 items-center gap-2 rounded-lg border border-[var(--pos-border)] bg-[var(--pos-surface)] px-3 text-sm font-semibold text-[var(--pos-secondary)] transition hover:bg-[var(--pos-raised)] focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-[var(--pos-primary)]"
        >
            <svg
                aria-hidden="true"
                viewBox="0 0 20 20"
                fill="none"
                className="h-4 w-4"
                stroke="currentColor"
                strokeWidth="1.6"
            >
                {fullscreen ? (
                    <>
                        <path d="M7 3v4H3M13 3v4h4M7 17v-4H3m10 4v-4h4" />
                    </>
                ) : (
                    <>
                        <path d="M3 7V3h4m6 0h4v4M3 13v4h4m10-4v4h-4" />
                    </>
                )}
            </svg>
            {fullscreen ? 'Keluar layar penuh' : 'Layar penuh'}
        </button>
    );
}
