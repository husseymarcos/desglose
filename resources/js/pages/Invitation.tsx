import { Form, Link } from '@inertiajs/react';

import { Field, primaryButton } from '../components/ui';
import WorkspaceMark from '../components/WorkspaceMark';
import AuthLayout from '../layouts/AuthLayout';
import type { Role, Workspace } from '../types';

interface Props {
    workspace: Workspace;
    email: string;
    role: Role;
    token: string;
    step: 'register' | 'login' | 'accept' | 'wrong_account';
}

export default function Invitation({ workspace, email, role, token, step }: Props) {
    const path = `/invitations/${token}`;

    return (
        <AuthLayout title={`Sumate a ${workspace.name}`}>
            <div className="flex items-center gap-3">
                <WorkspaceMark workspace={workspace} />
                <p className="min-w-0 text-sm text-muted wrap-anywhere">
                    Invitación para {email}
                    {role === 'admin' && ', como admin'}.
                </p>
            </div>

            {step === 'register' && (
                <Form
                    action={path}
                    method="post"
                    resetOnError={['password', 'password_confirmation']}
                    className="space-y-5"
                >
                    {({ errors, processing }) => (
                        <>
                            <input type="hidden" name="username" value={email} autoComplete="username" />
                            <Field name="name" label="Tu nombre" autoComplete="name" error={errors.name} />
                            <Field
                                name="password"
                                label="Contraseña (mínimo 8 caracteres)"
                                type="password"
                                autoComplete="new-password"
                                error={errors.password}
                            />
                            <Field
                                name="password_confirmation"
                                label="Repetí la contraseña"
                                type="password"
                                autoComplete="new-password"
                            />
                            <button type="submit" disabled={processing} className={`${primaryButton} w-full`}>
                                Crear cuenta y entrar
                            </button>
                        </>
                    )}
                </Form>
            )}

            {step === 'login' && (
                <>
                    <p>Ya tenés una cuenta con ese correo. Ingresá para aceptar.</p>
                    <Link href={`${path}/login`} className={`${primaryButton} w-full`}>
                        Ingresar
                    </Link>
                </>
            )}

            {step === 'accept' && (
                <Form action={path} method="post">
                    {({ processing }) => (
                        <button type="submit" disabled={processing} className={`${primaryButton} w-full`}>
                            Aceptar invitación
                        </button>
                    )}
                </Form>
            )}

            {step === 'wrong_account' && (
                <>
                    <p>Entraste con otra cuenta. Cerrá sesión y volvé a abrir el link del correo.</p>
                    <Link href="/logout" method="post" as="button" className={`${primaryButton} w-full`}>
                        Cerrar sesión
                    </Link>
                </>
            )}
        </AuthLayout>
    );
}
