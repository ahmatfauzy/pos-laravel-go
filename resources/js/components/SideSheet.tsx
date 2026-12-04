import type { KeyboardEvent, ReactNode } from 'react';
import { useEffect, useId, useRef } from 'react';

type Props = {
    open: boolean;
    title: string;
    description?: string;
    onClose: () => void;
    children: ReactNode;
};

export default function SideSheet({ open, title, description, onClose, children }: Props) {
    const dialog = useRef<HTMLDialogElement>(null);
    const titleID = useId();
    const descriptionID = useId();

    function keepFocusInside(event: KeyboardEvent<HTMLDialogElement>) {
        if (event.key !== 'Tab') return;

        const element = event.currentTarget;
        const focusable = Array.from(
            element.querySelectorAll<HTMLElement>(
                'a[href], button:not([disabled]), input:not([disabled]):not([type="hidden"]), select:not([disabled]), textarea:not([disabled]), [contenteditable="true"], [tabindex]:not([tabindex="-1"])',
            ),
        ).filter(
            (candidate) => candidate.getClientRects().length > 0 && candidate.getAttribute('aria-hidden') !== 'true',
        );

        if (focusable.length === 0) {
            event.preventDefault();
            element.focus();
            return;
        }

        const first = focusable[0];
        const last = focusable[focusable.length - 1];
        const active = document.activeElement;

        if (event.shiftKey && (active === first || !element.contains(active))) {
            event.preventDefault();
            last.focus();
        } else if (!event.shiftKey && (active === last || !element.contains(active))) {
            event.preventDefault();
            first.focus();
        }
    }

    useEffect(() => {
        const element = dialog.current;
        if (!element) return;
        if (open && !element.open) element.showModal();
        if (!open && element.open) element.close();
    }, [open]);

    return (
        <dialog
            ref={dialog}
            aria-labelledby={titleID}
            aria-describedby={description ? descriptionID : undefined}
            tabIndex={-1}
            onKeyDown={keepFocusInside}
            onCancel={(event) => {
                event.preventDefault();
                onClose();
            }}
            onClick={(event) => {
                if (event.target === dialog.current) onClose();
            }}
            className="fixed right-0 top-0 m-0 ml-auto h-dvh max-h-dvh w-full max-w-[min(36rem,100vw)] translate-x-0 border-0 border-l border-[var(--pos-border)] bg-transparent p-0 text-[var(--pos-ink)] shadow-[-16px_0_48px_rgba(28,25,23,0.14)] backdrop:bg-[rgba(28,25,23,0.38)] backdrop:backdrop-blur-[2px] open:animate-[sheet-enter_180ms_cubic-bezier(0.16,1,0.3,1)]"
        >
            <div className="flex h-full min-h-0 flex-col bg-[var(--pos-surface)]">
                <header className="flex items-start justify-between gap-5 border-b border-[var(--pos-border)] px-6 py-5">
                    <div>
                        <h2 id={titleID} className="font-display text-xl font-semibold tracking-[-0.02em]">
                            {title}
                        </h2>
                        {description && (
                            <p
                                id={descriptionID}
                                className="mt-1 max-w-[65ch] text-sm leading-5 text-[var(--pos-secondary)]"
                            >
                                {description}
                            </p>
                        )}
                    </div>
                    <button
                        type="button"
                        onClick={onClose}
                        aria-label="Tutup panel"
                        className="inline-flex size-11 shrink-0 items-center justify-center rounded-lg border border-[var(--pos-border)] text-lg leading-none hover:bg-[var(--pos-raised)] focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-[var(--pos-primary)]"
                    >
                        <svg
                            aria-hidden="true"
                            viewBox="0 0 20 20"
                            fill="none"
                            className="size-4 stroke-current"
                            strokeWidth="1.8"
                        >
                            <path d="m5 5 10 10M15 5 5 15" strokeLinecap="round" />
                        </svg>
                    </button>
                </header>
                <div className="min-h-0 flex-1 overflow-y-auto px-6 py-5">{children}</div>
            </div>
        </dialog>
    );
}
