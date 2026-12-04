import { Link, router, usePage } from '@inertiajs/react';
import type { PropsWithChildren } from 'react';
import { useLayoutEffect, useRef } from 'react';

type Outlet = { id: number; name: string };
type SharedProps = {
    auth: {
        user: { id: number; name: string; email: string } | null;
        permissions: string[];
        outlets: Outlet[];
        activeOutletId: number;
    };
};

export default function AppLayout({
    children,
    title,
    fullscreen = false,
}: PropsWithChildren<{ title: string; fullscreen?: boolean }>) {
    const page = usePage<SharedProps>();
    const { auth } = page.props;
    const sidebarNavRef = useRef<HTMLElement>(null);
    const currentPath = page.url.split('?')[0];
    const activeOutlet = auth.outlets.find((outlet) => outlet.id === auth.activeOutletId);
    const isActive = (href: string) => currentPath === href || (href !== '/' && currentPath.startsWith(`${href}/`));
    const navClass = (href: string, nested = false) =>
        `flex min-h-11 items-center gap-3 rounded-lg px-3 py-2.5 text-sm transition focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-[var(--pos-primary)] ${nested ? 'ml-9 mt-1' : ''} ${isActive(href) ? 'border-l-[3px] border-[var(--pos-primary)] bg-[var(--pos-primary-soft)] pl-[9px] font-semibold text-[var(--pos-primary)]' : 'text-[var(--pos-secondary)] hover:bg-[var(--pos-raised)]'}`;
    const mobileNavClass = (href: string) =>
        `shrink-0 min-h-11 rounded-md px-3 py-2 text-sm font-semibold ${isActive(href) ? 'bg-[var(--pos-primary-soft)] text-[var(--pos-primary)]' : 'text-[var(--pos-secondary)] hover:bg-[var(--pos-raised)]'}`;

    useLayoutEffect(() => {
        const nav = sidebarNavRef.current;
        if (!nav || fullscreen) return;

        const storageKey = `pos-sidebar-scroll:${auth.user?.id ?? 'guest'}`;
        try {
            const savedPosition = Number(window.sessionStorage.getItem(storageKey));
            if (Number.isFinite(savedPosition)) nav.scrollTop = savedPosition;
        } catch {
            // Sidebar navigation still works if browser storage is unavailable.
        }

        const savePosition = () => {
            try {
                window.sessionStorage.setItem(storageKey, String(nav.scrollTop));
            } catch {
                // Keep scroll handling non-blocking when browser storage is unavailable.
            }
        };

        nav.addEventListener('scroll', savePosition, { passive: true });
        return () => nav.removeEventListener('scroll', savePosition);
    }, [auth.user?.id, fullscreen]);

    return (
        <div
            className={`${fullscreen ? 'h-dvh overflow-hidden' : 'min-h-screen'} bg-[var(--pos-page)] text-[var(--pos-ink)]`}
        >
            {!fullscreen && (
                <aside className="fixed inset-y-0 left-0 z-20 hidden w-64 flex-col border-r border-[var(--pos-border)] bg-[var(--pos-surface)] lg:flex">
                    <div className="flex h-[72px] items-center gap-3 border-b border-[var(--pos-border)] px-6">
                        <div className="min-w-0">
                            <p className="truncate font-display text-base font-bold">Ritel POS</p>
                            <p className="text-xs text-[var(--pos-muted)]">Operasional toko</p>
                        </div>
                    </div>
                    <nav
                        ref={sidebarNavRef}
                        aria-label="Navigasi utama"
                        className="flex-1 space-y-6 overflow-y-auto px-3 py-6"
                    >
                        <div>
                            <p className="px-3 pb-2 text-[11px] font-semibold uppercase tracking-[0.12em] text-[var(--pos-muted)]">
                                Ringkasan
                            </p>
                            <Link href="/" className={navClass('/')} aria-current={isActive('/') ? 'page' : undefined}>
                                <Icon name="chart" /> Dashboard
                            </Link>
                        </div>
                        {auth.permissions.includes('pos.sell') && (
                            <div>
                                <p className="px-3 pb-2 text-[11px] font-semibold uppercase tracking-[0.12em] text-[var(--pos-muted)]">
                                    Penjualan
                                </p>
                                <Link
                                    href="/pos"
                                    className={navClass('/pos')}
                                    aria-current={isActive('/pos') ? 'page' : undefined}
                                >
                                    <Icon name="cart" /> Point of Sale
                                </Link>
                            </div>
                        )}
                        {auth.permissions.includes('promotions.manage') && (
                            <div>
                                <p className="px-3 pb-2 text-[11px] font-semibold uppercase tracking-[0.12em] text-[var(--pos-muted)]">
                                    Penjualan
                                </p>
                                <Link
                                    href="/promotions"
                                    className={navClass('/promotions')}
                                    aria-current={isActive('/promotions') ? 'page' : undefined}
                                >
                                    <Icon name="receipt" /> Promosi dan voucher
                                </Link>
                            </div>
                        )}
                        {auth.permissions.includes('sales.view') && (
                            <div>
                                <p className="px-3 pb-2 text-[11px] font-semibold uppercase tracking-[0.12em] text-[var(--pos-muted)]">
                                    Riwayat
                                </p>
                                <Link
                                    href="/sales"
                                    className={navClass('/sales')}
                                    aria-current={isActive('/sales') ? 'page' : undefined}
                                >
                                    <Icon name="receipt" /> Transaksi
                                </Link>
                            </div>
                        )}
                        {auth.permissions.includes('customers.view') && (
                            <div>
                                <p className="px-3 pb-2 text-[11px] font-semibold uppercase tracking-[0.12em] text-[var(--pos-muted)]">
                                    Pelanggan
                                </p>
                                <Link
                                    href="/customers"
                                    className={navClass('/customers')}
                                    aria-current={isActive('/customers') ? 'page' : undefined}
                                >
                                    <Icon name="users" /> Daftar pelanggan
                                </Link>
                            </div>
                        )}
                        {auth.permissions.some(
                            (permission) => permission === 'products.view' || permission === 'products.manage',
                        ) && (
                            <div>
                                <p className="px-3 pb-2 text-[11px] font-semibold uppercase tracking-[0.12em] text-[var(--pos-muted)]">
                                    Persediaan
                                </p>
                                <Link
                                    href="/products"
                                    className={navClass('/products')}
                                    aria-current={isActive('/products') ? 'page' : undefined}
                                >
                                    <Icon name="box" /> Produk
                                </Link>
                                {auth.permissions.includes('products.view') && (
                                    <Link
                                        href="/categories"
                                        className={navClass('/categories', true)}
                                        aria-current={isActive('/categories') ? 'page' : undefined}
                                    >
                                        Kategori
                                    </Link>
                                )}
                                {auth.permissions.includes('products.view') && (
                                    <Link
                                        href="/catalog/attributes"
                                        className={navClass('/catalog/attributes', true)}
                                        aria-current={isActive('/catalog/attributes') ? 'page' : undefined}
                                    >
                                        Merek & satuan
                                    </Link>
                                )}
                            </div>
                        )}
                        {auth.permissions.includes('inventory.view') && (
                            <div>
                                <p className="px-3 pb-2 text-[11px] font-semibold uppercase tracking-[0.12em] text-[var(--pos-muted)]">
                                    Persediaan
                                </p>
                                <Link
                                    href="/inventory"
                                    className={navClass('/inventory')}
                                    aria-current={isActive('/inventory') ? 'page' : undefined}
                                >
                                    <Icon name="layers" /> Stok & pergerakan
                                </Link>
                            </div>
                        )}
                        {auth.permissions.includes('purchasing.view') && (
                            <div>
                                <p className="px-3 pb-2 text-[11px] font-semibold uppercase tracking-[0.12em] text-[var(--pos-muted)]">
                                    Pembelian
                                </p>
                                <Link
                                    href="/purchases"
                                    className={navClass('/purchases')}
                                    aria-current={isActive('/purchases') ? 'page' : undefined}
                                >
                                    <Icon name="clipboard" /> Purchase order
                                </Link>
                                {auth.permissions.includes('suppliers.view') && (
                                    <Link
                                        href="/suppliers"
                                        className={navClass('/suppliers')}
                                        aria-current={isActive('/suppliers') ? 'page' : undefined}
                                    >
                                        <Icon name="users" /> Supplier
                                    </Link>
                                )}
                            </div>
                        )}
                        {auth.permissions.includes('shifts.manage') && (
                            <div>
                                <p className="px-3 pb-2 text-[11px] font-semibold uppercase tracking-[0.12em] text-[var(--pos-muted)]">
                                    Operasional
                                </p>
                                <Link
                                    href="/shifts"
                                    className={navClass('/shifts')}
                                    aria-current={isActive('/shifts') ? 'page' : undefined}
                                >
                                    <Icon name="clock" /> Shift kasir
                                </Link>
                                {auth.permissions.includes('cash.manage') && (
                                    <Link
                                        href="/cash-registers"
                                        className={navClass('/cash-registers', true)}
                                        aria-current={isActive('/cash-registers') ? 'page' : undefined}
                                    >
                                        Register kasir
                                    </Link>
                                )}
                                {auth.permissions.includes('expenses.view') && (
                                    <Link
                                        href="/expenses"
                                        className={navClass('/expenses')}
                                        aria-current={isActive('/expenses') ? 'page' : undefined}
                                    >
                                        <Icon name="receipt" /> Pengeluaran
                                    </Link>
                                )}
                            </div>
                        )}
                        {auth.permissions.includes('reports.view') && (
                            <div>
                                <p className="px-3 pb-2 text-[11px] font-semibold uppercase tracking-[0.12em] text-[var(--pos-muted)]">
                                    Analitik
                                </p>
                                <Link
                                    href="/reports/sales"
                                    className={navClass('/reports/sales')}
                                    aria-current={isActive('/reports/sales') ? 'page' : undefined}
                                >
                                    <Icon name="chart" /> Laporan penjualan
                                </Link>
                                <Link
                                    href="/reports/inventory"
                                    className={navClass('/reports/inventory')}
                                    aria-current={isActive('/reports/inventory') ? 'page' : undefined}
                                >
                                    <Icon name="box" /> Valuasi persediaan
                                </Link>
                                <Link
                                    href="/reports/purchases"
                                    className={navClass('/reports/purchases')}
                                    aria-current={isActive('/reports/purchases') ? 'page' : undefined}
                                >
                                    <Icon name="receipt" /> Laporan pembelian
                                </Link>
                                <Link
                                    href="/reports/financial"
                                    className={navClass('/reports/financial')}
                                    aria-current={isActive('/reports/financial') ? 'page' : undefined}
                                >
                                    <Icon name="chart" /> Arus kas tercatat
                                </Link>
                            </div>
                        )}
                        {auth.permissions.includes('outlets.view') && (
                            <div>
                                <p className="px-3 pb-2 text-[11px] font-semibold uppercase tracking-[0.12em] text-[var(--pos-muted)]">
                                    Jaringan toko
                                </p>
                                <Link
                                    href="/outlets"
                                    className={navClass('/outlets')}
                                    aria-current={isActive('/outlets') ? 'page' : undefined}
                                >
                                    <Icon name="layers" /> Outlet
                                </Link>
                            </div>
                        )}
                        {(auth.permissions.includes('users.view') || auth.permissions.includes('roles.manage')) && (
                            <div>
                                <p className="px-3 pb-2 text-[11px] font-semibold uppercase tracking-[0.12em] text-[var(--pos-muted)]">
                                    Administrasi
                                </p>
                                <Link
                                    href="/users"
                                    className={navClass('/users')}
                                    aria-current={isActive('/users') ? 'page' : undefined}
                                >
                                    <Icon name="users" /> Pengguna
                                </Link>
                                {auth.permissions.includes('roles.manage') && (
                                    <Link
                                        href="/roles"
                                        className={navClass('/roles')}
                                        aria-current={isActive('/roles') ? 'page' : undefined}
                                    >
                                        <Icon name="clipboard" /> Role dan izin
                                    </Link>
                                )}
                                {auth.permissions.includes('settings.manage') && (
                                    <Link
                                        href="/settings"
                                        className={navClass('/settings')}
                                        aria-current={isActive('/settings') ? 'page' : undefined}
                                    >
                                        <Icon name="clipboard" /> Pengaturan bisnis
                                    </Link>
                                )}
                            </div>
                        )}
                        <div>
                            <p className="px-3 pb-2 text-[11px] font-semibold uppercase tracking-[0.12em] text-[var(--pos-muted)]">
                                Akun
                            </p>
                            <Link
                                href="/profile"
                                className={navClass('/profile')}
                                aria-current={isActive('/profile') ? 'page' : undefined}
                            >
                                Profil dan keamanan
                            </Link>
                            <form
                                action="/logout"
                                method="post"
                                onSubmit={(event) => {
                                    event.preventDefault();
                                    router.post('/logout');
                                }}
                            >
                                <button
                                    type="submit"
                                    className="flex w-full items-center gap-3 rounded-lg px-3 py-2.5 text-left text-sm text-[var(--pos-secondary)] transition hover:bg-[var(--pos-raised)] focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-[var(--pos-primary)]"
                                >
                                    <Icon name="logout" /> Keluar
                                </button>
                            </form>
                        </div>
                    </nav>
                    <div className="border-t border-[var(--pos-border)] p-4">
                        <p className="truncate text-sm font-semibold">{auth.user?.name}</p>
                        <p className="truncate text-xs text-[var(--pos-muted)]">{auth.user?.email}</p>
                    </div>
                </aside>
            )}

            <div className={fullscreen ? 'h-full' : 'lg:pl-64'}>
                {!fullscreen && (
                    <>
                        <header className="sticky top-0 z-10 flex min-h-[72px] items-center justify-between gap-4 border-b border-[var(--pos-border)] bg-[var(--pos-page)]/95 px-5 backdrop-blur-sm sm:px-8">
                            <div>
                                <p className="text-xs text-[var(--pos-muted)]">Ritel POS / Ringkasan</p>
                                <h1 className="text-lg font-semibold tracking-[-0.02em]">{title}</h1>
                            </div>
                            {auth.outlets.length > 0 && (
                                <label className="flex items-center gap-2 text-sm">
                                    <span className="hidden text-[var(--pos-muted)] sm:inline">Outlet</span>
                                    <select
                                        aria-label="Pilih outlet"
                                        value={activeOutlet?.id ?? ''}
                                        onChange={(event) =>
                                            router.post('/outlet', { outlet_id: Number(event.target.value) })
                                        }
                                        className="min-h-11 max-w-44 rounded-lg border border-[var(--pos-border)] bg-[var(--pos-surface)] px-3 py-2 text-sm focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-[var(--pos-primary)]"
                                    >
                                        {auth.outlets.map((outlet) => (
                                            <option key={outlet.id} value={outlet.id}>
                                                {outlet.name}
                                            </option>
                                        ))}
                                    </select>
                                </label>
                            )}
                        </header>
                        <nav
                            aria-label="Navigasi ringkas"
                            className="flex gap-1 overflow-x-auto border-b border-[var(--pos-border)] bg-[var(--pos-surface)] px-4 py-2 lg:hidden"
                        >
                            <Link
                                href="/"
                                aria-current={isActive('/') ? 'page' : undefined}
                                className={mobileNavClass('/')}
                            >
                                Dashboard
                            </Link>
                            {auth.permissions.includes('pos.sell') && (
                                <Link
                                    href="/pos"
                                    aria-current={isActive('/pos') ? 'page' : undefined}
                                    className={mobileNavClass('/pos')}
                                >
                                    POS
                                </Link>
                            )}
                            {auth.permissions.includes('promotions.manage') && (
                                <Link
                                    href="/promotions"
                                    aria-current={isActive('/promotions') ? 'page' : undefined}
                                    className={mobileNavClass('/promotions')}
                                >
                                    Promosi
                                </Link>
                            )}
                            {(auth.permissions.includes('products.view') ||
                                auth.permissions.includes('products.manage')) && (
                                <Link
                                    href="/products"
                                    aria-current={isActive('/products') ? 'page' : undefined}
                                    className={mobileNavClass('/products')}
                                >
                                    Produk
                                </Link>
                            )}
                            {auth.permissions.includes('products.view') && (
                                <Link
                                    href="/categories"
                                    aria-current={isActive('/categories') ? 'page' : undefined}
                                    className={mobileNavClass('/categories')}
                                >
                                    Kategori
                                </Link>
                            )}
                            {auth.permissions.includes('products.view') && (
                                <Link
                                    href="/catalog/attributes"
                                    aria-current={isActive('/catalog/attributes') ? 'page' : undefined}
                                    className={mobileNavClass('/catalog/attributes')}
                                >
                                    Merek & satuan
                                </Link>
                            )}
                            {auth.permissions.includes('inventory.view') && (
                                <Link
                                    href="/inventory"
                                    aria-current={isActive('/inventory') ? 'page' : undefined}
                                    className={mobileNavClass('/inventory')}
                                >
                                    Stok
                                </Link>
                            )}
                            {auth.permissions.includes('purchasing.view') && (
                                <Link
                                    href="/purchases"
                                    aria-current={isActive('/purchases') ? 'page' : undefined}
                                    className={mobileNavClass('/purchases')}
                                >
                                    Pembelian
                                </Link>
                            )}
                            {auth.permissions.includes('sales.view') && (
                                <Link
                                    href="/sales"
                                    aria-current={isActive('/sales') ? 'page' : undefined}
                                    className={mobileNavClass('/sales')}
                                >
                                    Transaksi
                                </Link>
                            )}
                            {auth.permissions.includes('customers.view') && (
                                <Link
                                    href="/customers"
                                    aria-current={isActive('/customers') ? 'page' : undefined}
                                    className={mobileNavClass('/customers')}
                                >
                                    Pelanggan
                                </Link>
                            )}
                            {auth.permissions.includes('shifts.manage') && (
                                <Link
                                    href="/shifts"
                                    aria-current={isActive('/shifts') ? 'page' : undefined}
                                    className={mobileNavClass('/shifts')}
                                >
                                    Shift
                                </Link>
                            )}
                            {auth.permissions.includes('cash.manage') && (
                                <Link
                                    href="/cash-registers"
                                    aria-current={isActive('/cash-registers') ? 'page' : undefined}
                                    className={mobileNavClass('/cash-registers')}
                                >
                                    Register
                                </Link>
                            )}
                            {auth.permissions.includes('expenses.view') && (
                                <Link
                                    href="/expenses"
                                    aria-current={isActive('/expenses') ? 'page' : undefined}
                                    className={mobileNavClass('/expenses')}
                                >
                                    Pengeluaran
                                </Link>
                            )}
                            {auth.permissions.includes('reports.view') && (
                                <>
                                    <Link
                                        href="/reports/sales"
                                        aria-current={isActive('/reports/sales') ? 'page' : undefined}
                                        className={mobileNavClass('/reports/sales')}
                                    >
                                        Laporan
                                    </Link>
                                    <Link
                                        href="/reports/inventory"
                                        aria-current={isActive('/reports/inventory') ? 'page' : undefined}
                                        className={mobileNavClass('/reports/inventory')}
                                    >
                                        Valuasi stok
                                    </Link>
                                    <Link
                                        href="/reports/purchases"
                                        aria-current={isActive('/reports/purchases') ? 'page' : undefined}
                                        className={mobileNavClass('/reports/purchases')}
                                    >
                                        Pembelian
                                    </Link>
                                    <Link
                                        href="/reports/financial"
                                        aria-current={isActive('/reports/financial') ? 'page' : undefined}
                                        className={mobileNavClass('/reports/financial')}
                                    >
                                        Arus kas
                                    </Link>
                                </>
                            )}
                            {auth.permissions.includes('outlets.view') && (
                                <Link
                                    href="/outlets"
                                    aria-current={isActive('/outlets') ? 'page' : undefined}
                                    className={mobileNavClass('/outlets')}
                                >
                                    Outlet
                                </Link>
                            )}
                            {auth.permissions.includes('users.view') && (
                                <Link
                                    href="/users"
                                    aria-current={isActive('/users') ? 'page' : undefined}
                                    className={mobileNavClass('/users')}
                                >
                                    Pengguna
                                </Link>
                            )}
                            {auth.permissions.includes('settings.manage') && (
                                <Link
                                    href="/settings"
                                    aria-current={isActive('/settings') ? 'page' : undefined}
                                    className={mobileNavClass('/settings')}
                                >
                                    Pengaturan
                                </Link>
                            )}
                            {auth.permissions.includes('roles.manage') && (
                                <Link
                                    href="/roles"
                                    aria-current={isActive('/roles') ? 'page' : undefined}
                                    className={mobileNavClass('/roles')}
                                >
                                    Role dan izin
                                </Link>
                            )}
                            <Link
                                href="/profile"
                                aria-current={isActive('/profile') ? 'page' : undefined}
                                className={mobileNavClass('/profile')}
                            >
                                Profil
                            </Link>
                            <form
                                action="/logout"
                                method="post"
                                onSubmit={(event) => {
                                    event.preventDefault();
                                    router.post('/logout');
                                }}
                                className="shrink-0"
                            >
                                <button
                                    type="submit"
                                    className="min-h-11 rounded-md px-3 py-2 text-sm font-semibold text-[var(--pos-secondary)] hover:bg-[var(--pos-raised)]"
                                >
                                    Keluar
                                </button>
                            </form>
                        </nav>
                    </>
                )}
                <main
                    className={
                        fullscreen
                            ? 'h-full overflow-y-auto px-4 py-4 sm:px-6'
                            : 'mx-auto w-full max-w-[1440px] px-5 py-7 sm:px-8'
                    }
                >
                    {children}
                </main>
            </div>
        </div>
    );
}

