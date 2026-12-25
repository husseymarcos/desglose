import AuthLayout from '../layouts/AuthLayout';

export default function InvitationGone() {
    return (
        <AuthLayout title="Esta invitación ya no sirve">
            <p className="text-muted">Venció, ya se usó o la anularon. Pedile otra a quien te invitó.</p>
        </AuthLayout>
    );
}
