import { Head, Link, usePage } from '@inertiajs/react';

import Brand from '../components/Brand';
import { secondaryButton } from '../components/ui';

export default function Dashboard() {
    const { auth } = usePage<{ auth: { name: string } }>().props;

    return (
        <>
            <Head title="Inicio · Desglose" />
            <div className="mx-auto w-full max-w-5xl px-5 py-8">
                <header className="flex items-center justify-between gap-4">
                    <Brand />
                    <Link href="/logout" method="post" as="button" className={secondaryButton}>
                        Cerrar sesión
                    </Link>
                </header>
                <main className="py-12">
                    <h1 className="text-3xl font-semibold tracking-tight wrap-anywhere">Hola, {auth.name}</h1>
                    <p className="mt-3 text-muted">Todavía no hay propuestas.</p>
                </main>
            </div>
        </>
    );
}
