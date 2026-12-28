import { useState } from 'react';
import { YesNo, Swatches, Dial, LogoZone } from '../components/Controls';
import { Head } from '@inertiajs/react';
import Brand from '../components/Brand';
import ProposalDeck from '../components/ProposalDeck';
import { Field, Select, dangerButton, menuButton, primaryButton, secondaryButton, textLink } from '../components/ui';

const colors = ['brand', 'ink', 'paper', 'danger'];
const amounts = ['+$ 39.560,95', '$ 0,00', '-$ 10.551,20', '+$ 119.882,57', '+$ 22.150,00', '+$ 34.916,07'];
const examples = [
    'Almacén Sur',
    'Panadería y Confitería La Espiga de Villa Crespo',
    'Bazar Nube',
    'Café del Parque',
    'Taller Luna',
    'Librería Jacarandá',
].map((merchant_name, i) => ({
    merchant_name,
    id: i + 1,
    ticket: {
        plan: 'Plan Comercios',
        estimated: true,
        current: ['$ 139.560,95', '$ 100.000', '$ 89.448,80', '$ 219.882,57', '$ 122.150', '$ 134.916,07'][i],
        proposed: '$ 100.000',
        days: 'El plazo promedio de acreditación no cambia',
        lines: [{ method: 'Débito', savings: amounts[i] }],
    },
    status_label: i < 2 ? 'Borrador' : 'Compartida',
    monthly_label: amounts[i],
    updated_label: '27 de diciembre de 2026',
    opens_count: 0,
    activity_label: '',
}));

export default function DesignSystem() {
    const [debit, setDebit] = useState(35);
    return (
        <main className="mx-auto max-w-3xl space-y-10 px-5 py-10">
            <Head title="Sistema de diseño · Desglose" />
            <header>
                <div className="mb-4">
                    <Brand />
                </div>
                <h1 className="page-title">Sistema de diseño</h1>
            </header>
            <section id="fichas">
                <h2 className="mb-3 text-xl font-semibold">Fichas · Índice</h2>
                <p className="mb-5 text-muted">Tocá un comercio para ver el ahorro. Probá también el nombre largo.</p>
                <ProposalDeck proposals={examples} />
            </section>
            <section id="tipografia" className="space-y-4">
                <h2 className="text-xl font-semibold">Tipografía · Geist</h2>
                {[
                    ['page-title', 'Propuestas'],
                    ['merchant-name', 'Almacén Sur'],
                    ['monthly-amount', '+$ 39.560,95'],
                ].map(([key, label]) => (
                    <div key={key}>
                        <code className="text-sm text-muted">{key}</code>
                        <p className={key}>{label}</p>
                    </div>
                ))}
            </section>
            <section id="colores">
                <h2 className="mb-4 text-xl font-semibold">Colores</h2>
                <ul className="grid grid-cols-2 gap-3 sm:grid-cols-4">
                    {colors.map((color) => (
                        <li key={color}>
                            <div
                                className="mb-1 h-16 rounded-field border border-ink/10"
                                style={{ backgroundColor: `var(--color-${color})` }}
                            />
                            <code className="text-sm">{color}</code>
                        </li>
                    ))}
                </ul>
            </section>
            <section id="controles" className="space-y-5">
                <h2 className="text-xl font-semibold">Controles · Línea</h2>
                <Field name="merchant" label="Comercio" placeholder="Almacén Sur" />
                <Select name="plan" label="Plan">
                    <option>Plan Comercios</option>
                    <option>Acreditación rápida</option>
                </Select>
                <Field name="demo-password" label="Contraseña" type="password" autoComplete="new-password" />
                <Field name="demo-date" type="date" label="Vigencia hasta" />
                <LogoZone name="demo-logo" />
                <Swatches initial="#0a4dff" />
                <YesNo label="Recordarme" name="demo-remember" />
                <div>
                    <p className="line-label">Ventas con débito</p>
                    <Dial label="Ventas con débito" value={debit} onChange={setDebit} />
                </div>
                <Field name="rate" label="Tasa actual (%)" error="Ingresá una tasa válida." defaultValue="-1" />
                <div className="space-y-3 pt-2">
                    <h3 className="text-base font-semibold">Botones · Vidrio limpio</h3>
                    <div className="flex flex-wrap items-center gap-3">
                        <a className={primaryButton} href="#fichas">
                            Guardar borrador
                        </a>
                        <a className={secondaryButton} href="#colores">
                            Duplicar propuesta
                        </a>
                        <a href="#tipografia" className={textLink}>
                            Ver desglose
                        </a>
                        <button type="button" className={menuButton}>
                            Menú
                        </button>
                        <button type="button" className={dangerButton}>
                            Dar de baja el link
                        </button>
                        <button type="button" disabled className={primaryButton}>
                            Guardando…
                        </button>
                    </div>
                </div>
            </section>
        </main>
    );
}
