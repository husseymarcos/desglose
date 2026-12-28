import { YesNo } from '../components/Controls';
import { Form } from '@inertiajs/react';
import { useEffect } from 'react';

import ProposalSimulator from '../components/ProposalSimulator';
import ProposalTable from '../components/ProposalTable';
import { primaryButton, secondaryButton } from '../components/ui';
import type { ProposalView, SimulatorData } from '../types';

interface Props {
    proposal: ProposalView;
    workspace_name: string;
    logo_url: string | null;
    brand_color: string;
    text_color: string;
    token: string;
    expired: boolean;
    expires_at_label: string;
    waiting_on: boolean;
    disclaimer: string;
    activity_notice: string;
    advance_url: string | null;
    advance_label: string;
    simulator: SimulatorData;
}

const heroClass: Record<ProposalView['headline_kind'], string> = {
    saving: 'bg-brand/10 text-ink',
    same: 'bg-white text-ink border border-muted/30',
    extra: 'bg-white text-danger border border-danger/40',
};

// track sends one activity beacon. The server counts an open once
// per visit in 30 minutes, so firing generously is safe; failures
// are ignored because recording must never break the page.
function track(token: string, type: string) {
    fetch(`/p/${token}/events`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ type }),
        keepalive: true,
    }).catch(() => undefined);
}

export default function PublicProposal(props: Props) {
    const view = props.proposal;

    useEffect(() => {
        track(props.token, 'opened');
    }, [props.token]);

    return (
        <div className="mx-auto w-full max-w-3xl px-5 py-8">
            <header className="flex min-w-0 flex-wrap items-center gap-3">
                {props.logo_url ? (
                    <img
                        src={props.logo_url}
                        alt=""
                        className="max-h-12 w-auto max-w-40 shrink-0 rounded-md object-contain"
                    />
                ) : (
                    <span
                        aria-hidden="true"
                        className="grid size-10 shrink-0 place-items-center rounded-lg text-lg font-semibold"
                        style={{ backgroundColor: props.brand_color, color: props.text_color }}
                    >
                        {Array.from(props.workspace_name)[0]?.toUpperCase()}
                    </span>
                )}
                <p className="min-w-0 text-lg font-semibold wrap-anywhere">
                    <span className="sr-only">Propuesta de </span>
                    {props.workspace_name}
                </p>
            </header>

            <main className="mt-8 space-y-8">
                {props.expired && (
                    <p role="status" className="rounded-lg border border-danger/40 bg-white px-4 py-3 text-danger">
                        Esta propuesta venció{props.expires_at_label ? ` el ${props.expires_at_label}` : ''}. Pedí una
                        nueva con el botón de abajo.
                    </p>
                )}

                <div>
                    <h1 className="text-3xl font-semibold tracking-tight wrap-anywhere">
                        Propuesta para {view.merchant_name}
                    </h1>
                    <p className="mt-1 text-muted">
                        {view.situation_label}. {view.situation_detail}
                    </p>
                </div>

                <section
                    aria-label="El ahorro, en pesos"
                    className={`rounded-panel px-5 py-6 ${heroClass[view.headline_kind]}`}
                >
                    <p className="text-sm font-medium">Ahorro por mes</p>
                    <p className="mt-1 text-3xl font-semibold tracking-tight tabular-nums">{view.headline}</p>
                    <p className="mt-2">{view.annual_label}</p>
                    <p>{view.days_label}</p>
                </section>

                <dl className="grid grid-cols-2 gap-x-4 gap-y-3 text-sm sm:grid-cols-3">
                    <div>
                        <dt className="text-muted">Plan</dt>
                        <dd className="font-medium wrap-anywhere">{view.plan_name}</dd>
                    </div>
                    <div>
                        <dt className="text-muted">Condición fiscal</dt>
                        <dd className="font-medium">{view.tax_label}</dd>
                    </div>
                    <div>
                        <dt className="text-muted">IVA</dt>
                        <dd className="font-medium">{view.vat_label}</dd>
                    </div>
                </dl>
                {view.vat_note && <p className="text-sm text-muted">{view.vat_note}</p>}

                {view.note && (
                    <section aria-label="Nota" className="rounded-lg border border-muted/30 bg-white px-4 py-3">
                        <h2 className="text-sm font-medium">Nota de quien te la mandó</h2>
                        <p className="mt-1 whitespace-pre-wrap wrap-anywhere">{view.note}</p>
                    </section>
                )}

                <ProposalTable view={view} disclaimer={props.disclaimer} />

                {props.simulator.lines.length > 0 && (
                    <details className="rounded-3xl bg-brand/10 p-4">
                        <summary className="font-semibold">Simulá con otras ventas</summary>
                        <div className="mt-4">
                            <ProposalSimulator
                                token={props.token}
                                simulator={props.simulator}
                                waiting={props.waiting_on}
                                disclaimer={props.disclaimer}
                                brandColor={props.brand_color}
                                textColor={props.text_color}
                            />
                        </div>
                    </details>
                )}

                {view.annual_rate_label && (
                    <section
                        aria-label="Costo de espera"
                        className="rounded-lg border border-muted/30 bg-white px-4 py-4"
                    >
                        <Form key={String(props.waiting_on)} action={`/p/${props.token}`} method="get">
                            <div className="flex items-start gap-3">
                                <div>
                                    <YesNo
                                        name="espera"
                                        label="Sumar el costo de esperar la acreditación"
                                        initial={props.waiting_on}
                                    />
                                    <span className="block text-sm font-normal text-muted">
                                        TNA de referencia: {view.annual_rate_label}. Los plazos en días hábiles se
                                        convierten a corridos de forma aproximada.
                                    </span>
                                </div>
                            </div>
                            <button type="submit" className={`${secondaryButton} mt-4`}>
                                Ver la cuenta
                            </button>
                        </Form>
                    </section>
                )}

                <section aria-label="Avanzar" className="space-y-3">
                    {props.advance_url ? (
                        <a
                            href={props.advance_url}
                            onClick={() => track(props.token, 'whatsapp')}
                            target="_blank"
                            rel="noopener noreferrer"
                            className={`${primaryButton} w-full sm:w-auto`}
                            style={{ backgroundColor: props.brand_color, color: props.text_color }}
                        >
                            {props.advance_label}
                        </a>
                    ) : (
                        <p className="font-medium">Respondé por WhatsApp a quien te mandó esta propuesta.</p>
                    )}
                    <p className="text-sm text-muted">
                        {props.expired
                            ? 'El mensaje le pide una propuesta nueva a quien te la mandó.'
                            : 'Se abre WhatsApp con tu mensaje ya escrito.'}
                    </p>
                    <p>
                        <a href={`/p/${props.token}/pdf`} className={`${secondaryButton} w-full sm:w-auto`}>
                            Bajar el PDF
                        </a>
                    </p>
                    <p className="text-sm text-muted">El PDF lleva los mismos números que esta página.</p>
                    <p className="text-sm text-muted">{props.activity_notice}</p>
                </section>
            </main>

            <footer className="mt-10 flex items-center justify-center gap-2 text-sm text-muted">
                <img src="/icon-192.png" alt="" width={20} height={20} className="rounded" />
                Hecha con Desglose
            </footer>
        </div>
    );
}
