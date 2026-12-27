import { useEffect, useRef, useState } from 'react';

import ProposalTable from './ProposalTable';
import { primaryButton, secondaryButton } from './ui';
import type { ProposalView, SimulateResult, SimulatorData } from '../types';

interface Props {
    token: string;
    simulator: SimulatorData;
    waiting: boolean;
    disclaimer: string;
    brandColor: string;
    textColor: string;
}

function formatBps(bps: number): string {
    const whole = Math.floor(bps / 100);
    const frac = bps % 100;
    if (frac === 0) {
        return String(whole);
    }
    return `${whole},${String(frac).padStart(2, '0')}`;
}

function parseMix(raw: string): number | null {
    const text = raw.trim().replace(',', '.');
    if (text === '') {
        return 0;
    }
    if (!/^\d{1,3}(\.\d{0,2})?$/.test(text)) {
        return null;
    }
    const [whole, frac = ''] = text.split('.');
    return Number(whole) * 100 + Number((frac + '00').slice(0, 2));
}

function redistribute(current: number[], index: number, value: number): number[] {
    if (current.length <= 1) {
        return [10000];
    }
    const clamped = Math.max(0, Math.min(10000, Math.round(value)));
    if (clamped >= 10000) {
        return current.map((_, i) => (i === index ? 10000 : 0));
    }
    const next = current.map((v, i) => (i === index ? 0 : v));
    next[index] = clamped;
    const remaining = 10000 - clamped;
    const others = current.map((v, i) => (i === index ? 0 : v));
    const otherSum = others.reduce((sum, v) => sum + v, 0);

    if (otherSum === 0) {
        const count = current.length - 1;
        const base = Math.floor(remaining / count);
        let rest = remaining - base * count;
        for (let i = 0; i < current.length; i++) {
            if (i === index) {
                continue;
            }
            next[i] = base + (rest > 0 ? 1 : 0);
            if (rest > 0) {
                rest--;
            }
        }
        return next;
    }

    let leftover = remaining;
    let largest = -1;
    let largestValue = -1;
    for (let i = 0; i < current.length; i++) {
        if (i === index) {
            continue;
        }
        const share = Math.floor((remaining * current[i]) / otherSum);
        next[i] = share;
        leftover -= share;
        if (current[i] > largestValue) {
            largestValue = current[i];
            largest = i;
        }
    }
    if (largest >= 0) {
        next[largest] += leftover;
    }
    return next;
}

