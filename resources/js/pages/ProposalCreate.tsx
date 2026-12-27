import { useForm, usePage } from '@inertiajs/react';
import type { FormEvent } from 'react';
import { useEffect, useRef, useState } from 'react';

import ProposalTable from '../components/ProposalTable';
import { Field, primaryButton, Select } from '../components/ui';
import WorkspaceLayout from '../layouts/WorkspaceLayout';
import type {
    PlanOption,
    PresetOption,
    PreviewResult,
    ProposalInitialForm,
    ProposalView,
    RateDraft,
    Workspace,
} from '../types';

interface Props {
    plans: PlanOption[];
    presets: PresetOption[];
    initial: ProposalInitialForm;
    proposal_id: number | null;
}

const methodFields = [
    {
        key: 'debit',
        label: 'Débito',
        mix: 'mix_debit',
        fee: 'fee_debit',
        financing: 'financing_debit',
        days: 'days_debit',
        unit: 'unit_debit',
        volume: 'statement_volume_debit',
        charge: 'statement_charge_debit',
    },
    {
        key: 'credit',
        label: 'Crédito en un pago',
        mix: 'mix_credit',
        fee: 'fee_credit',
        financing: 'financing_credit',
        days: 'days_credit',
        unit: 'unit_credit',
        volume: 'statement_volume_credit',
        charge: 'statement_charge_credit',
    },
    {
        key: 'qr',
        label: 'QR',
        mix: 'mix_qr',
        fee: 'fee_qr',
        financing: 'financing_qr',
        days: 'days_qr',
        unit: 'unit_qr',
        volume: 'statement_volume_qr',
        charge: 'statement_charge_qr',
    },
] as const;

type FieldKey = keyof ProposalInitialForm;

function presetFields(preset: PresetOption | undefined): Partial<ProposalInitialForm> {
    if (!preset) {
        return { preset_id: '', current_source: '' };
    }
    const next: Partial<ProposalInitialForm> = {
        preset_id: String(preset.id),
        current_source: `Preset ${preset.competitor} · ${preset.source} · ${preset.dated_on_label}`,
        current_terminal_fee: preset.terminal_fee,
    };
    for (const method of methodFields) {
        const rate = preset.rates.find((r: RateDraft) => r.method === method.key && r.installments === '1');
        if (rate) {
            next[`fee_${method.key}`] = rate.fee;
            next[`financing_${method.key}`] = rate.financing;
            next[`days_${method.key}`] = rate.settlement_days;
            next[`unit_${method.key}`] = rate.settlement_unit;
        } else {
            next[`fee_${method.key}`] = '';
            next[`financing_${method.key}`] = '';
        }
    }
    return next;
}

