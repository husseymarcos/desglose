export interface Workspace {
    id: number;
    name: string;
    logo_url: string | null;
    color: string;
    text_color: string;
}

export interface ProposalLineView {
    method_label: string;
    volume_label: string;
    current_label: string;
    proposed_label: string;
    savings_label: string;
    current_rate_label: string;
    proposed_rate_label: string;
}

export interface ProposalTotalsView {
    commission_current: string;
    commission_proposed: string;
    vat_current: string;
    vat_proposed: string;
    waiting_current?: string;
    waiting_proposed?: string;
    terminal_current: string;
    terminal_proposed: string;
    terminal_vat_current: string;
    terminal_vat_proposed: string;
    total_current: string;
    total_proposed: string;
}

// What the server spells out from a proposal snapshot (or a draft).
// Amounts arrive formatted; the page never recalculates.
export interface ProposalView {
    merchant_name: string;
    note: string | null;
    plan_name: string;
    situation_label: string;
    situation_detail: string;
    tax_label: string;
    vat_label: string;
    vat_note?: string;
    headline: string;
    headline_kind: 'saving' | 'same' | 'extra';
    monthly_label: string;
    annual_label: string;
    days_label: string;
    waiting_on: boolean;
    annual_rate_label: string | null;
    lines: ProposalLineView[];
    totals: ProposalTotalsView;
}

export interface ProposalSummary {
    id: number;
    merchant_name: string;
    status: string;
    status_label: string;
    tax_label: string;
    expires_at_label?: string;
    public_url: string | null;
    share_url: string | null;
    can_share: boolean;
    can_revoke: boolean;
    opens_count: number;
}

export interface ProposalListRow {
    id: number;
    merchant_name: string;
    status_label: string;
    monthly_label: string;
    updated_label: string;
    opens_count: number;
    activity_label: string;
}

export interface ProposalActivityItem {
    label: string;
    when_label: string;
}

export interface PlanOption {
    id: number;
    name: string;
    terminal_fee_cents: number;
}

export type Role = 'admin' | 'agent';

export const roleNames: Record<Role, string> = { admin: 'Admin', agent: 'Gestor' };
