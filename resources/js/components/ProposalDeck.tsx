import { Link } from '@inertiajs/react';
import { useState } from 'react';
import type { ProposalListRow } from '../types';
import { Select, textLink } from './ui';

function normalize(value: string) {
    return value.normalize('NFD').replace(/\p{M}/gu, '').toLowerCase().trim();
}

export default function ProposalDeck({ proposals, base }: { proposals: ProposalListRow[]; base?: string }) {
    const [search, setSearch] = useState('');
    const [status, setStatus] = useState('');
    const [selected, setSelected] = useState<number | null>(proposals[0]?.id ?? null);
    const visible = proposals.filter(
        (p) => (!status || p.status_label === status) && normalize(p.merchant_name).includes(normalize(search)),
    );
    function filter(query: string, state: string) {
        setSearch(query);
        setStatus(state);
        setSelected(
            proposals.find(
                (p) => (!state || p.status_label === state) && normalize(p.merchant_name).includes(normalize(query)),
            )?.id ?? null,
        );
    }
    return (
        <div className="deck">
            <div className="mb-5 grid grid-cols-[1.4fr_1fr] gap-4">
                <input
                    type="search"
                    aria-label="Buscar comercio"
                    placeholder="Buscar local"
                    className="line-control"
                    value={search}
                    onChange={(e) => filter(e.target.value, status)}
                />
                <Select
                    compact
                    label="Estado"
                    name="proposal-status"
                    value={status}
                    onChange={(e) => filter(search, e.target.value)}
                >
                    <option value="">Todas</option>
                    {[...new Set(proposals.map((p) => p.status_label))].map((s) => (
                        <option key={s}>{s}</option>
                    ))}
                </Select>
            </div>
            {!visible.length && (
                <p>
                    Sin resultados.{' '}
                    <button className={textLink} onClick={() => filter('', '')}>
                        Limpiar filtros
                    </button>
                </p>
            )}
            {visible.map((p) => {
                const t = p.ticket;
                const open = selected === p.id;
                return (
                    <article key={p.id}>
                        <h2>
                            <button
                                className="ticket-heading"
                                aria-expanded={open}
                                aria-controls={'ticket-' + p.id}
                                onClick={() => setSelected(open ? null : p.id)}
                            >
                                <span className="merchant-name">{p.merchant_name}</span>
                                {!open && <span className="text-sm tabular-nums">{p.monthly_label}</span>}
                                <svg
                                    width="16"
                                    height="16"
                                    viewBox="0 0 16 16"
                                    fill="none"
                                    stroke="currentColor"
                                    strokeWidth="1.6"
                                    aria-hidden="true"
                                >
                                    <path d="M3 6l5 5 5-5" />
                                </svg>
                            </button>
                        </h2>
                        <div id={'ticket-' + p.id} hidden={!open} className="ticket-body">
                            <div className="flex flex-wrap justify-between gap-1 text-xs font-medium text-brand">
                                <span>
                                    Nº {p.id} · {p.status_label}
                                </span>
                                <span>{t?.plan}</span>
                            </div>
                            {p.monthly_label ? (
                                <>
                                    <p className="mt-4">Ahorro mensual{t?.estimated ? ' estimado' : ''}</p>
                                    <strong className="monthly-amount">{p.monthly_label}</strong>
                                </>
                            ) : (
                                <p>No se pudo calcular el ahorro.</p>
                            )}
                            {t && (
                                <>
                                    <div className="my-3 flex flex-wrap justify-between gap-2 border-t border-dashed border-ink/20 pt-3">
                                        <div>
                                            Hoy<b className="block text-base">{t.current}</b>
                                        </div>
                                        <div className="text-right">
                                            Con el plan<b className="block text-base">{t.proposed}</b>
                                        </div>
                                    </div>
                                    {t.lines.map((line) => (
                                        <p key={line.method} className="mb-1 flex flex-wrap justify-between gap-2">
                                            {line.method}
                                            <b>{line.savings}</b>
                                        </p>
                                    ))}
                                    <p className="mt-3">{t.days}</p>
                                </>
                            )}
                            <p className="mt-2 text-xs text-muted">
                                {p.activity_label || 'Actualizada el ' + p.updated_label}
                            </p>
                            <footer className="mt-3 flex items-center justify-between">
                                {base && (
                                    <Link className={textLink + ' py-2'} href={base + '/' + p.id}>
                                        Ver propuesta ↗
                                    </Link>
                                )}
                                <span className="barcode" aria-hidden="true" />
                            </footer>
                        </div>
                    </article>
                );
            })}
        </div>
    );
}
