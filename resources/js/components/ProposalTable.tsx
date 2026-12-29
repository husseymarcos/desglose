import type { ProposalView } from '../types';

function savingClass(label: string) {
    if (label.startsWith('+')) {
        return 'text-brand';
    }
    if (label.startsWith('-')) {
        return 'text-danger';
    }
    return '';
}

/** The Hoy / Propuesta table every proposal screen shares. Amounts
    arrive formatted from the server; this only lays them out. */
export default function ProposalTable({ view, disclaimer }: { view: ProposalView; disclaimer?: string }) {
    const totals = [
        { label: 'Comisiones', current: view.totals.commission_current, proposed: view.totals.commission_proposed },
        { label: `IVA (${view.vat_label})`, current: view.totals.vat_current, proposed: view.totals.vat_proposed },
        ...(view.waiting_on
            ? [
                  {
                      label: 'Costo de espera',
                      current: view.totals.waiting_current ?? '',
                      proposed: view.totals.waiting_proposed ?? '',
                  },
              ]
            : []),
        {
            label: 'Abono de la terminal',
            current: view.totals.terminal_current,
            proposed: view.totals.terminal_proposed,
        },
        {
            label: 'IVA del abono',
            current: view.totals.terminal_vat_current,
            proposed: view.totals.terminal_vat_proposed,
        },
    ];

    return (
        <section aria-labelledby="proposal-table-title">
            <h2 id="proposal-table-title" className="text-xl font-semibold tracking-tight">
                Hoy comparado con el plan
            </h2>
            <div className="mt-3 overflow-x-auto rounded-lg border border-muted/30 bg-white">
                <table className="w-full min-w-[34rem] border-collapse text-sm tabular-nums">
                    <caption className="sr-only">
                        Costo mensual de hoy y con el plan, por medio de pago, con IVA y abono. La diferencia es cuánto
                        ahorrás por renglón.
                    </caption>
                    <thead>
                        <tr className="border-b border-muted/30 text-left text-muted">
                            <th scope="col" className="px-4 py-3 font-medium">
                                Medio de pago
                            </th>
                            <th scope="col" className="px-4 py-3 text-right font-medium">
                                Volumen por mes
                            </th>
                            <th scope="col" className="px-4 py-3 text-right font-medium">
                                Hoy
                            </th>
                            <th scope="col" className="px-4 py-3 text-right font-medium">
                                Propuesta
                            </th>
                            <th scope="col" className="px-4 py-3 text-right font-medium">
                                Diferencia
                            </th>
                        </tr>
                    </thead>
                    <tbody>
                        {view.lines.map((line) => (
                            <tr key={line.method_label} className="border-b border-muted/20">
                                <th scope="row" className="px-4 py-3 text-left font-medium">
                                    {line.method_label}
                                    <span className="mt-0.5 block text-xs font-normal text-muted">
                                        Hoy: {line.current_rate_label}
                                        <br />
                                        Plan: {line.proposed_rate_label}
                                    </span>
                                </th>
                                <td className="px-4 py-3 text-right whitespace-nowrap">{line.volume_label}</td>
                                <td className="px-4 py-3 text-right whitespace-nowrap">{line.current_label}</td>
                                <td className="px-4 py-3 text-right whitespace-nowrap">{line.proposed_label}</td>
                                <td
                                    className={`px-4 py-3 text-right font-medium whitespace-nowrap ${savingClass(line.savings_label)}`}
                                >
                                    {line.savings_label}
                                </td>
                            </tr>
                        ))}
                    </tbody>
                    <tfoot>
                        {totals.map((row) => (
                            <tr key={row.label} className="border-b border-muted/20 last:border-b-0">
                                <th scope="row" colSpan={2} className="px-4 py-2.5 text-left font-normal text-muted">
                                    {row.label}
                                </th>
                                <td className="px-4 py-2.5 text-right whitespace-nowrap">{row.current}</td>
                                <td className="px-4 py-2.5 text-right whitespace-nowrap">{row.proposed}</td>
                                <td aria-hidden="true" className="px-4 py-2.5" />
                            </tr>
                        ))}
                        <tr className="border-t-2 border-muted/30 bg-surface font-semibold">
                            <th scope="row" colSpan={2} className="px-4 py-3 text-left">
                                Total por mes
                            </th>
                            <td className="px-4 py-3 text-right whitespace-nowrap">{view.totals.total_current}</td>
                            <td className="px-4 py-3 text-right whitespace-nowrap">{view.totals.total_proposed}</td>
                            <td className={`px-4 py-3 text-right whitespace-nowrap ${savingClass(view.monthly_label)}`}>
                                {view.monthly_label}
                            </td>
                        </tr>
                    </tfoot>
                </table>
            </div>
            {disclaimer && <p className="mt-3 text-sm text-muted">{disclaimer}</p>}
        </section>
    );
}