export default function ProposalCreate({ plans, presets, initial, proposal_id: proposalId }: Props) {
    const { workspace } = usePage<{ workspace: Workspace }>().props;
    const action = proposalId ? `/w/${workspace.id}/proposals/${proposalId}` : `/w/${workspace.id}/proposals`;
    const { data, setData, post, processing, errors } = useForm({ ...initial });
    const formErrors = errors as unknown as Record<string, string | undefined>;
    const [preview, setPreview] = useState<ProposalView | null>(null);
    const [previewError, setPreviewError] = useState<string | null>(null);
    const [previewing, setPreviewing] = useState(false);
    const firstRender = useRef(true);
    const sequence = useRef(0);

    useEffect(() => {
        if (firstRender.current) {
            firstRender.current = false;
            return;
        }
        const seq = ++sequence.current;
        const controller = new AbortController();
        const timer = window.setTimeout(() => {
            setPreviewing(true);
            const token = document.querySelector('meta[name="csrf-token"]')?.getAttribute('content') ?? '';
            fetch(`/w/${workspace.id}/proposals/preview`, {
                method: 'POST',
                headers: { 'Content-Type': 'application/json', 'X-CSRF-TOKEN': token },
                body: JSON.stringify(data),
                signal: controller.signal,
            })
                .then(async (response) => {
                    if (!response.ok) {
                        throw new Error('preview failed');
                    }
                    return (await response.json()) as PreviewResult;
                })
                .then((result) => {
                    if (seq !== sequence.current) {
                        return;
                    }
                    if (result.ok && result.view) {
                        setPreview(result.view);
                        setPreviewError(null);
                    } else {
                        setPreviewError(result.error || 'Revisá los datos para calcular el ahorro.');
                    }
                    setPreviewing(false);
                })
                .catch((error: unknown) => {
                    if (seq !== sequence.current || (error instanceof DOMException && error.name === 'AbortError')) {
                        return;
                    }
                    setPreviewError('No pudimos actualizar el ahorro. Revisá la conexión.');
                    setPreviewing(false);
                });
        }, 350);
        return () => {
            window.clearTimeout(timer);
            controller.abort();
        };
    }, [data, workspace.id]);

    function submit(event: FormEvent) {
        event.preventDefault();
        post(action);
    }

    function set(key: FieldKey, value: string) {
        setData((current) => ({ ...current, [key]: value }));
    }

    function applyPreset(value: string) {
        const id = value === '' ? undefined : Number(value);
        const chosen = presets.find((preset) => preset.id === id);
        setData((current) => ({ ...current, ...presetFields(chosen) }));
    }

    const chosenPreset = presets.find((preset) => String(preset.id) === data.preset_id);
    const isReal = data.situation === 'real';

    return (
        <WorkspaceLayout title={proposalId ? 'Editar borrador' : 'Nueva propuesta'}>
            {plans.length === 0 ? (
                <p role="status" className="rounded-lg border border-muted/30 bg-white px-4 py-3">
                    Todavía no hay un plan activo en tu red. Pedile a un admin que cargue uno para poder armar
                    propuestas.
                </p>
            ) : (
                <>
                    <section aria-label="Ahorro calculado" aria-live="polite" className="space-y-3">
                        <div className="flex flex-wrap items-center justify-between gap-2">
                            <h2 className="text-lg font-semibold">Ahorro</h2>
                            {previewing && <span className="text-sm text-muted">Calculando…</span>}
                        </div>
                        {previewError && (
                            <p
                                role="alert"
                                className="rounded-lg border border-danger/40 bg-white px-4 py-3 text-sm text-danger"
                            >
                                {previewError}
                            </p>
                        )}
                        {preview ? (
                            <>
                                <div
                                    className={`rounded-lg px-4 py-3 ${
                                        preview.headline_kind === 'saving'
                                            ? 'bg-mint text-ink'
                                            : preview.headline_kind === 'extra'
                                              ? 'border border-danger/40 bg-white text-danger'
                                              : 'border border-muted/30 bg-white text-ink'
                                    }`}
                                >
                                    <p className="text-sm font-medium">Ahorro por mes</p>
                                    <p className="text-2xl font-semibold tabular-nums wrap-anywhere">
                                        {preview.headline}
                                    </p>
                                    <p className="mt-1 text-sm">{preview.annual_label}</p>
                                    <p className="text-sm">{preview.days_label}</p>
                                </div>
                                <ProposalTable view={preview} disclaimer="No incluye retenciones ni percepciones." />
                            </>
                        ) : (
                            !previewError && (
                                <p className="text-sm text-muted">
                                    Completá los datos y el ahorro se va a calcular acá, con la cuenta del servidor.
                                </p>
                            )
                        )}
                    </section>

                    <form onSubmit={submit} className="min-w-0 max-w-2xl space-y-6">
                        <div className="space-y-5">
                            <Field
                                name="merchant_name"
                                label="Comercio"
                                value={data.merchant_name}
                                onChange={(event) => set('merchant_name', event.target.value)}
                                required
                                error={formErrors.merchant_name}
                            />
                            <Select
                                name="tax_status"
                                label="Condición fiscal"
                                value={data.tax_status}
                                onChange={(event) => set('tax_status', event.target.value)}
                                error={formErrors.tax_status}
                            >
                                <option value="monotributista">Monotributista</option>
                                <option value="exempt">Exento</option>
                                <option value="responsable_inscripto">Responsable inscripto</option>
                            </Select>
                            <Select
                                name="plan_id"
                                label="Plan"
                                value={data.plan_id}
                                onChange={(event) => set('plan_id', event.target.value)}
                                required
                                error={formErrors.plan_id}
                            >
                                {plans.map((plan) => (
                                    <option key={plan.id} value={plan.id}>
                                        {plan.name}
                                    </option>
                                ))}
                            </Select>
                            <Field
                                name="current_terminal_fee"
                                label="Abono que paga hoy, en $"
                                inputMode="decimal"
                                value={data.current_terminal_fee}
                                onChange={(event) => set('current_terminal_fee', event.target.value)}
                                hint="Dejalo vacío si no paga abono."
                                error={formErrors.current_terminal_fee}
                            />
                            <Field
                                name="note"
                                label="Nota para el comercio (opcional)"
                                value={data.note}
                                onChange={(event) => set('note', event.target.value)}
                                error={formErrors.note}
                            />
                        </div>

                        <fieldset className="space-y-3">
                            <legend className="text-base font-semibold">Situación actual</legend>
                            <div className="grid gap-2 sm:grid-cols-2">
                                <label className="flex min-h-11 items-start gap-3 rounded-lg border border-muted/30 bg-white p-3">
                                    <input
                                        type="radio"
                                        name="situation"
                                        value="real"
                                        checked={isReal}
                                        onChange={() => set('situation', 'real')}
                                        className="mt-0.5 size-5 shrink-0 accent-brand"
                                    />
                                    <span>
                                        <span className="block font-medium">Real</span>
                                        <span className="block text-sm text-muted">
                                            Copio una liquidación del comercio.
                                        </span>
                                    </span>
                                </label>
                                <label className="flex min-h-11 items-start gap-3 rounded-lg border border-muted/30 bg-white p-3">
                                    <input
                                        type="radio"
                                        name="situation"
                                        value="estimated"
                                        checked={!isReal}
                                        onChange={() => set('situation', 'estimated')}
                                        className="mt-0.5 size-5 shrink-0 accent-brand"
                                    />
                                    <span>
                                        <span className="block font-medium">Estimada</span>
                                        <span className="block text-sm text-muted">Uso un preset o tasas a mano.</span>
                                    </span>
                                </label>
                            </div>
                            {formErrors.situation && <p className="text-sm text-danger">{formErrors.situation}</p>}
                        </fieldset>

                        {isReal ? (
                            <>
                                <div className="grid gap-5 sm:grid-cols-2">
                                    <Field
                                        name="statement_month"
                                        label="Mes de la liquidación"
                                        value={data.statement_month}
                                        onChange={(event) => set('statement_month', event.target.value)}
                                        placeholder="noviembre de 2026"
                                        error={formErrors.statement_month}
                                    />
                                    <Select
                                        name="statement_vat"
                                        label="¿Los importes copiados incluyen IVA?"
                                        value={data.statement_vat}
                                        onChange={(event) => set('statement_vat', event.target.value)}
                                        error={formErrors.statement_vat}
                                    >
                                        <option value="with">Sí, incluyen IVA</option>
                                        <option value="without">No, van sin IVA</option>
                                    </Select>
                                </div>
                                <div className="space-y-4">
                                    {methodFields.map((method) => (
                                        <fieldset
                                            key={method.key}
                                            className="min-w-0 space-y-4 rounded-lg border border-muted/30 bg-white p-4"
                                        >
                                            <legend className="px-1 font-medium">{method.label}</legend>
                                            <div className="grid gap-4 sm:grid-cols-2">
                                                <Field
                                                    name={method.volume}
                                                    label="Volumen del mes, en $"
                                                    inputMode="decimal"
                                                    value={data[method.volume]}
                                                    onChange={(event) => set(method.volume, event.target.value)}
                                                    hint="Dejalo vacío si no entra por este medio."
                                                    error={formErrors[method.volume]}
                                                />
                                                <Field
                                                    name={method.charge}
                                                    label="Comisión descontada, en $"
                                                    inputMode="decimal"
                                                    value={data[method.charge]}
                                                    onChange={(event) => set(method.charge, event.target.value)}
                                                    hint="Tal cual figura en la liquidación."
                                                    error={formErrors[method.charge]}
                                                />
                                                <Field
                                                    name={method.days}
                                                    label="Plazo de acreditación, en días"
                                                    type="number"
                                                    inputMode="numeric"
                                                    min={0}
                                                    max={365}
                                                    value={data[method.days]}
                                                    onChange={(event) => set(method.days, event.target.value)}
                                                    error={formErrors[method.days]}
                                                />
                                                <Select
                                                    name={method.unit}
                                                    label="Unidad del plazo"
                                                    value={data[method.unit]}
                                                    onChange={(event) => set(method.unit, event.target.value)}
                                                    error={formErrors[method.unit]}
                                                >
                                                    <option value="calendar">Días corridos</option>
                                                    <option value="business">Días hábiles</option>
                                                </Select>
                                            </div>
                                        </fieldset>
                                    ))}
                                </div>
                                <p className="text-sm text-muted">
                                    Copiamos la comisión en pesos tal cual. La tasa que muestra la propuesta es solo
                                    informativa y la cuenta no la vuelve a redondear.
                                </p>
                            </>
                        ) : (
                            <>
                                <div className="space-y-5">
                                    {presets.length > 0 && (
                                        <Select
                                            name="preset_id"
                                            label="Partir de un preset"
                                            value={data.preset_id}
                                            onChange={(event) => applyPreset(event.target.value)}
                                            hint="Las tasas se completan y podés corregir cualquiera."
                                            error={formErrors.preset_id}
                                        >
                                            <option value="">Sin preset: cargo las tasas a mano</option>
                                            {presets.map((preset) => (
                                                <option key={preset.id} value={preset.id}>
                                                    {preset.competitor} · {preset.dated_on_label}
                                                    {preset.stale ? ' · fuente vieja' : ''}
                                                </option>
                                            ))}
                                        </Select>
                                    )}
                                    {chosenPreset?.stale_warning && (
                                        <p
                                            role="alert"
                                            className="rounded-lg border border-danger/40 bg-white px-4 py-3 text-sm text-danger"
                                        >
                                            {chosenPreset.stale_warning}
                                        </p>
                                    )}
                                    <Field
                                        name="current_source"
                                        label="Fuente de las tasas actuales"
                                        value={data.current_source}
                                        onChange={(event) => set('current_source', event.target.value)}
                                        hint="Ej.: preset de Mercado Pago, lista de septiembre de 2026."
                                        error={formErrors.current_source}
                                    />
                                    <Field
                                        name="volume_total"
                                        label="Volumen mensual total, en $"
                                        inputMode="decimal"
                                        value={data.volume_total}
                                        onChange={(event) => set('volume_total', event.target.value)}
                                        required
                                        error={formErrors.volume_total}
                                    />
                                    <p className="text-sm text-muted">
                                        Cargá el mix y la tasa actual de cada medio. Los tres mixes tienen que sumar
                                        100% y las tasas se toman sin IVA.
                                    </p>
                                    {formErrors.proposal && (
                                        <p role="alert" className="text-sm text-danger">
                                            {formErrors.proposal}
                                        </p>
                                    )}
                                </div>
                                <div className="space-y-4">
                                    {methodFields.map((method) => (
                                        <fieldset
                                            key={method.key}
                                            className="min-w-0 space-y-4 rounded-lg border border-muted/30 bg-white p-4"
                                        >
                                            <legend className="px-1 font-medium">{method.label}</legend>
                                            <div className="grid gap-4 sm:grid-cols-2">
                                                <Field
                                                    name={method.mix}
                                                    label="Mix, en %"
                                                    inputMode="decimal"
                                                    value={data[method.mix]}
                                                    onChange={(event) => set(method.mix, event.target.value)}
                                                    error={formErrors[method.mix]}
                                                />
                                                <Field
                                                    name={method.fee}
                                                    label="Tasa actual, en %"
                                                    inputMode="decimal"
                                                    value={data[method.fee]}
                                                    onChange={(event) => set(method.fee, event.target.value)}
                                                    placeholder="4,19"
                                                    error={formErrors[method.fee]}
                                                />
                                                <Field
                                                    name={method.financing}
                                                    label="Costo financiero, en %"
                                                    inputMode="decimal"
                                                    value={data[method.financing]}
                                                    onChange={(event) => set(method.financing, event.target.value)}
                                                    hint="Dejalo vacío si no se cobra aparte."
                                                    error={formErrors[method.financing]}
                                                />
                                                <Field
                                                    name={method.days}
                                                    label="Plazo, en días"
                                                    type="number"
                                                    inputMode="numeric"
                                                    min={0}
                                                    max={365}
                                                    value={data[method.days]}
                                                    onChange={(event) => set(method.days, event.target.value)}
                                                    error={formErrors[method.days]}
                                                />
                                                <Select
                                                    name={method.unit}
                                                    label="Unidad del plazo"
                                                    value={data[method.unit]}
                                                    onChange={(event) => set(method.unit, event.target.value)}
                                                    error={formErrors[method.unit]}
                                                >
                                                    <option value="calendar">Días corridos</option>
                                                    <option value="business">Días hábiles</option>
                                                </Select>
                                            </div>
                                        </fieldset>
                                    ))}
                                </div>
                            </>
                        )}

                        <button type="submit" disabled={processing} className={primaryButton}>
                            {proposalId ? 'Guardar cambios' : 'Guardar borrador'}
                        </button>
                    </form>
                </>
            )}
        </WorkspaceLayout>
    );
}
