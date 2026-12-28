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
    ticket: {
        plan: string;
        estimated: boolean;
        current: string;
        proposed: string;
        days: string;
        lines: { method: string; savings: string }[];
    } | null;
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

export interface RateView {
    method: string;
    installments: number;
    settlement_days: number;
    settlement_unit: string;
    method_label: string;
    settlement_label: string;
    fee_label: string;
    financing_label: string;
}

export interface RateDraft {
    method: string;
    installments: string;
    settlement_days: string;
    settlement_unit: string;
    fee: string;
    financing: string;
}

export interface PlanRow {
    id: number;
    name: string;
    terminal_fee_label: string;
    active: boolean;
    rates: RateView[];
}

export interface PlanEdit {
    id: number;
    name: string;
    terminal_fee: string;
}

export interface PresetRow {
    id: number;
    competitor: string;
    terminal_fee_label: string;
    source: string;
    dated_on_label: string;
    active: boolean;
    stale: boolean;
    stale_warning: string | null;
    rates: RateView[];
}

export interface PresetEdit {
    id: number;
    competitor: string;
    terminal_fee: string;
    source: string;
    dated_on: string;
}

export interface PresetOption {
    id: number;
    competitor: string;
    source: string;
    dated_on_label: string;
    terminal_fee: string;
    stale: boolean;
    stale_warning: string | null;
    rates: RateDraft[];
}

export interface ProposalInitialForm {
    merchant_name: string;
    tax_status: string;
    plan_id: string;
    note: string;
    situation: string;
    statement_month: string;
    statement_vat: string;
    preset_id: string;
    current_source: string;
    current_terminal_fee: string;
    volume_total: string;
    mix_debit: string;
    mix_credit: string;
    mix_qr: string;
    fee_debit: string;
    fee_credit: string;
    fee_qr: string;
    financing_debit: string;
    financing_credit: string;
    financing_qr: string;
    days_debit: string;
    days_credit: string;
    days_qr: string;
    unit_debit: string;
    unit_credit: string;
    unit_qr: string;
    statement_volume_debit: string;
    statement_volume_credit: string;
    statement_volume_qr: string;
    statement_charge_debit: string;
    statement_charge_credit: string;
    statement_charge_qr: string;
}

export interface PreviewResult {
    ok: boolean;
    view?: ProposalView;
    field?: string;
    error?: string;
}

export interface SimulatorLine {
    key: string;
    method: string;
    installments: number;
    label: string;
    mix_bps: number;
    mix_label: string;
}

export interface SimulatorData {
    lines: SimulatorLine[];
    volume_input: string;
    volume_label: string;
    deduced: boolean;
    deduced_notice?: string;
}

export interface SimulateResult {
    ok: boolean;
    view?: ProposalView;
    deduced: boolean;
    deduced_notice?: string;
    field?: string;
    error?: string;
}
