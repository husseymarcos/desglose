import type { InputHTMLAttributes } from 'react';

const button =
    'inline-flex min-h-11 items-center justify-center rounded-lg px-5 font-medium transition-colors focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brand disabled:opacity-60';

export const primaryButton = `${button} bg-brand text-white hover:bg-brand/90`;

export const secondaryButton = `${button} border border-muted/40 bg-white text-ink hover:border-ink`;

export const textLink = 'font-medium text-brand underline underline-offset-4';

interface FieldProps extends InputHTMLAttributes<HTMLInputElement> {
    name: string;
    label: string;
    error?: string;
}

export function Field({ name, label, error, ...input }: FieldProps) {
    return (
        <div>
            <label htmlFor={name} className="mb-1.5 block text-sm font-medium">
                {label}
            </label>
            <input
                id={name}
                name={name}
                aria-invalid={error ? true : undefined}
                aria-describedby={error ? `${name}-error` : undefined}
                className="block min-h-11 w-full rounded-lg border border-muted/60 bg-white px-3 text-base outline-brand read-only:bg-surface focus-visible:outline-2 aria-invalid:border-danger"
                {...input}
            />
            {error && (
                <p id={`${name}-error`} className="mt-1.5 text-sm text-danger">
                    {error}
                </p>
            )}
        </div>
    );
}
