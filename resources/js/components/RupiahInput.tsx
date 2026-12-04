import type { InputHTMLAttributes } from 'react';
import { useEffect, useRef, useState } from 'react';

type Props = Omit<InputHTMLAttributes<HTMLInputElement>, 'type' | 'value' | 'onChange'> & {
    value: number | '';
    onValueChange: (value: number) => void;
    emptyWhenZero?: boolean;
};

const formatter = new Intl.NumberFormat('id-ID', { maximumFractionDigits: 0 });

function format(value: number | '', emptyWhenZero = false) {
    return typeof value === 'number' && (!emptyWhenZero || value > 0) ? formatter.format(Math.trunc(value)) : '';
}

export default function RupiahInput({ value, onValueChange, emptyWhenZero = false, ...props }: Props) {
    const [display, setDisplay] = useState(() => format(value, emptyWhenZero));
    const inputRef = useRef<HTMLInputElement>(null);
    const focused = useRef(false);

    useEffect(() => {
        if (!focused.current) setDisplay(format(value, emptyWhenZero));
    }, [value, emptyWhenZero]);

    function update(next: string, caret: number) {
        const digitsBeforeCaret = next.slice(0, caret).replace(/\D/g, '').length;
        const digits = next.replace(/\D/g, '');
        const numeric = digits ? Number(digits) : 0;
        const formatted = digits ? formatter.format(numeric) : '';

        setDisplay(formatted);
        onValueChange(numeric);

        requestAnimationFrame(() => {
            const input = inputRef.current;
            if (!input) return;
            let position = 0;
            let counted = 0;
            while (position < formatted.length && counted < digitsBeforeCaret) {
                if (/\d/.test(formatted[position])) counted++;
                position++;
            }
            input.setSelectionRange(position, position);
        });
    }

    return (
        <input
            {...props}
            ref={inputRef}
            type="text"
            inputMode="numeric"
            value={display}
            onFocus={() => {
                focused.current = true;
            }}
            onBlur={(event) => {
                focused.current = false;
                setDisplay(format(value, emptyWhenZero));
                props.onBlur?.(event);
            }}
            onChange={(event) => update(event.target.value, event.target.selectionStart ?? event.target.value.length)}
            autoComplete="off"
        />
    );
}
