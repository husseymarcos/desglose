import { Children, isValidElement, useEffect, useRef, useState, type OptionHTMLAttributes } from 'react';
import type { InputHTMLAttributes, SelectHTMLAttributes } from 'react';

const button =
    'inline-flex min-h-control items-center justify-center rounded-action px-6 font-medium focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brand disabled:cursor-not-allowed disabled:opacity-50';

export const primaryButton = `${button} btn-primary`;

export const secondaryButton = `${button} btn-secondary`;

export const dangerButton = `${button} btn-danger`;

export const menuButton =
    'inline-flex min-h-11 items-center justify-center rounded-action px-5 font-medium btn-menu focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brand';

export const textLink =
    'font-medium btn-link focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brand';

interface FieldProps extends InputHTMLAttributes<HTMLInputElement> {
    name: string;
    label: string;
    hint?: string;
    error?: string;
}

export function Status({ children }: { children?: string | null }) {
    if (!children) {
        return null;
    }
    return (
        <p role="status" className="rounded-lg border border-muted/30 bg-white px-4 py-3 text-sm">
            {children}
        </p>
    );
}

export function Field({ name, label, hint, error, ...input }: FieldProps) {
    const [revealed, setRevealed] = useState(false);
    const describedBy = [hint && `${name}-hint`, error && `${name}-error`].filter(Boolean).join(' ');

    return (
        <div>
            <label htmlFor={name} className="line-label">
                {label}
            </label>
            <div className="flex items-center">
                <input
                    {...input}
                    type={input.type === 'password' && revealed ? 'text' : input.type}
                    id={name}
                    name={name}
                    aria-invalid={error ? true : undefined}
                    aria-describedby={describedBy || undefined}
                    className="line-control"
                />
                {input.type === 'password' && (
                    <button
                        type="button"
                        className="eye-button"
                        aria-label={revealed ? 'Ocultar contraseña' : 'Ver contraseña'}
                        aria-pressed={revealed}
                        onClick={() => setRevealed(!revealed)}
                    >
                        <svg
                            width="23"
                            height="23"
                            viewBox="0 0 24 24"
                            fill="none"
                            stroke="currentColor"
                            strokeWidth="1.7"
                            strokeLinecap="round"
                            aria-hidden="true"
                        >
                            {revealed ? (
                                <>
                                    <path d="M2 12Q12 -2 22 12Q12 26 2 12Z" />
                                    <circle cx="12" cy="12" r="3" />
                                </>
                            ) : (
                                <path d="M3 10Q12 21 21 10M5.5 13l-2 2.5M12 15.5V19M18.5 13l2 2.5" />
                            )}
                        </svg>
                    </button>
                )}
            </div>
            {hint && (
                <p id={`${name}-hint`} className="mt-1.5 text-sm text-muted">
                    {hint}
                </p>
            )}
            {error && (
                <p id={`${name}-error`} className="mt-1.5 text-sm text-danger">
                    {error}
                </p>
            )}
        </div>
    );
}

interface SelectProps extends SelectHTMLAttributes<HTMLSelectElement> {
    compact?: boolean;
    name: string;
    label: string;
    hint?: string;
    error?: string;
}

export function Select({ name, label, hint, error, children, compact, ...select }: SelectProps) {
    const describedBy = [hint && name + '-hint', error && name + '-error'].filter(Boolean).join(' ');
    const options = Children.toArray(children)
        .filter(isValidElement<OptionHTMLAttributes<HTMLOptionElement>>)
        .map(({ props }) => {
            const text = Children.toArray(props.children)
                .filter((c) => typeof c === 'string' || typeof c === 'number')
                .join('');
            return { text, value: String(props.value ?? text), disabled: props.disabled };
        });
    const ref = useRef<HTMLSelectElement>(null);
    const trigger = useRef<HTMLButtonElement>(null);
    const [local, setLocal] = useState(String(select.defaultValue ?? options[0]?.value ?? ''));
    const selected = String(select.value ?? local);
    const [active, setActive] = useState<number | null>(null);
    const open = active !== null;
    const index = Math.max(
        0,
        options.findIndex((o) => o.value === selected),
    );
    function choose(i: number) {
        const el = ref.current;
        if (!el || !options[i] || options[i].disabled) return;
        el.value = options[i].value;
        setLocal(el.value);
        el.dispatchEvent(new Event('change', { bubbles: true }));
        setActive(null);
        trigger.current?.focus();
    }
    useEffect(() => {
        if (active !== null) document.getElementById(name + '-item-' + active)?.scrollIntoView({ block: 'nearest' });
    }, [active, name]);
    return (
        <div
            className="relative min-w-0"
            onBlur={(e) => {
                if (!e.currentTarget.contains(e.relatedTarget)) setActive(null);
            }}
        >
            <label className={compact ? 'sr-only' : 'line-label'} htmlFor={name}>
                {label}
            </label>
            <select hidden ref={ref} name={name} {...select}>
                {children}
            </select>
            <button
                ref={trigger}
                id={name}
                type="button"
                className="line-control flex items-center justify-between gap-2 text-left"
                role="combobox"
                aria-haspopup="listbox"
                aria-controls={name + '-list'}
                aria-expanded={open}
                aria-activedescendant={open ? name + '-item-' + active : undefined}
                aria-invalid={error ? true : undefined}
                aria-describedby={describedBy || undefined}
                disabled={select.disabled}
                onClick={() => setActive(open ? null : index)}
                onKeyDown={(e) => {
                    if (e.key === 'Escape') {
                        setActive(null);
                        return;
                    }
                    if (e.key === 'Tab') {
                        setActive(null);
                        return;
                    }
                    if (['Enter', ' '].includes(e.key)) {
                        e.preventDefault();
                        if (active === null) setActive(index);
                        else choose(active);
                        return;
                    }
                    if (e.key === 'ArrowDown' || e.key === 'ArrowUp') {
                        e.preventDefault();
                        setActive(
                            active === null
                                ? index
                                : Math.max(0, Math.min(options.length - 1, active + (e.key === 'ArrowDown' ? 1 : -1))),
                        );
                    } else if (e.key.length === 1) {
                        const i = options.findIndex((o) => o.text.toLowerCase().startsWith(e.key.toLowerCase()));
                        if (i >= 0) setActive(i);
                    }
                }}
            >
                <span className="truncate">{options[index]?.text}</span>
                <svg
                    width="18"
                    height="18"
                    className="shrink-0 text-brand"
                    viewBox="0 0 20 20"
                    fill="none"
                    stroke="currentColor"
                    strokeWidth="1.8"
                    aria-hidden="true"
                >
                    <path d="m5 8 5 5 5-5" />
                </svg>
            </button>
            <div role="listbox" aria-label={label} id={name + '-list'} hidden={!open} className="line-menu">
                {options.map((o, i) => (
                    <div
                        id={name + '-item-' + i}
                        key={o.value}
                        role="option"
                        aria-selected={o.value === selected}
                        aria-disabled={o.disabled}
                        data-active={active === i}
                        onMouseDown={(e) => e.preventDefault()}
                        onClick={() => choose(i)}
                    >
                        {o.text}
                        {o.value === selected && <span aria-hidden="true">✓</span>}
                    </div>
                ))}
            </div>
            {hint && (
                <p id={name + '-hint'} className="mt-1.5 text-sm text-muted">
                    {hint}
                </p>
            )}
            {error && (
                <p id={name + '-error'} className="mt-1.5 text-sm text-danger">
                    {error}
                </p>
            )}
        </div>
    );
}
