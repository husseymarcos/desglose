import { Head, Link, usePage } from '@inertiajs/react';

import Brand from '../components/Brand';
import { primaryButton, secondaryButton } from '../components/ui';

export default function Welcome() {
    const { auth } = usePage<{ auth: { name: string } | null }>().props;

    return (
        <>
            <Head title="Desglose: propuestas de ahorro para vender POS" />
            <div className="mx-auto flex min-h-dvh w-full max-w-5xl flex-col px-5 py-8">
                <header>
                    <Brand />
                </header>
                <main className="grid flex-1 items-center gap-10 py-12 md:grid-cols-[3fr_2fr]">
                    <div>
                        <h1 className="max-w-xl text-4xl font-semibold tracking-tight text-balance sm:text-5xl">
                            Mostrale al comercio cuánto ahorra con tu POS
                        </h1>
                        <p className="mt-5 max-w-lg text-lg text-pretty text-muted">
                            Cargás lo que paga hoy, elegís tu plan y le mandás por WhatsApp la diferencia en pesos.
                        </p>
                        <div className="mt-8 flex flex-wrap gap-3">
                            {auth ? (
                                <Link href="/dashboard" className={primaryButton}>
                                    Ir al inicio
                                </Link>
                            ) : (
                                <>
                                    <Link href="/register" className={primaryButton}>
                                        Crear cuenta
                                    </Link>
                                    <Link href="/login" className={secondaryButton}>
                                        Ingresar
                                    </Link>
                                </>
                            )}
                        </div>
                    </div>
                    <img
                        src="/icon-512.png"
                        alt=""
                        width={512}
                        height={512}
                        className="hidden w-full rounded-[22%] md:block"
                    />
                </main>
            </div>
        </>
    );
}
