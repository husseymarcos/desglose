import { Field, Select } from './ui';
import type { RateDraft } from '../types';

interface Props {
    rates: RateDraft[];
    onChange: (rates: RateDraft[]) => void;
    errors: Record<string, string | undefined>;
}

export const emptyRate: RateDraft = {
    method: 'credit',
    installments: '1',
    settlement_days: '10',
    settlement_unit: 'calendar',
    fee: '',
    financing: '',
};

export default function RatesEditor({ rates, onChange, errors }: Props) {
    function update(index: number, key: keyof RateDraft, value: string) {
        onChange(rates.map((rate, i) => (i === index ? { ...rate, [key]: value } : rate)));
    }

    function remove(index: number) {
        onChange(rates.filter((_, i) => i !== index));
    }

    return (
        <fieldset className="space-y-4">
            <legend className="text-base font-semibold">Tasas</legend>
            <p className="text-sm text-muted">
                Cada tasa lleva medio de pago, cuotas y plazo de acreditación. Sin plazo no se guarda.
            </p>
            {errors.rates && (
                <p role="alert" className="text-sm text-danger">
                    {errors.rates}
                </p>
            )}
            {rates.map((rate, index) => {
                const error = (field: string) => errors[`rates.${index}.${field}`];
                return (
                    <fieldset key={index} className="space-y-4 rounded-lg border border-muted/30 bg-white p-4">
                        <legend className="px-1 font-medium">Tasa {index + 1}</legend>
                        <div className="grid gap-4 sm:grid-cols-2">
                            <Select
                                name={`rates.${index}.method`}
                                label="Medio de pago"
                                value={rate.method}
                                onChange={(event) => update(index, 'method', event.target.value)}
                                error={error('method')}
                            >
                                <option value="debit">Débito</option>
                                <option value="credit">Crédito</option>
                                <option value="qr">QR</option>
                            </Select>
                            <Field
                                name={`rates.${index}.installments`}
                                label="Cuotas"
                                type="number"
                                inputMode="numeric"
                                min={1}
                                max={120}
                                value={rate.installments}
                                onChange={(event) => update(index, 'installments', event.target.value)}
                                hint="1 para un pago."
                                error={error('installments')}
                            />
                            <Field
                                name={`rates.${index}.settlement_days`}
                                label="Plazo, en días"
                                type="number"
                                inputMode="numeric"
                                min={0}
                                max={365}
                                value={rate.settlement_days}
                                onChange={(event) => update(index, 'settlement_days', event.target.value)}
                                error={error('settlement_days')}
                            />
                            <Select
                                name={`rates.${index}.settlement_unit`}
                                label="Unidad del plazo"
                                value={rate.settlement_unit}
                                onChange={(event) => update(index, 'settlement_unit', event.target.value)}
                                error={error('settlement_unit')}
                            >
                                <option value="business">Días hábiles</option>
                                <option value="calendar">Días corridos</option>
                            </Select>
                            <Field
                                name={`rates.${index}.fee`}
                                label="Arancel, en %"
                                inputMode="decimal"
                                value={rate.fee}
                                onChange={(event) => update(index, 'fee', event.target.value)}
                                placeholder="4,19"
                                hint="Con coma, por ejemplo 4,19."
                                error={error('fee')}
                            />
                            <Field
                                name={`rates.${index}.financing`}
                                label="Costo financiero, en %"
                                inputMode="decimal"
                                value={rate.financing}
                                onChange={(event) => update(index, 'financing', event.target.value)}
                                placeholder="0"
                                hint="Dejalo vacío si no se cobra aparte."
                                error={error('financing')}
                            />
                        </div>
                        {rates.length > 1 && (
                            <button
                                type="button"
                                onClick={() => remove(index)}
                                className="inline-flex min-h-11 items-center text-sm font-medium text-danger underline underline-offset-4"
                            >
                                Quitar tasa {index + 1}
                            </button>
                        )}
                    </fieldset>
                );
            })}
            <button
                type="button"
                onClick={() => onChange([...rates, emptyRate])}
                className="min-h-11 rounded-lg border border-muted/40 bg-white px-4 text-sm font-medium hover:border-ink"
            >
                Agregar tasa
            </button>
        </fieldset>
    );
}
