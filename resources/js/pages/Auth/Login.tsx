import { Head, Link, useForm, usePage } from '@inertiajs/react';
import type { FormEvent } from 'react';

type Props = { errors: Record<string, string> };

export default function Login() {
    const { flash, props } = usePage<Props>();
    const { errors } = props;
    const status = typeof flash.status === 'string' ? flash.status : null;
    const form = useForm({ email: '', password: '', remember: false });

    function submit(event: FormEvent<HTMLFormElement>) {
        event.preventDefault();
        form.post('/login', { onFinish: () => form.reset('password') });
    }

    return (
        <>
            <Head title="Masuk" />
            <main className="grid min-h-screen bg-[var(--pos-page)] lg:grid-cols-[minmax(0,1fr)_minmax(420px,0.8fr)]">
                <section className="hidden flex-col justify-between bg-[var(--pos-primary-soft)] p-12 lg:flex xl:p-16">
                    <div className="flex items-center gap-3">
                        <div className="grid size-10 place-items-center rounded-lg bg-[var(--pos-primary)] font-semibold text-[var(--pos-surface)]">
                            R
                        </div>
                        <span className="font-semibold">Ritel POS</span>
                    </div>
                    <div className="max-w-xl pb-12">
                        <h1 className="font-display text-5xl font-semibold leading-[1.08] tracking-[-0.03em]">
                            Operasional toko, lebih tertata.
                        </h1>
                        <p className="mt-5 max-w-md text-lg leading-7 text-[var(--pos-secondary)]">
                            Kelola penjualan dan persediaan dalam satu alur kerja yang jelas.
                        </p>
                    </div>
                    <p className="text-sm text-[var(--pos-secondary)]">Akses khusus untuk tim bisnis Anda.</p>
                </section>
                <section className="flex items-center justify-center px-5 py-12 sm:px-10">
                    <div className="w-full max-w-[420px]">
                        <div className="mb-10 lg:hidden">
                            <div className="grid size-10 place-items-center rounded-lg bg-[var(--pos-primary)] font-semibold text-[var(--pos-surface)]">
                                R
                            </div>
                        </div>
                        <h2 className="text-2xl font-semibold tracking-[-0.025em]">Masuk ke akun</h2>
                        <p className="mt-2 text-sm text-[var(--pos-secondary)]">
                            Gunakan email dan kata sandi akun bisnis Anda.
                        </p>
                        {status && (
                            <p
                                role="status"
                                className="mt-5 rounded-lg border border-green-200 bg-green-50 px-4 py-3 text-sm text-green-800"
                            >
                                {status}
                            </p>
                        )}
                        <form onSubmit={submit} className="mt-8 space-y-5" noValidate>
                            <div>
                                <label htmlFor="email" className="mb-2 block text-sm font-semibold">
                                    Email
                                </label>
                                <input
                                    id="email"
                                    type="email"
                                    autoComplete="username"
                                    autoFocus
                                    value={form.data.email}
                                    onChange={(event) => form.setData('email', event.target.value)}
                                    aria-invalid={Boolean(errors.email || form.errors.email)}
                                    aria-describedby={errors.email || form.errors.email ? 'email-error' : undefined}
                                    className="pos-input"
                                />
                                {(errors.email || form.errors.email) && (
                                    <p id="email-error" className="mt-1.5 text-sm text-red-700">
                                        {errors.email || form.errors.email}
                                    </p>
                                )}
                            </div>
                            <div>
                                <label htmlFor="password" className="mb-2 block text-sm font-semibold">
                                    Kata sandi
                                </label>
                                <input
                                    id="password"
                                    type="password"
                                    autoComplete="current-password"
                                    value={form.data.password}
                                    onChange={(event) => form.setData('password', event.target.value)}
                                    aria-invalid={Boolean(errors.password || form.errors.password)}
                                    aria-describedby={
                                        errors.password || form.errors.password ? 'password-error' : undefined
                                    }
                                    className="pos-input"
                                />
                                {(errors.password || form.errors.password) && (
                                    <p id="password-error" className="mt-1.5 text-sm text-red-700">
                                        {errors.password || form.errors.password}
                                    </p>
                                )}
                            </div>
                            <label className="flex min-h-11 items-center gap-2.5 text-sm text-[var(--pos-secondary)]">
                                <input
                                    type="checkbox"
                                    checked={form.data.remember}
                                    onChange={(event) => form.setData('remember', event.target.checked)}
                                    className="size-4 accent-[var(--pos-primary)]"
                                />
                                Ingat saya di perangkat ini
                            </label>
                            <div className="text-right">
                                <Link
                                    href="/forgot-password"
                                    className="inline-flex min-h-11 items-center text-sm font-semibold text-[var(--pos-primary)] hover:underline"
                                >
                                    Lupa kata sandi?
                                </Link>
                            </div>
                            <button
                                type="submit"
                                disabled={form.processing}
                                className="pos-button w-full disabled:cursor-wait disabled:opacity-60"
                            >
                                {form.processing ? 'Memeriksa…' : 'Masuk'}
                            </button>
                            <p
                                role="status"
                                aria-live="polite"
                                className="min-h-5 text-center text-sm text-[var(--pos-secondary)]"
                            >
                                {form.processing ? 'Mengamankan sesi Anda.' : ''}
                            </p>
                        </form>
                    </div>
                </section>
            </main>
        </>
    );
}
