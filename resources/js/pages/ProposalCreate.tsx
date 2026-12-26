import { Form, usePage } from '@inertiajs/react';

import { Field, primaryButton, Select } from '../components/ui';
import WorkspaceLayout from '../layouts/WorkspaceLayout';
import type { PlanOption, Workspace } from '../types';

interface Props {
    plans: PlanOption[];
}

const methods = [
    { key: 'debit', label: 'Débito' },
    { key: 'credit', label: 'Crédito en un pago' },
    { key: 'qr', label: 'QR' },
] as const;

export default function ProposalCreate({ plans }: Props) {
    const { workspace } = usePage<{ workspace: Workspace }>().props;
    const path = `/w/${workspace.id}/proposals`;

    return (
        <WorkspaceLayout title="Nueva propuesta">
            {plans.length === 0 ? (
                <p role="status" className="rounded-lg border border-muted/30 bg-white px-4 py-3">
                    Todavía no hay un plan activo en tu red. Pedile a un admin que cargue uno para poder armar
                    propuestas.
                </p>
            ) : (
                <Form action={path} method="post" className="max-w-xl space-y-6">
                    {({ errors, processing }) => (
                        <>
                            <div className="space-y-5">
                                <Field name="merchant_name" label="Comercio" required error={errors.merchant_name} />
                                <Select
                                    name="tax_status"
                                    label="Condición fiscal"
                                    defaultValue="monotributista"
                                    error={errors.tax_status}
                                >
                                    <option value="monotributista">Monotributista</option>
                                    <option value="exempt">Exento</option>
                                    <option value="responsable_inscripto">Responsable inscripto</option>
                                </Select>
                                <Select name="plan_id" label="Plan" required error={errors.plan_id}>
                                    {plans.map((plan) => (
                                        <option key={plan.id} value={plan.id}>
                                            {plan.name}
                                        </option>
                                    ))}
                                </Select>
                                <Field
                                    name="volume_total"
                                    label="Volumen mensual total, en $"
                                    inputMode="decimal"
                                    required
                                    error={errors.volume_total}
                                />
                                <Field
                                    name="current_source"
                                    label="Fuente de las tasas actuales"
                                    required
                                    hint="Ej.: preset de Mercado Pago, lista de septiembre de 2026."
                                    error={errors.current_source}
                                />
                                <Field
                                    name="current_terminal_fee"
                                    label="Abono que paga hoy, en $"
                                    inputMode="decimal"
                                    hint="Dejalo vacío si no paga abono."
                                    error={errors.current_terminal_fee}
                                />
                                <Field name="note" label="Nota para el comercio (opcional)" error={errors.note} />
                            </div>

                            <fieldset className="space-y-5">
                                <legend className="text-base font-semibold">Situación actual, estimada</legend>
                                <p className="text-sm text-muted">
                                    Cargá el mix y la tasa que paga hoy por cada medio. Los tres mixes tienen que sumar
                                    100%.
                                </p>
                                {errors.proposal && (
                                    <p role="alert" className="text-sm text-danger">
                                        {errors.proposal}
                                    </p>
                                )}
                                {methods.map((method) => (
                                    <fieldset
                                        key={method.key}
                                        className="space-y-4 rounded-lg border border-muted/30 bg-white p-4"
                                    >
                                        <legend className="px-1 font-medium">{method.label}</legend>
                                        <div className="grid grid-cols-2 gap-4">
                                            <Field
                                                name={`mix_${method.key}`}
                                                label="Mix, en %"
                                                inputMode="decimal"
                                                required
                                                error={errors[`mix_${method.key}`]}
                                            />
                                            <Field
                                                name={`fee_${method.key}`}
                                                label="Tasa actual, en %"
                                                inputMode="decimal"
                                                hint="Solo si el mix es mayor que cero."
                                                error={errors[`fee_${method.key}`]}
                                            />
                                            <Field
                                                name={`days_${method.key}`}
                                                label="Plazo, en días"
                                                type="number"
                                                min={0}
                                                max={365}
                                                defaultValue={10}
                                                error={errors[`days_${method.key}`]}
                                            />
                                            <Select
                                                name={`unit_${method.key}`}
                                                label="Unidad del plazo"
                                                defaultValue="calendar"
                                                error={errors[`unit_${method.key}`]}
                                            >
                                                <option value="calendar">Días corridos</option>
                                                <option value="business">Días hábiles</option>
                                            </Select>
                                        </div>
                                    </fieldset>
                                ))}
                            </fieldset>

                            <button type="submit" disabled={processing} className={primaryButton}>
                                Guardar borrador
                            </button>
                        </>
                    )}
                </Form>
            )}
        </WorkspaceLayout>
    );
}
