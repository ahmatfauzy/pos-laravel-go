import { Head } from '@inertiajs/react';
import { useMemo, useState } from 'react';
import AppLayout from '../../layouts/AppLayout';

type Product = {
    name: string;
    sku: string;
    barcode: string | null;
    selling_price: number;
    variant_label: string | null;
};

const money = new Intl.NumberFormat('id-ID', { style: 'currency', currency: 'IDR', maximumFractionDigits: 0 });
const supportedBarcode = /^[A-Z0-9 .$/+%-]+$/;
const code39: Record<string, string> = {
    '0': 'nnwwnwnnn',
    '1': 'wnnwnnnnw',
    '2': 'nnwwnnnnw',
    '3': 'wnwwnnnnn',
    '4': 'nnnwwnnnw',
    '5': 'wnnwwnnnn',
    '6': 'nnwwwnnnn',
    '7': 'nnnwnnwnw',
    '8': 'wnnwnnwnn',
    '9': 'nnwwnnwnn',
    A: 'wnnnnwnnw',
    B: 'nnwnnwnnw',
    C: 'wnwnnwnnn',
    D: 'nnnnwwnnw',
    E: 'wnnnwwnnn',
    F: 'nnwnwwnnn',
    G: 'nnnnnwwnw',
    H: 'wnnnnwwnn',
    I: 'nnwnnwwnn',
    J: 'nnnnwwwnn',
    K: 'wnnnnnnww',
    L: 'nnwnnnnww',
    M: 'wnwnnnnwn',
    N: 'nnnnwnnww',
    O: 'wnnnwnnwn',
    P: 'nnwnwnnwn',
    Q: 'nnnnnnwww',
    R: 'wnnnnnwwn',
    S: 'nnwnnnwwn',
    T: 'nnnnwnwwn',
    U: 'wwnnnnnnw',
    V: 'nwwnnnnnw',
    W: 'wwwnnnnnn',
    X: 'nwnnwnnnw',
    Y: 'wwnnwnnnn',
    Z: 'nwwnwnnnn',
    '-': 'nwnnnnwnw',
    '.': 'wwnnnnwnn',
    ' ': 'nwwnnnwnn',
    $: 'nwnwnwnnn',
    '/': 'nwnwnnnwn',
    '+': 'nwnnnwnwn',
    '%': 'nnnwnwnwn',
    '*': 'nwnnwnwnn',
};

export default function ProductLabel({ product }: { product: Product }) {
    const [width, setWidth] = useState<58 | 80>(58);
    const barcodeValue = useMemo(() => {
        const values = [product.barcode, product.sku]
            .filter((value): value is string => Boolean(value))
            .map((value) => value.toUpperCase());
        return values.find((value) => supportedBarcode.test(value)) ?? '';
    }, [product.barcode, product.sku]);

    return (
        <AppLayout title="Label produk">
            <Head title={`Label · ${product.name}`} />
            <style>{`@page { size: ${width}mm 48mm; margin: 0; } @media print { body * { visibility: hidden !important; } #product-label-print, #product-label-print * { visibility: visible !important; } #product-label-print { position: absolute; left: 0; top: 0; margin: 0; } }`}</style>
            <div className="mb-5 flex flex-wrap items-end justify-between gap-4 print:hidden">
                <div>
                    <h2 className="font-display text-2xl font-semibold">Cetak label produk</h2>
                    <p className="mt-1 text-sm text-[var(--pos-secondary)]">
                        Pilih lebar kertas, lalu cetak atau simpan sebagai PDF.
                    </p>
                </div>
                <div className="flex gap-2">
                    <label className="sr-only" htmlFor="label-width">
                        Lebar kertas label
                    </label>
                    <select
                        id="label-width"
                        className="pos-input min-h-10"
                        value={width}
                        onChange={(event) => setWidth(Number(event.target.value) as 58 | 80)}
                    >
                        <option value={58}>58 mm</option>
                        <option value={80}>80 mm</option>
                    </select>
                    <button type="button" className="pos-button" onClick={() => window.print()}>
                        Cetak label
                    </button>
                </div>
            </div>
            <div className="rounded-xl border border-[var(--pos-border)] bg-[var(--pos-surface)] p-6 print:border-0 print:p-0">
                <article
                    id="product-label-print"
                    className="mx-auto grid content-center gap-1.5 text-center text-black"
                    style={{ width: `${width - 8}mm`, minHeight: '42mm' }}
                >
                    <h1 className="line-clamp-2 text-sm font-semibold leading-tight">
                        {product.name}
                        {product.variant_label ? ` · ${product.variant_label}` : ''}
                    </h1>
                    <strong className="text-lg tabular-nums">{money.format(product.selling_price)}</strong>
                    {barcodeValue ? (
                        <Code39 value={barcodeValue} />
                    ) : (
                        <p className="text-xs">SKU ini memakai karakter yang tidak didukung format Code 39.</p>
                    )}
                    <p className="font-mono text-[10px] tracking-wide">{product.barcode || product.sku}</p>
                </article>
            </div>
        </AppLayout>
    );
}

function Code39({ value }: { value: string }) {
    const elements: { x: number; width: number }[] = [];
    let x = 0;
    for (const character of `*${value}*`) {
        const pattern = code39[character];
        if (!pattern) return <p className="text-xs">Barcode tidak valid untuk format Code 39.</p>;
        for (let index = 0; index < pattern.length; index++) {
            const barWidth = pattern[index] === 'w' ? 3 : 1;
            if (index % 2 === 0) elements.push({ x, width: barWidth });
            x += barWidth;
        }
        x += 1;
    }
    return (
        <svg
            role="img"
            aria-label={`Barcode Code 39 ${value}`}
            viewBox={`0 0 ${x} 44`}
            preserveAspectRatio="none"
            className="h-11 w-full"
        >
            {elements.map((bar, index) => (
                <rect key={index} x={bar.x} y="0" width={bar.width} height="44" fill="currentColor" />
            ))}
        </svg>
    );
}
