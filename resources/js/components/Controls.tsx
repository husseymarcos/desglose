import { useEffect, useRef, useState } from 'react';
import type { PointerEvent } from 'react';

export function YesNo({ name, label, initial = false }: { name: string; label: string; initial?: boolean }) {
    return (
        <fieldset className="flex items-center justify-between gap-3">
            <legend className="sr-only">{label}</legend>
            <span aria-hidden="true">{label}</span>
            <div className="yes-no">
                {[false, true].map((value) => (
                    <label key={String(value)}>
                        <input
                            className="sr-only"
                            type="radio"
                            name={name}
                            defaultChecked={initial === value}
                            value={value ? '1' : '0'}
                        />
                        {value ? 'Sí' : 'No'}
                    </label>
                ))}
            </div>
        </fieldset>
    );
}

export function LogoZone({ name, error }: { name: string; error?: string }) {
    const ref = useRef<HTMLInputElement>(null);
    const [file, setFile] = useState<File>();
    const [preview, setPreview] = useState('');
    const [invalid, setInvalid] = useState('');
    useEffect(() => {
        if (!file) {
            setPreview('');
            return;
        }
        const url = URL.createObjectURL(file);
        setPreview(url);
        return () => URL.revokeObjectURL(url);
    }, [file]);
    function choose(files: FileList | null) {
        const input = ref.current;
        if (!input || !files?.length) return;
        const next = files[0];
        if (!['image/png', 'image/jpeg', 'image/webp'].includes(next.type) || next.size > 2 * 1024 * 1024) {
            input.value = '';
            setFile(undefined);
            setInvalid('Elegí un PNG, JPG o WebP de hasta 2 MB.');
            return;
        }
        if (files !== input.files) {
            const transfer = new DataTransfer();
            transfer.items.add(next);
            input.files = transfer.files;
            input.dispatchEvent(new Event('change', { bubbles: true }));
        }
        setInvalid('');
        setFile(next);
    }
    return (
        <div>
            <label
                className="logo-zone"
                onDragOver={(e) => e.preventDefault()}
                onDrop={(e) => {
                    e.preventDefault();
                    choose(e.dataTransfer.files);
                }}
            >
                <input
                    className="sr-only"
                    type="file"
                    ref={ref}
                    name={name}
                    aria-label="Logo de la red"
                    accept="image/png,image/jpeg,image/webp"
                    onChange={(e) => choose(e.target.files)}
                />
                {preview ? (
                    <img className="size-16 object-contain" src={preview} alt="Logo elegido" />
                ) : (
                    <svg
                        width="26"
                        height="26"
                        fill="none"
                        stroke="currentColor"
                        strokeWidth="1.7"
                        strokeLinecap="round"
                        viewBox="0 0 24 24"
                        aria-hidden="true"
                    >
                        <path d="M12 16V3m-6 6 6-6 6 6M3 15v5h18v-5" />
                    </svg>
                )}
                <b className="wrap-anywhere">{file?.name || 'Subí el logo o arrastralo acá'}</b>
                <span className="text-sm text-muted">
                    {file ? 'Tocá para cambiar' : 'PNG, JPG o WebP · Hasta 2 MB'}
                </span>
            </label>
            {file && (
                <button
                    type="button"
                    className="min-h-11 text-sm text-brand"
                    onClick={() => {
                        if (ref.current) ref.current.value = '';
                        setFile(undefined);
                    }}
                >
                    Cancelar selección
                </button>
            )}
            {(invalid || error) && (
                <p role="alert" className="text-sm text-danger">
                    {invalid || error}
                </p>
            )}
        </div>
    );
}

export function Swatches({ initial, error }: { initial: string; error?: string }) {
    const [color, setColor] = useState(initial);
    return (
        <details open={!!error}>
            <summary className="flex min-h-11 items-center gap-3">
                <span
                    className="size-6 rounded-full border border-ink/15"
                    style={{ backgroundColor: /^#[0-9a-f]{6}$/i.test(color) ? color : initial }}
                />
                Personalizar color
            </summary>
            <div className="flex flex-wrap gap-2 py-3">
                {['#0a4dff', '#0b1533', '#09755c', '#732adb', '#cd4326', '#616876'].map((c) => (
                    <button
                        type="button"
                        className="size-10 rounded-full aria-pressed:outline-2 aria-pressed:outline-offset-2"
                        style={{ backgroundColor: c }}
                        key={c}
                        aria-label={c}
                        aria-pressed={color.toLowerCase() === c}
                        onClick={() => setColor(c)}
                    />
                ))}
            </div>
            <label className="line-label">
                Código HEX
                <input
                    className="line-control"
                    name="brand_color"
                    value={color}
                    onChange={(e) => setColor(e.target.value)}
                    maxLength={7}
                />
            </label>
            {error && (
                <p role="alert" className="text-sm text-danger">
                    {error}
                </p>
            )}
        </details>
    );
}

export function Dial({ value, onChange, label }: { value: number; onChange: (v: number) => void; label: string }) {
    function move(e: PointerEvent<HTMLDivElement>) {
        const box = e.currentTarget.getBoundingClientRect();
        const x = e.clientX - box.left - box.width / 2,
            y = e.clientY - box.top - box.height / 2;
        if (Math.hypot(x, y) < box.width * 0.23) return;
        const angle = ((Math.atan2(y, x) * 180) / Math.PI + 225 + 360) % 360;
        if (angle <= 270) onChange(Math.round(angle / 2.7));
    }
    return (
        <div
            className="dial"
            role="slider"
            aria-label={label}
            aria-valuenow={value}
            aria-valuemin={0}
            aria-valuemax={100}
            aria-valuetext={value + ' %'}
            tabIndex={0}
            onPointerDown={(e) => {
                e.currentTarget.setPointerCapture(e.pointerId);
                move(e);
            }}
            onPointerMove={(e) => {
                if (e.currentTarget.hasPointerCapture(e.pointerId)) move(e);
            }}
            onKeyDown={(e) => {
                const keys: Record<string, number> = {
                    Home: 0,
                    End: 100,
                    ArrowRight: value + 1,
                    ArrowUp: value + 1,
                    ArrowLeft: value - 1,
                    ArrowDown: value - 1,
                };
                if (Object.hasOwn(keys, e.key)) {
                    e.preventDefault();
                    onChange(Math.min(100, Math.max(0, keys[e.key])));
                }
            }}
        >
            <svg viewBox="0 0 120 120" aria-hidden="true">
                <g transform="rotate(135 60 60)" fill="none" strokeWidth="9" strokeLinecap="round">
                    <circle
                        cx="60"
                        cy="60"
                        r="51"
                        pathLength="100"
                        stroke="currentColor"
                        opacity=".1"
                        strokeDasharray="75 100"
                    />
                    <circle
                        cx="60"
                        cy="60"
                        r="51"
                        pathLength="100"
                        stroke="currentColor"
                        strokeDasharray={value * 0.75 + ' 100'}
                    />
                    <circle
                        cx="111"
                        cy="60"
                        r="6"
                        fill="white"
                        stroke="currentColor"
                        strokeWidth="3"
                        transform={`rotate(${value * 2.7} 60 60)`}
                    />
                </g>
            </svg>
            <strong>{value} %</strong>
        </div>
    );
}