export default function ProposalSimulator({ token, simulator, waiting, disclaimer, brandColor, textColor }: Props) {
    const initialMix = simulator.lines.map((line) => line.mix_bps);
    const [volume, setVolume] = useState(simulator.volume_input);
    const [mix, setMix] = useState<number[]>(initialMix);
    const [mixText, setMixText] = useState<string[]>(initialMix.map(formatBps));
    const [view, setView] = useState<ProposalView | null>(null);
    const [error, setError] = useState<string | null>(null);
    const [notice, setNotice] = useState('');
    const [simulating, setSimulating] = useState(false);
    const firstRender = useRef(true);
    const skipRef = useRef(false);
    const sequence = useRef(0);
    const abortRef = useRef<AbortController | null>(null);

    useEffect(() => {
        if (firstRender.current) {
            firstRender.current = false;
            return;
        }
        if (skipRef.current) {
            skipRef.current = false;
            return;
        }
        const seq = ++sequence.current;
        abortRef.current?.abort();
        const controller = new AbortController();
        abortRef.current = controller;
        const timer = window.setTimeout(() => {
            setSimulating(true);
            fetch(`/p/${token}/simulate`, {
                method: 'POST',
                headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify({ volume, mix, waiting }),
                signal: controller.signal,
            })
                .then(async (response) => {
                    const payload = (await response.json().catch(() => null)) as SimulateResult | null;
                    if (response.status === 429) {
                        return {
                            ok: false,
                            deduced: false,
                            error: 'Hiciste muchas simulaciones seguidas. Esperá un momento y probá de nuevo.',
                        } satisfies SimulateResult;
                    }
                    if (!response.ok) {
                        if (payload?.error) {
                            return payload;
                        }
                        throw new Error('simulate failed');
                    }
                    if (!payload) {
                        throw new Error('empty response');
                    }
                    return payload;
                })
                .then((result) => {
                    if (seq !== sequence.current) {
                        return;
                    }
                    if (result.ok && result.view) {
                        setView(result.view);
                        setError(null);
                        setNotice(result.deduced_notice ?? '');
                    } else {
                        setError(result.error || 'Revisá el volumen y el mix.');
                    }
                    setSimulating(false);
                })
                .catch((err: unknown) => {
                    if (seq !== sequence.current || (err instanceof DOMException && err.name === 'AbortError')) {
                        return;
                    }
                    setError('No pudimos actualizar la simulación. Quedó el último resultado. Revisá la conexión.');
                    setSimulating(false);
                });
        }, 220);
        return () => {
            window.clearTimeout(timer);
            controller.abort();
        };
    }, [volume, mix, waiting, token]);

    function applyMix(next: number[], activeIndex?: number, rawText?: string) {
        setMix(next);
        setMixText(next.map((bps, i) => (i === activeIndex && rawText !== undefined ? rawText : formatBps(bps))));
    }

    function changeMix(index: number, value: number) {
        applyMix(redistribute(mix, index, value), index);
    }

    function changeMixText(index: number, raw: string) {
        setMixText((previous) => {
            const copy = [...previous];
            copy[index] = raw;
            return copy;
        });
        const parsed = parseMix(raw);
        if (parsed === null) {
            return;
        }
        applyMix(redistribute(mix, index, parsed), index, raw);
    }

    function reset() {
        sequence.current++;
        abortRef.current?.abort();
        skipRef.current = true;
        setVolume(simulator.volume_input);
        setMix(initialMix);
        setMixText(initialMix.map(formatBps));
        setView(null);
        setError(null);
        setNotice('');
        setSimulating(false);
    }

    const changed =
        volume !== simulator.volume_input || mix.some((bps, i) => bps !== (simulator.lines[i]?.mix_bps ?? 0));
    const hasResult = view !== null;

    return (
        <section
            aria-labelledby="simulator-title"
            className="space-y-4 rounded-lg border border-muted/30 bg-white p-4 sm:p-5"
        >
            <div>
                <h2 id="simulator-title" className="text-xl font-semibold tracking-tight">
                    Probá otro volumen o mix
                </h2>
                <p className="mt-1 text-sm text-muted">
                    Movés el volumen o el mix y la cuenta se hace en el servidor con las tasas de esta propuesta. Es una
                    simulación: la propuesta original no cambia.
                </p>
                {simulator.deduced && simulator.deduced_notice && (
                    <p className="mt-2 text-sm text-muted">{simulator.deduced_notice}</p>
                )}
            </div>

            <div className="space-y-2">
                <label htmlFor="sim-volume" className="block text-sm font-medium">
                    Volumen mensual, en $
                </label>
                <input
                    id="sim-volume"
                    type="text"
                    inputMode="decimal"
                    value={volume}
                    onChange={(event) => setVolume(event.target.value)}
                    className="block min-h-11 w-full min-w-0 rounded-lg border border-muted/60 bg-white px-3 text-base outline-brand focus-visible:outline-2"
                />
                <p className="text-sm text-muted">Hoy: {simulator.volume_label} por mes.</p>
            </div>

            {simulator.lines.length > 1 ? (
                <fieldset className="space-y-4">
                    <legend className="text-sm font-medium">Mix por medio de pago</legend>
                    <p className="text-sm text-muted">Al mover uno, los demás se ajustan para sumar 100%.</p>
                    {simulator.lines.map((line, index) => (
                        <div key={line.key} className="space-y-1">
                            <div className="flex items-center justify-between gap-3">
                                <label htmlFor={`sim-mix-${line.key}`} className="min-w-0 font-medium wrap-anywhere">
                                    {line.label}
                                </label>
                                <span className="flex shrink-0 items-center gap-1 text-sm tabular-nums">
                                    <input
                                        aria-label={`${line.label}, mix en porcentaje`}
                                        type="text"
                                        inputMode="decimal"
                                        value={mixText[index] ?? ''}
                                        onChange={(event) => changeMixText(index, event.target.value)}
                                        className="min-h-11 w-20 rounded-lg border border-muted/60 bg-white px-2 text-right text-base outline-brand focus-visible:outline-2"
                                    />
                                    <span aria-hidden="true">%</span>
                                </span>
                            </div>
                            <input
                                id={`sim-mix-${line.key}`}
                                type="range"
                                min={0}
                                max={100}
                                step={1}
                                value={Math.round((mix[index] ?? 0) / 100)}
                                onChange={(event) => changeMix(index, Number(event.target.value) * 100)}
                                aria-label={`${line.label}, mezcla`}
                                className="block min-h-11 w-full accent-brand"
                            />
                        </div>
                    ))}
                </fieldset>
            ) : (
                simulator.lines[0] && (
                    <p className="text-sm text-muted">
                        Todo el volumen entra por{' '}
                        <span className="font-medium text-ink">{simulator.lines[0].label}</span>.
                    </p>
                )
            )}

            {error && (
                <p role="alert" className="rounded-lg border border-danger/40 bg-surface px-3 py-2 text-sm text-danger">
                    {error}
                </p>
            )}

            {(hasResult || changed) && (
                <button type="button" onClick={reset} className={secondaryButton}>
                    Volver a la propuesta original
                </button>
            )}

            {hasResult && view && (
                <div aria-live="polite" className="space-y-4 border-t border-muted/25 pt-4">
                    <div className="flex flex-wrap items-center gap-2">
                        <span
                            className="rounded-full px-3 py-1 text-xs font-semibold uppercase tracking-wide"
                            style={{ backgroundColor: brandColor, color: textColor }}
                        >
                            Simulación
                        </span>
                        {simulating && <span className="text-sm text-muted">Calculando…</span>}
                    </div>
                    <p className="text-sm text-muted">
                        Estás viendo una simulación con tus números. La propuesta original de arriba no cambia.
                    </p>
                    {notice && <p className="text-sm text-muted">{notice}</p>}
                    <div
                        className={`rounded-lg px-4 py-4 ${
                            view.headline_kind === 'saving'
                                ? 'bg-mint text-ink'
                                : view.headline_kind === 'extra'
                                  ? 'border border-danger/40 bg-white text-danger'
                                  : 'border border-muted/30 bg-white text-ink'
                        }`}
                    >
                        <p className="text-sm font-medium">Ahorro por mes, en la simulación</p>
                        <p className="text-2xl font-semibold tracking-tight tabular-nums wrap-anywhere">
                            {view.headline}
                        </p>
                        <p className="mt-1 text-sm">{view.annual_label}</p>
                        <p className="text-sm">{view.days_label}</p>
                    </div>
                    <ProposalTable view={view} disclaimer={disclaimer} />
                    <button
                        type="button"
                        onClick={reset}
                        className={`${primaryButton} w-full sm:w-auto`}
                        style={{ backgroundColor: brandColor, color: textColor }}
                    >
                        Volver a la propuesta original
                    </button>
                </div>
            )}
        </section>
    );
}
