import { Head, Link, usePage } from '@inertiajs/react';

import Brand from '../components/Brand';
import { menuButton, primaryButton, secondaryButton } from '../components/ui';

export default function Welcome() {
    const { auth } = usePage<{ auth: { name: string } | null }>().props;

    return (
        <>
            <Head title="Desglose: propuestas de ahorro para vender POS" />
            <div className="landing-hero-surface flex min-h-dvh flex-col">
                <section className="pb-7 text-white md:pb-14">
                    <header className="mx-auto flex w-full max-w-5xl items-center justify-between px-5 py-5">
                        <Brand />
                        {auth ? (
                            <Link
                                href="/dashboard"
                                className="rounded-full bg-white/15 px-4 py-2 text-sm font-medium text-white hover:bg-white/25"
                            >
                                Ir al inicio
                            </Link>
                        ) : (
                            <Link
                                href="/login"
                                className="rounded-full bg-white/15 px-4 py-2 text-sm font-medium text-white hover:bg-white/25"
                            >
                                Ingresar
                            </Link>
                        )}
                    </header>

                    <div className="mx-auto grid max-w-5xl items-center gap-7 px-5 pt-2 md:grid-cols-[1.1fr_0.9fr] md:gap-12 md:pt-10">
                        <div>
                            <p className="text-xs font-medium tracking-widest text-white/75 uppercase">
                                Propuestas de ahorro · POS
                            </p>
                            <h1 className="mt-2 text-4xl leading-[1.02] font-semibold tracking-tight text-balance sm:text-5xl md:text-6xl">
                                Mandá el ahorro en pesos por WhatsApp.
                            </h1>
                            <p className="mt-4 max-w-md text-base leading-relaxed text-pretty text-white/85">
                                Cargás lo que paga el comercio hoy, elegís tu plan y compartís un link o PDF claro con
                                tasas y plazos de acreditación.
                            </p>
                            <div className="mt-7 hidden flex-wrap items-center gap-3 md:flex">
                                {auth ? (
                                    <Link href="/dashboard" className={`${menuButton} min-h-control px-6`}>
                                        Ir al inicio
                                    </Link>
                                ) : (
                                    <>
                                        <Link href="/register" className={`${menuButton} min-h-control px-6`}>
                                            Crear cuenta
                                        </Link>
                                        <Link href="/login" className="landing-ghost-btn">
                                            Ingresar
                                        </Link>
                                    </>
                                )}
                            </div>
                        </div>

                        <div
                            aria-label="Ejemplo de mensaje por WhatsApp"
                            className="rounded-[20px] rounded-bl-md bg-white p-4 text-ink shadow-xl shadow-ink/20"
                        >
                            <p className="text-sm leading-relaxed">
                                Hola Martín, te paso el desglose para <strong>Almacén Sur</strong>. Con el Plan
                                Comercios ahorrás <strong>$ 39.560,95 por mes</strong> (estimado), manteniendo
                                acreditación en 24 hs hábiles.
                            </p>
                            <div className="mt-3 flex items-center gap-3 rounded-2xl bg-surface px-3 py-2.5">
                                <img
                                    src="/icon-192.png"
                                    alt=""
                                    width={36}
                                    height={36}
                                    className="shrink-0 rounded-lg"
                                />
                                <div className="min-w-0">
                                    <strong className="block text-sm font-semibold tabular-nums">
                                        Almacén Sur · +$ 39.560,95 / mes
                                    </strong>
                                    <span className="block text-xs text-muted">Link público + PDF</span>
                                </div>
                            </div>
                            <span className="mt-2 block text-right text-xs text-brand tabular-nums">10:42 ✓✓</span>
                        </div>
                    </div>
                </section>

                <main className="mt-auto rounded-t-[28px] bg-white px-5 pt-6 pb-10 md:rounded-t-[36px] md:py-12">
                    <div className="mx-auto max-w-5xl">
                        <div className="mb-6 grid grid-cols-2 gap-2.5 md:hidden">
                            {auth ? (
                                <Link href="/dashboard" className={`${primaryButton} col-span-2`}>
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

                        <div className="grid gap-5 md:grid-cols-3 md:gap-8">
                            <div>
                                <h2 className="text-base font-semibold tracking-tight">Desde el celular</h2>
                                <p className="mt-1 text-sm leading-relaxed text-muted">
                                    Armás la propuesta en el local y la mandás en el momento.
                                </p>
                            </div>
                            <div>
                                <h2 className="text-base font-semibold tracking-tight">Cuentas transparentes</h2>
                                <p className="mt-1 text-sm leading-relaxed text-muted">
                                    Débito, crédito y QR con su plazo de acreditación. Sin letra chica.
                                </p>
                            </div>
                            <div>
                                <h2 className="text-base font-semibold tracking-tight">Con tu identidad</h2>
                                <p className="mt-1 text-sm leading-relaxed text-muted">
                                    Tu logo y tus planes arriba. El comercio entra directo desde el link.
                                </p>
                            </div>
                        </div>
                    </div>
                </main>
            </div>
        </>
    );
}
