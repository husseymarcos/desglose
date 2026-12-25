import { Head, usePage } from '@inertiajs/react';
import type { ReactNode } from 'react';

import Brand from '../components/Brand';

interface Props {
    title: string;
    footer: ReactNode;
    children: ReactNode;
}

export default function AuthLayout({ title, footer, children }: Props) {
    const { status } = usePage<{ status?: string | null }>().props;

    return (
        <>
            <Head title={`${title} · Desglose`} />
            <div className="mx-auto flex min-h-dvh w-full max-w-md flex-col px-5 py-8">
                <header>
                    <Brand />
                </header>
                <main className="py-12">
                    <h1 className="text-3xl font-semibold tracking-tight">{title}</h1>
                    {status && (
                        <p role="status" className="mt-6 rounded-lg border border-muted/30 bg-white px-4 py-3 text-sm">
                            {status}
                        </p>
                    )}
                    <div className="mt-8">{children}</div>
                    <p className="mt-8 text-sm text-muted">{footer}</p>
                </main>
            </div>
        </>
    );
}
