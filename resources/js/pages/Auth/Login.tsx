import { Form, Link } from '@inertiajs/react';
import { useRef, useState } from 'react';

import { YesNo } from '../../components/Controls';
import { Field, textLink } from '../../components/ui';
import AuthLayout from '../../layouts/AuthLayout';

function greetingFromEmail(email: string): string {
    const raw = email.split('@')[0].replace(/[^a-zA-ZáéíóúñÁÉÍÓÚÑ]/g, '');
    if (raw.length < 2) return 'Hola, ingresá';
    return `¡Hola, ${raw.charAt(0).toUpperCase()}${raw.slice(1).toLowerCase()}!`;
}

export default function Login() {
    const [email, setEmail] = useState('');
    const [passwordLen, setPasswordLen] = useState(0);
    const [focusField, setFocusField] = useState<'email' | 'password' | undefined>(undefined);
    const [dragging, setDragging] = useState(false);
    const [dragX, setDragX] = useState(0);
    const [thumbW, setThumbW] = useState(48);

    const submitRef = useRef<HTMLButtonElement>(null);
    const trackRef = useRef<HTMLDivElement>(null);
    const thumbRef = useRef<HTMLButtonElement>(null);

    const emailOk = email.trim().includes('@') && email.trim().length > 3;
    const passOk = passwordLen >= 4;
    const greeting = greetingFromEmail(email);
    const kicker = emailOk ? (passOk ? 'Todo listo para entrar' : 'Falta tu contraseña') : 'Tu sesión de gestor';

    function triggerSubmit() {
        submitRef.current?.click();
    }

    function onTrackPointerDown(e: React.PointerEvent<HTMLDivElement>, processing: boolean) {
        if (processing) return;
        const track = trackRef.current;
        const thumb = thumbRef.current;
        if (!track || !thumb) return;

        if (!thumb.contains(e.target as Node)) {
            triggerSubmit();
            return;
        }

        const max = Math.max(0, track.clientWidth - thumb.clientWidth - 8);
        const startX = e.clientX;
        let moved = 0;

        setThumbW(thumb.clientWidth);
        setDragging(true);
        thumb.setPointerCapture(e.pointerId);

        const onMove = (ev: PointerEvent) => {
            moved = Math.max(0, Math.min(max, ev.clientX - startX));
            setDragX(moved);
        };
        const onUp = () => {
            setDragging(false);
            thumb.removeEventListener('pointermove', onMove);
            thumb.removeEventListener('pointerup', onUp);
            thumb.removeEventListener('pointercancel', onUp);

            if (moved < 6 || moved >= max * 0.6) {
                setDragX(max);
                triggerSubmit();
                setTimeout(() => setDragX(0), 600);
            } else {
                setDragX(0);
            }
        };

        thumb.addEventListener('pointermove', onMove);
        thumb.addEventListener('pointerup', onUp);
        thumb.addEventListener('pointercancel', onUp);
    }

    return (
        <AuthLayout
            title={greeting}
            kicker={kicker}
            avatarFocus={focusField}
            topAction={
                <Link href="/register" className={textLink}>
                    Crear cuenta
                </Link>
            }
            footer={
                <>
                    ¿No tenés cuenta?{' '}
                    <Link href="/register" className={textLink}>
                        Creá una
                    </Link>
                </>
            }
        >
            <Form
                action="/login"
                method="post"
                resetOnError={['password']}
                onError={() => setPasswordLen(0)}
                className="flex flex-1 flex-col space-y-5"
            >
                {({ errors, processing }) => (
                    <>
                        <Field
                            name="email"
                            label="Correo"
                            type="email"
                            autoComplete="username"
                            placeholder="camila@redsur.com.ar"
                            error={errors.email}
                            onChange={(e) => setEmail(e.target.value)}
                            onFocus={() => setFocusField('email')}
                            onBlur={() => setFocusField(undefined)}
                        />
                        <Field
                            name="password"
                            label="Contraseña"
                            type="password"
                            autoComplete="current-password"
                            error={errors.password}
                            onChange={(e) => setPasswordLen(e.target.value.length)}
                            onFocus={() => setFocusField('password')}
                            onBlur={() => setFocusField(undefined)}
                        />
                        <div className="flex flex-wrap items-center justify-between gap-3 text-sm">
                            <YesNo name="remember" label="Recordarme" />
                            <Link href="/forgot-password" className={textLink}>
                                Olvidé mi contraseña
                            </Link>
                        </div>

                        <button ref={submitRef} type="submit" tabIndex={-1} disabled={processing} className="sr-only">
                            Ingresar
                        </button>

                        <div className="mt-auto pt-4 md:mt-2 md:pt-2">
                            <div
                                ref={trackRef}
                                data-disabled={processing || undefined}
                                className={`slider-track ${dragging ? 'is-dragging' : ''}`}
                                onPointerDown={(e) => onTrackPointerDown(e, processing)}
                            >
                                <span
                                    className="slider-fill"
                                    style={{ width: dragX > 0 ? `${dragX + thumbW + 4}px` : undefined }}
                                />
                                <span className="slider-label">
                                    {processing ? 'Ingresando…' : 'Deslizá o tocá para entrar'}
                                </span>
                                <button
                                    ref={thumbRef}
                                    type="button"
                                    disabled={processing}
                                    aria-label="Ingresar"
                                    className="slider-thumb"
                                    style={{ transform: dragX > 0 ? `translateX(${dragX}px)` : undefined }}
                                    onKeyDown={(e) => {
                                        if (e.key === 'Enter' || e.key === ' ') {
                                            e.preventDefault();
                                            triggerSubmit();
                                        }
                                    }}
                                >
                                    <svg
                                        width="20"
                                        height="20"
                                        viewBox="0 0 24 24"
                                        fill="none"
                                        stroke="currentColor"
                                        strokeWidth="2.1"
                                        strokeLinecap="round"
                                        strokeLinejoin="round"
                                        aria-hidden="true"
                                    >
                                        <path d="M5 12h14m-6-6 6 6-6 6" />
                                    </svg>
                                </button>
                            </div>
                        </div>
                    </>
                )}
            </Form>
        </AuthLayout>
    );
}
