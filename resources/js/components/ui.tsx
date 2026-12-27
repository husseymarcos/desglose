import type { InputHTMLAttributes, SelectHTMLAttributes } from 'react';

const button =
    'inline-flex min-h-11 items-center justify-center rounded-lg px-5 font-medium transition-colors focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brand disabled:opacity-60';

export const primaryButton = `${button} bg-brand text-white hover:bg-brand/90`;

export const secondaryButton = `${button} border border-muted/40 bg-white text-ink hover:border-ink`;

export const textLink = 'font-medium text-brand underline underline-offset-4';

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
    const describedBy = [hint && `${name}-hint`, error && `${name}-error`].filter(Boolean).join(' ');

    return (
        <div>
            <label htmlFor={name} className="mb-1.5 block text-sm font-medium">
                {label}
            </label>
            <input
                id={name}
                name={name}
                aria-invalid={error ? true : undefined}
                aria-describedby={describedBy || undefined}
                className="block min-h-11 w-full min-w-0 rounded-lg border border-muted/60 bg-white px-3 text-base outline-brand [&[readonly]]:bg-surface focus-visible:outline-2 aria-invalid:border-danger [&[type=color]]:p-1 [&[type=file]]:py-2.5 [&[type=file]]:text-sm"
                {...input}
            />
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
    name: string;
    label: string;
    hint?: string;
    error?: string;
}

export function Select({ name, label, hint, error, children, ...select }: SelectProps) {
    const describedBy = [hint && `${name}-hint`, error && `${name}-error`].filter(Boolean).join(' ');

    return (
        <div>
            <label htmlFor={name} className="mb-1.5 block text-sm font-medium">
                {label}
            </label>
            <select
                id={name}
                name={name}
                aria-invalid={error ? true : undefined}
                aria-describedby={describedBy || undefined}
                className="min-h-11 w-full min-w-0 rounded-lg border border-muted/60 bg-white px-3 text-base outline-brand focus-visible:outline-2 aria-invalid:border-danger"
                {...select}
            >
                {children}
            </select>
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
