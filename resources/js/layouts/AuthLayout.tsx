import { Head, usePage } from '@inertiajs/react';
import type { ReactNode } from 'react';

import Brand from '../components/Brand';
import { Status } from '../components/ui';

interface Props {
    title: string;
    kicker?: string;
    avatarFocus?: 'email' | 'password';
    topAction?: ReactNode;
    footer?: ReactNode;
    children: ReactNode;
}

export default function AuthLayout({ title, kicker, avatarFocus, topAction, footer, children }: Props) {
    const { status } = usePage<{ status?: string | null }>().props;

    return (
        <>
            <Head title={`${title} · Desglose`} />
            <div className="auth-surface flex min-h-dvh flex-col">
                <header className="mx-auto flex w-full max-w-5xl items-center justify-between px-5 py-5">
                    <Brand />
                    {topAction}
                </header>
                <main className="mx-auto flex w-full max-w-md flex-1 flex-col px-5 pt-3 pb-8 md:justify-center md:py-10">
                    <div className="auth-panel flex flex-1 flex-col md:flex-initial md:rounded-[28px] md:px-9 md:py-9">
                        <div className="flex items-center gap-3.5">
                            <div className="des-avatar" data-focus={avatarFocus} aria-hidden="true">
                                <img src="/icon-192.png" alt="" width={42} height={42} className="rounded-xl" />
                            </div>
                            <div className="min-w-0">
                                {kicker && <p className="text-xs font-medium text-brand">{kicker}</p>}
                                <h1 className="text-3xl font-semibold tracking-tight sm:text-4xl">{title}</h1>
                            </div>
                        </div>
                        <div className="mt-7 flex flex-1 flex-col space-y-5">
                            <Status>{status}</Status>
                            {children}
                        </div>
                        {footer && <p className="mt-7 text-center text-sm text-muted">{footer}</p>}
                    </div>
                </main>
            </div>
        </>
    );
}
