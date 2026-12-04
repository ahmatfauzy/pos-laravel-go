import { Head, Link, useForm } from '@inertiajs/react';
import type { FormEvent } from 'react';

export default function ResetExpired({ email }: { email: string }) {
    const form = useForm({ email });

    function submit(event: FormEvent<HTMLFormElement>) {
        event.preventDefault();
        form.post('/forgot-password');
    }

    return (
        <>
            <Head title="Tautan reset kedaluwarsa" />
            <main className="flex min-h-screen items-center justify-center bg-[var(--pos-page)] px-5 py-12">
                <section className="w-full max-w-[440px] rounded-xl border border-[var(--pos-border)] bg-[var(--pos-surface)] p-6 sm:p-8">
                    <h1 className="text-2xl font-semibold tracking-[-0.025em]">Tautan reset tidak berlaku</h1>
                    <p className="mt-2 text-sm leading-6 text-[var(--pos-secondary)]">
                        Tautan sudah kedaluwarsa atau telah digunakan. Minta tautan baru untuk melanjutkan.
                    </p>
                    <form onSubmit={submit} className="mt-6 space-y-4">
                        <label className="block text-sm font-semibold">
                            Email akun
                            <input
                                type="email"
                                autoComplete="username"
                                required
                                value={form.data.email}
                                onChange={(event) => form.setData('email', event.target.value)}
                                className="pos-input mt-1.5"
                            />
                        </label>
                        {form.errors.email && (
                            <p role="alert" className="text-sm text-red-700">
                                {form.errors.email}
                            </p>
                        )}
                        <button disabled={form.processing} className="pos-button w-full">
                            {form.processing ? 'Mengirim…' : 'Kirim tautan baru'}
                        </button>
                    </form>
                    <Link
                        href="/login"
                        className="mt-5 block text-center text-sm font-semibold text-[var(--pos-primary)] hover:underline"
                    >
                        Kembali ke masuk
                    </Link>
                </section>
            </main>
        </>
    );
}