function Icon({
    name,
}: {
    name: 'chart' | 'logout' | 'box' | 'clock' | 'cart' | 'receipt' | 'layers' | 'clipboard' | 'users';
}) {
    const paths = {
        chart: (
            <>
                <path d="M4 19V5" />
                <path d="M4 19h16" />
                <path d="m7 14 3-3 3 2 5-6" />
            </>
        ),
        logout: (
            <>
                <path d="M10 17l5-5-5-5" />
                <path d="M15 12H3" />
                <path d="M12 3h6a2 2 0 0 1 2 2v14a2 2 0 0 1-2 2h-6" />
            </>
        ),
        box: (
            <>
                <path d="m12 3 8 4.5v9L12 21l-8-4.5v-9L12 3Z" />
                <path d="m4.5 7.8 7.5 4.3 7.5-4.3" />
                <path d="M12 12v9" />
            </>
        ),
        clock: (
            <>
                <circle cx="12" cy="12" r="9" />
                <path d="M12 7v5l3 2" />
            </>
        ),
        cart: (
            <>
                <circle cx="9" cy="20" r="1" />
                <circle cx="18" cy="20" r="1" />
                <path d="M3 4h2l2.5 11.5a2 2 0 0 0 2 1.5h8a2 2 0 0 0 2-1.6L21 9H6" />
            </>
        ),
        receipt: (
            <>
                <path d="M6 3h12v18l-3-2-3 2-3-2-3 2V3Z" />
                <path d="M9 8h6M9 12h6M9 16h3" />
            </>
        ),
        layers: (
            <>
                <path d="m12 3 9 5-9 5-9-5 9-5Z" />
                <path d="m3 12 9 5 9-5" />
                <path d="m3 16 9 5 9-5" />
            </>
        ),
        clipboard: (
            <>
                <rect x="5" y="4" width="14" height="17" rx="2" />
                <path d="M9 4.5h6V7H9zM9 12h6M9 16h6" />
            </>
        ),
        users: (
            <>
                <path d="M16 21v-2a4 4 0 0 0-4-4H8a4 4 0 0 0-4 4v2" />
                <circle cx="10" cy="7" r="4" />
                <path d="M20 21v-2a4 4 0 0 0-3-3.87M16 3.13a4 4 0 0 1 0 7.75" />
            </>
        ),
    };
    return (
        <svg
            aria-hidden="true"
            viewBox="0 0 24 24"
            fill="none"
            stroke="currentColor"
            strokeWidth="1.7"
            strokeLinecap="round"
            strokeLinejoin="round"
            className="size-[18px]"
        >
            {paths[name]}
        </svg>
    );
}
