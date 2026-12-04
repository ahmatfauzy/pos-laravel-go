import { Head, Link, useForm, usePage } from '@inertiajs/react';
import type { FormEvent } from 'react';

type Props = { errors: Record<string, string> };

export default function ForgotPassword() {
    const { flash, props } = usePage<Props>();
    const { errors } = props;
    const status = typeof flash.status === 'string' ? flash.status : null;
    const form = useForm({ email: '' });

    function submit(event: FormEvent<HTMLFormElement>) {
        event.preventDefault();
        form.post('/forgot-password');
    }

    return (
        <>
            <Head title="Reset kata sandi" />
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
                            Pulihkan akses akun Anda.
                        </h1>
                        <p className="mt-5 max-w-md text-lg leading-7 text-[var(--pos-secondary)]">
                            Kami akan mengirim tautan pemulihan jika email tersebut terdaftar.
                        </p>
                    </div>
                    <p className="text-sm text-[var(--pos-secondary)]">Akses khusus untuk tim bisnis Anda.</p>
                </section>
                <section className="flex items-center justify-center px-5 py-12 sm:px-10">
                    <div className="w-full max-w-[420px]">
                        <Link href="/login" className="text-sm font-semibold text-[var(--pos-primary)] hover:underline">
                            ← Kembali ke masuk
                        </Link>
                        <h2 className="mt-8 text-2xl font-semibold tracking-[-0.025em]">Lupa kata sandi?</h2>
                        <p className="mt-2 text-sm leading-6 text-[var(--pos-secondary)]">
                            Masukkan email akun. Jika cocok, kami kirim tautan reset yang berlaku terbatas.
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
                                    required
                                    value={form.data.email}
                                    onChange={(event) => form.setData('email', event.target.value)}
                                    className="pos-input"
                                    aria-invalid={Boolean(errors.email || form.errors.email)}
                                />
                                {(errors.email || form.errors.email) && (
                                    <p role="alert" className="mt-1.5 text-sm text-red-700">
                                        {errors.email || form.errors.email}
                                    </p>
                                )}
                            </div>
                            <button
                                type="submit"
                                disabled={form.processing}
                                className="pos-button w-full disabled:cursor-wait disabled:opacity-60"
                            >
                                {form.processing ? 'Mengirim…' : 'Kirim tautan reset'}
                            </button>
                        </form>
                    </div>
                </section>
            </main>
        </>
    );
}
