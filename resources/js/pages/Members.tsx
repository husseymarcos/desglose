import { Form, Link, usePage } from '@inertiajs/react';

import { Field, primaryButton, textLink } from '../components/ui';
import WorkspaceLayout from '../layouts/WorkspaceLayout';
import { roleNames, type Role, type Workspace } from '../types';

interface Member {
    id: number;
    name: string;
    email: string;
    role: Role;
    whatsapp: string;
    active: boolean;
    is_you: boolean;
}

interface Invitation {
    id: number;
    email: string;
    role: Role;
    expired: boolean;
}

interface Props {
    members: Member[];
    invitations: Invitation[];
    invitation_days: number;
}

const row = 'flex flex-wrap items-center justify-between gap-x-4 px-4 py-3';
const list = 'mt-3 divide-y divide-muted/20 rounded-lg border border-muted/30 bg-white';
const rowAction = `${textLink} min-h-11 text-sm`;

export default function Members({ members, invitations, invitation_days: days }: Props) {
    const { workspace, errors } = usePage<{ workspace: Workspace }>().props;
    const base = `/w/${workspace.id}`;

    return (
        <WorkspaceLayout title="Gestores">
            {errors.active && (
                <p role="alert" className="text-sm text-danger">
                    {errors.active}
                </p>
            )}
            <section>
                <h2 className="text-lg font-semibold">En la red</h2>
                <ul className={list}>
                    {members.map((member) => (
                        <li key={member.id} className={row}>
                            <div className="min-w-0 wrap-anywhere">
                                <p className="font-medium">
                                    {member.name}
                                    {member.is_you && ' (vos)'}
                                </p>
                                <p className="text-sm text-muted">{member.email}</p>
                                <p className="text-sm text-muted">
                                    {roleNames[member.role]} · {member.whatsapp || 'Sin WhatsApp'}
                                    {!member.active && ' · Desactivado'}
                                </p>
                            </div>
                            {!member.is_you && (
                                <Link
                                    href={`${base}/members/${member.id}`}
                                    method="patch"
                                    data={{ active: !member.active }}
                                    as="button"
                                    preserveScroll
                                    aria-label={`${member.active ? 'Desactivar' : 'Reactivar'} a ${member.name}`}
                                    className={rowAction}
                                >
                                    {member.active ? 'Desactivar' : 'Reactivar'}
                                </Link>
                            )}
                        </li>
                    ))}
                </ul>
                <p className="mt-2 text-sm text-muted">
                    Al desactivar a alguien pierde el acceso. Sus propuestas quedan.
                </p>
            </section>

            {invitations.length > 0 && (
                <section>
                    <h2 className="text-lg font-semibold">Invitaciones pendientes</h2>
                    <ul className={list}>
                        {invitations.map((invitation) => (
                            <li key={invitation.id} className={row}>
                                <div className="min-w-0 wrap-anywhere">
                                    <p className="font-medium">{invitation.email}</p>
                                    <p className="text-sm text-muted">
                                        {roleNames[invitation.role]}
                                        {invitation.expired && ' · Vencida'}
                                    </p>
                                </div>
                                <Link
                                    href={`${base}/invitations/${invitation.id}`}
                                    method="delete"
                                    as="button"
                                    preserveScroll
                                    aria-label={`Anular la invitación a ${invitation.email}`}
                                    className={rowAction}
                                >
                                    Anular
                                </Link>
                            </li>
                        ))}
                    </ul>
                </section>
            )}

            <section>
                <h2 className="text-lg font-semibold">Invitar</h2>
                <Form
                    action={`${base}/invitations`}
                    method="post"
                    options={{ preserveScroll: true }}
                    resetOnSuccess
                    className="mt-3 max-w-md space-y-5"
                >
                    {({ errors: invalid, processing }) => (
                        <>
                            <Field
                                name="email"
                                label="Correo"
                                type="email"
                                autoComplete="off"
                                hint={`Le mandamos un link que vence en ${days} días. Si ya lo invitaste, el anterior deja de andar.`}
                                error={invalid.email}
                            />
                            <fieldset>
                                <legend className="text-sm font-medium">Rol</legend>
                                {(['agent', 'admin'] as const).map((role) => (
                                    <label key={role} className="flex min-h-11 items-center gap-3">
                                        <input
                                            type="radio"
                                            name="role"
                                            value={role}
                                            defaultChecked={role === 'agent'}
                                            className="size-5 accent-brand"
                                        />
                                        <span>
                                            {roleNames[role]}
                                            <span className="text-sm text-muted">
                                                {role === 'agent' ? ' · arma sus propuestas' : ' · maneja toda la red'}
                                            </span>
                                        </span>
                                    </label>
                                ))}
                                {invalid.role && <p className="text-sm text-danger">{invalid.role}</p>}
                            </fieldset>
                            <button type="submit" disabled={processing} className={primaryButton}>
                                Mandar invitación
                            </button>
                        </>
                    )}
                </Form>
            </section>
        </WorkspaceLayout>
    );
}
