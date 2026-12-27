// Package proposals is the gestor's side of a proposal: starting a
// draft from a plan, seeing it, sharing it by WhatsApp, duplicating
// it to correct it, and giving its link de baja. Agents see only
// their own proposals; admins see every proposal in the workspace.
package proposals

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/config"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/web"

	"app/access"
	"app/activity"
	"app/internal/money"
	"app/internal/percent"
	"app/internal/proposalpdf"
	"app/internal/rateform"
	"app/internal/rates"
	"app/logos"
	"app/models"
	propsvc "app/proposals"
)

func service(r *web.Request) propsvc.Service {
	return propsvc.NewWithClock(func() time.Time { return date.Now(r) })
}

// load fetches the routed proposal inside the caller's visibility:
// their own as an agent, any of the workspace's as an admin. Anyone
// else gets the same 404 as a proposal that does not exist.
func load(a access.Access, r *web.Request) (models.Proposal, error) {
	query := access.Scoped[models.Proposal](a)
	if !a.Member.IsAdmin() {
		query = query.WhereEq("agent_member_id", a.Member.ID)
	}
	return query.FromRoute(r, "proposal")
}

type planOption struct {
	ID               int64  `json:"id"`
	Name             string `json:"name"`
	TerminalFeeCents int64  `json:"terminal_fee_cents"`
}

type presetOption struct {
	ID           int64            `json:"id"`
	Competitor   string           `json:"competitor"`
	Source       string           `json:"source"`
	DatedOnLabel string           `json:"dated_on_label"`
	TerminalFee  string           `json:"terminal_fee"`
	Stale        bool             `json:"stale"`
	StaleWarning *string          `json:"stale_warning"`
	Rates        []rateform.Draft `json:"rates"`
}

// initialForm is what ProposalCreate fills its form with, both for a new
// draft and when retaking a saved one.
type initialForm struct {
	MerchantName          string `json:"merchant_name"`
	TaxStatus             string `json:"tax_status"`
	PlanID                string `json:"plan_id"`
	Note                  string `json:"note"`
	Situation             string `json:"situation"`
	StatementMonth        string `json:"statement_month"`
	StatementVAT          string `json:"statement_vat"`
	PresetID              string `json:"preset_id"`
	CurrentSource         string `json:"current_source"`
	CurrentTerminalFee    string `json:"current_terminal_fee"`
	VolumeTotal           string `json:"volume_total"`
	MixDebit              string `json:"mix_debit"`
	MixCredit             string `json:"mix_credit"`
	MixQR                 string `json:"mix_qr"`
	FeeDebit              string `json:"fee_debit"`
	FeeCredit             string `json:"fee_credit"`
	FeeQR                 string `json:"fee_qr"`
	FinancingDebit        string `json:"financing_debit"`
	FinancingCredit       string `json:"financing_credit"`
	FinancingQR           string `json:"financing_qr"`
	DaysDebit             string `json:"days_debit"`
	DaysCredit            string `json:"days_credit"`
	DaysQR                string `json:"days_qr"`
	UnitDebit             string `json:"unit_debit"`
	UnitCredit            string `json:"unit_credit"`
	UnitQR                string `json:"unit_qr"`
	StatementVolumeDebit  string `json:"statement_volume_debit"`
	StatementVolumeCredit string `json:"statement_volume_credit"`
	StatementVolumeQR     string `json:"statement_volume_qr"`
	StatementChargeDebit  string `json:"statement_charge_debit"`
	StatementChargeCredit string `json:"statement_charge_credit"`
	StatementChargeQR     string `json:"statement_charge_qr"`
}

func newInitialForm(plans []planOption) initialForm {
	form := initialForm{
		TaxStatus: "monotributista", Situation: string(models.Estimated),
		StatementVAT: "with",
		DaysDebit:    "10", DaysCredit: "10", DaysQR: "10",
		UnitDebit: "calendar", UnitCredit: "calendar", UnitQR: "calendar",
	}
	if len(plans) > 0 {
		form.PlanID = strconv.FormatInt(plans[0].ID, 10)
	}
	return form
}

// draftForm reads every field as text so a half-filled preview never
// fails to bind: empty values become nil pointers and validation gives
// each field its own Spanish message.
type draftForm struct {
	MerchantName          *string `json:"merchant_name"`
	TaxStatus             *string `json:"tax_status"`
	PlanID                *string `json:"plan_id"`
	Note                  *string `json:"note"`
	Situation             *string `json:"situation"`
	StatementMonth        *string `json:"statement_month"`
	StatementVAT          *string `json:"statement_vat"`
	PresetID              *string `json:"preset_id"`
	CurrentSource         *string `json:"current_source"`
	CurrentTerminalFee    *string `json:"current_terminal_fee"`
	VolumeTotal           *string `json:"volume_total"`
	MixDebit              *string `json:"mix_debit"`
	MixCredit             *string `json:"mix_credit"`
	MixQR                 *string `json:"mix_qr"`
	FeeDebit              *string `json:"fee_debit"`
	FeeCredit             *string `json:"fee_credit"`
	FeeQR                 *string `json:"fee_qr"`
	FinancingDebit        *string `json:"financing_debit"`
	FinancingCredit       *string `json:"financing_credit"`
	FinancingQR           *string `json:"financing_qr"`
	DaysDebit             *string `json:"days_debit"`
	DaysCredit            *string `json:"days_credit"`
	DaysQR                *string `json:"days_qr"`
	UnitDebit             *string `json:"unit_debit"`
	UnitCredit            *string `json:"unit_credit"`
	UnitQR                *string `json:"unit_qr"`
	StatementVolumeDebit  *string `json:"statement_volume_debit"`
	StatementVolumeCredit *string `json:"statement_volume_credit"`
	StatementVolumeQR     *string `json:"statement_volume_qr"`
	StatementChargeDebit  *string `json:"statement_charge_debit"`
	StatementChargeCredit *string `json:"statement_charge_credit"`
	StatementChargeQR     *string `json:"statement_charge_qr"`
}

type previewResult struct {
	OK    bool          `json:"ok"`
	View  *propsvc.View `json:"view,omitempty"`
	Field string        `json:"field,omitempty"`
	Error string        `json:"error,omitempty"`
}

// Create shows the new-proposal form with its plans and active presets.
func Create(r *web.Request) *web.Response {
	a, err := access.Resolve(r)
	if err != nil {
		return web.Fail(err)
	}
	plans, presets, err := formOptions(r, a, nil)
	if err != nil {
		return web.Fail(err)
	}
	return a.Render(r, "ProposalCreate", inertia.Props{
		"plans": plans, "presets": presets,
		"initial": newInitialForm(plans), "proposal_id": nil,
	})
}

// Edit retakes a saved draft, with its plan even if it was archived.
func Edit(r *web.Request) *web.Response {
	a, err := access.Resolve(r)
	if err != nil {
		return web.Fail(err)
	}
	proposal, err := load(a, r)
	if err != nil {
		return web.Fail(err)
	}
	if !proposal.IsDraft() {
		return web.RedirectRoute("workspaces.proposals.show", "workspace", a.Workspace.ID, "proposal", proposal.ID).
			With("status", "Una propuesta compartida no se edita. Para corregirla, duplicá.")
	}
	plans, presets, err := formOptions(r, a, proposal.PlanID)
	if err != nil {
		return web.Fail(err)
	}
	return a.Render(r, "ProposalCreate", inertia.Props{
		"plans": plans, "presets": presets,
		"initial": formFromProposal(proposal), "proposal_id": proposal.ID,
	})
}

func formOptions(r *web.Request, a access.Access, includePlan *int64) ([]planOption, []presetOption, error) {
	plans, err := access.Scoped[models.Plan](a).WhereEq("active", true).OrderBy("name").OrderBy("id").Get(r)
	if err != nil {
		return nil, nil, err
	}
	options := make([]planOption, 0, len(plans))
	seen := map[int64]bool{}
	for _, plan := range plans {
		seen[plan.ID] = true
		options = append(options, planOption{plan.ID, plan.Name, plan.TerminalFeeCents})
	}
	if includePlan != nil && !seen[*includePlan] {
		plan, err := access.Scoped[models.Plan](a).WhereEq("id", *includePlan).First(r)
		if err == nil {
			options = append(options, planOption{plan.ID, plan.Name + " (archivado)", plan.TerminalFeeCents})
		} else if !db.IsNotFound(err) {
			return nil, nil, err
		}
	}

	found, err := access.Scoped[models.Preset](a).WhereEq("active", true).With("rates").
		OrderBy("competitor").OrderBy("id").Get(r)
	if err != nil {
		return nil, nil, err
	}
	today := date.Today(r)
	presets := make([]presetOption, 0, len(found))
	for _, preset := range found {
		option := presetOption{
			ID: preset.ID, Competitor: preset.Competitor, Source: preset.Source,
			DatedOnLabel: preset.DatedOn.Format("02/01/2006"),
			TerminalFee:  editablePesos(preset.TerminalFeeCents),
			Stale:        preset.StaleOn(today), Rates: rateform.Drafts(preset.Rates),
		}
		if warning := presetWarning(preset, today); warning != "" {
			option.StaleWarning = &warning
		}
		presets = append(presets, option)
	}
	return options, presets, nil
}

func presetWarning(preset models.Preset, today date.Date) string {
	if !preset.StaleOn(today) {
		return ""
	}
	age := -today.DaysUntil(preset.DatedOn)
	return fmt.Sprintf("La fuente tiene %d días (más de %d). Revisala antes de usarla.", age, models.PresetStaleDays)
}

// Store saves a new draft and goes to its detail, where the gestor sees
// the saving before sharing.
func Store(r *web.Request) *web.Response {
	a, err := access.Resolve(r)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Bind[draftForm]()
	if err != nil {
		return web.Invalid("proposal", "Revisá los datos e intentá de nuevo.")
	}
	in, invalid := buildDraftInput(r, a, form)
	if len(invalid) > 0 {
		return web.InvalidErrors(invalid)
	}
	var created models.Proposal
	err = db.Transaction(r, func(ctx context.Context) error {
		var err error
		created, err = service(r).CreateDraft(ctx, a.Workspace, a.Member, in)
		return err
	})
	if err != nil {
		return failDraft(err)
	}
	return web.RedirectRoute("workspaces.proposals.show", "workspace", a.Workspace.ID, "proposal", created.ID).
		With("status", "Guardamos el borrador.")
}

// Update saves changes to an editable draft. Shared proposals stay
// frozen and answer the same redirect as Edit.
func Update(r *web.Request) *web.Response {
	a, err := access.Resolve(r)
	if err != nil {
		return web.Fail(err)
	}
	proposal, err := load(a, r)
	if err != nil {
		return web.Fail(err)
	}
	if !proposal.IsDraft() {
		return web.Invalid("proposal", "Una propuesta compartida no se edita. Para corregirla, duplicá.")
	}
	form, err := r.Bind[draftForm]()
	if err != nil {
		return web.Invalid("proposal", "Revisá los datos e intentá de nuevo.")
	}
	in, invalid := buildDraftInput(r, a, form)
	if len(invalid) > 0 {
		return web.InvalidErrors(invalid)
	}
	err = db.Transaction(r, func(ctx context.Context) error {
		_, err := service(r).UpdateDraft(ctx, a.Workspace, proposal, in)
		return err
	})
	if err != nil {
		return failDraft(err)
	}
	return web.RedirectRoute("workspaces.proposals.show", "workspace", a.Workspace.ID, "proposal", proposal.ID).
		With("status", "Guardamos los cambios del borrador.")
}

// Preview computes the saving for the form as it is being edited. It
// never writes anything: the calculation runs on the server with the
// same engine the saved draft uses.
func Preview(r *web.Request) *web.Response {
	a, err := access.Resolve(r)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Bind[draftForm]()
	if err != nil {
		return web.JSON(previewResult{OK: false, Error: "Revisá los datos para calcular el ahorro."})
	}
	in, invalid := buildDraftInput(r, a, form)
	if len(invalid) > 0 {
		first := invalid[0]
		message := ""
		if len(first.Messages) > 0 {
			message = first.Messages[0]
		}
		return web.JSON(previewResult{OK: false, Field: first.Field, Error: message})
	}
	plan, err := access.Scoped[models.Plan](a).With("rates").WhereEq("id", in.PlanID).First(r)
	if db.IsNotFound(err) {
		return web.JSON(previewResult{OK: false, Field: "plan_id", Error: "Elegí un plan activo de tu red."})
	}
	if err != nil {
		return web.Fail(err)
	}
	input, err := propsvc.EngineInput(a.Workspace, plan, in)
	if err != nil {
		return web.JSON(previewResult{OK: false, Field: "proposal", Error: draftErrorMessage(err)})
	}
	res, err := rates.Compare(input)
	if err != nil {
		return web.JSON(previewResult{OK: false, Field: "proposal", Error: draftErrorMessage(err)})
	}
	snap := models.Snapshot{
		MerchantName: strings.TrimSpace(in.MerchantName), TaxStatus: in.TaxStatus,
		VATBps: input.VATBps, Situation: in.Situation, Note: strings.TrimSpace(in.Note),
		PlanName: plan.Name, AnnualRateBps: a.Workspace.ReferenceRateBps,
		Input: input, Result: res,
	}
	if in.Situation == models.Real {
		snap.StatementMonth = strings.TrimSpace(in.StatementMonth)
	} else {
		snap.CurrentSource = strings.TrimSpace(in.CurrentSource)
	}
	snap.StatementVAT = propsvc.StatementVAT(input)
	view := propsvc.BuildView(snap, res, false)
	return web.JSON(previewResult{OK: true, View: &view})
}

type methodInput struct {
	key       string
	method    rates.Method
	label     string
	mix       string
	fee       string
	financing string
	days      string
	unit      string
	volume    string
	charge    string
	feeField  string
	finField  string
	daysField string
	unitField string
	volField  string
	chgField  string
}

func formMethods(f draftForm) []methodInput {
	return []methodInput{
		{
			key: "debit", method: rates.Debit, label: "débito",
			mix: text(f.MixDebit), fee: text(f.FeeDebit), financing: text(f.FinancingDebit),
			days: text(f.DaysDebit), unit: text(f.UnitDebit),
			volume: text(f.StatementVolumeDebit), charge: text(f.StatementChargeDebit),
			feeField: "fee_debit", finField: "financing_debit", daysField: "days_debit",
			unitField: "unit_debit", volField: "statement_volume_debit", chgField: "statement_charge_debit",
		},
		{
			key: "credit", method: rates.Credit, label: "crédito en un pago",
			mix: text(f.MixCredit), fee: text(f.FeeCredit), financing: text(f.FinancingCredit),
			days: text(f.DaysCredit), unit: text(f.UnitCredit),
			volume: text(f.StatementVolumeCredit), charge: text(f.StatementChargeCredit),
			feeField: "fee_credit", finField: "financing_credit", daysField: "days_credit",
			unitField: "unit_credit", volField: "statement_volume_credit", chgField: "statement_charge_credit",
		},
		{
			key: "qr", method: rates.QR, label: "QR",
			mix: text(f.MixQR), fee: text(f.FeeQR), financing: text(f.FinancingQR),
			days: text(f.DaysQR), unit: text(f.UnitQR),
			volume: text(f.StatementVolumeQR), charge: text(f.StatementChargeQR),
			feeField: "fee_qr", finField: "financing_qr", daysField: "days_qr",
			unitField: "unit_qr", volField: "statement_volume_qr", chgField: "statement_charge_qr",
		},
	}
}

func buildDraftInput(r *web.Request, a access.Access, f draftForm) (propsvc.DraftInput, validation.Errors) {
	var invalid validation.Errors
	add := func(field, message string) { invalid.Add(field, message) }

	merchant := text(f.MerchantName)
	if merchant == "" {
		add("merchant_name", "Poné el nombre del comercio.")
	} else if len([]rune(merchant)) > 120 {
		add("merchant_name", "El nombre del comercio puede tener hasta 120 caracteres.")
	}
	tax := text(f.TaxStatus)
	if tax != string(rates.Monotributista) && tax != string(rates.Exempt) && tax != string(rates.ResponsableInscripto) {
		add("tax_status", "Elegí la condición fiscal.")
	}
	note := text(f.Note)
	if len([]rune(note)) > 1000 {
		add("note", "La nota puede tener hasta 1000 caracteres.")
	}
	situation := text(f.Situation)
	if situation == "" {
		situation = string(models.Estimated)
	}
	if situation != string(models.Estimated) && situation != string(models.Real) {
		add("situation", "Elegí cómo cargar la situación actual.")
	}

	planID, ok := parseInt64(text(f.PlanID))
	if !ok || planID <= 0 {
		add("plan_id", "Elegí un plan activo de tu red.")
	}
	in := propsvc.DraftInput{
		MerchantName: merchant, TaxStatus: rates.TaxStatus(tax),
		Situation: models.Situation(situation), Note: note, PlanID: planID,
	}

	if models.Situation(situation) == models.Real {
		buildRealSituation(r, f, &in, add, &invalid)
	} else {
		buildEstimatedSituation(r, a, f, &in, add, &invalid)
	}
	return in, invalid
}

func buildEstimatedSituation(r *web.Request, a access.Access, f draftForm, in *propsvc.DraftInput, add func(string, string), invalid *validation.Errors) {
	in.Situation = models.Estimated
	rows := formMethods(f)
	source := text(f.CurrentSource)
	if len([]rune(source)) > 160 {
		add("current_source", "La fuente puede tener hasta 160 caracteres.")
	}

	var preset *models.Preset
	if raw := text(f.PresetID); raw != "" {
		presetID, ok := parseInt64(raw)
		if !ok || presetID <= 0 {
			add("preset_id", "Elegí un preset activo de tu red.")
		} else {
			found, err := access.Scoped[models.Preset](a).WhereEq("id", presetID).WhereEq("active", true).With("rates").First(r)
			if db.IsNotFound(err) {
				add("preset_id", "Elegí un preset activo de tu red.")
			} else if err != nil {
				add("preset_id", "No pudimos leer el preset. Intentá de nuevo.")
			} else {
				preset = &found
			}
		}
	}
	if preset != nil {
		if source == "" {
			source = fmt.Sprintf("Preset %s · %s · %s", preset.Competitor, preset.Source, preset.DatedOn.Format("02/01/2006"))
		}
	}

	terminalRaw := text(f.CurrentTerminalFee)
	if terminalRaw == "" && preset != nil {
		in.Current.TerminalFee = preset.TerminalFeeCents
	} else {
		terminal, err := optionalPesos(terminalRaw)
		if err != nil || terminal > rates.MaxVolume {
			add("current_terminal_fee", "Ingresá el abono actual en pesos.")
		}
		in.Current.TerminalFee = terminal
	}

	volume, err := money.Parse(text(f.VolumeTotal))
	if err != nil || volume <= 0 || volume > rates.MaxVolume {
		add("volume_total", "Ingresá el volumen mensual en pesos, mayor que cero.")
	}

	mix := make([]int64, 0, len(rows))
	mixOK := true
	for _, row := range rows {
		bps, err := percent.Parse(row.mix)
		if err != nil {
			add("mix_"+row.key, "Ingresá un porcentaje válido.")
			mixOK = false
			continue
		}
		mix = append(mix, bps)
	}
	var parts []int64
	if mixOK && volume > 0 {
		var err error
		parts, err = rates.SplitVolume(volume, mix)
		if err != nil {
			add("mix_debit", "Los porcentajes del mix tienen que sumar 100%.")
		}
	}

	for i, row := range rows {
		if len(parts) != len(rows) || parts[i] == 0 {
			continue
		}
		feeRaw, financingRaw, daysRaw, unitRaw := row.fee, row.financing, row.days, row.unit
		var presetRate *models.Rate
		if preset != nil {
			presetRate = presetRateFor(*preset, row.method, 1)
			if presetRate != nil {
				if feeRaw == "" {
					feeRaw = percent.Format(presetRate.FeeBps)
				}
				if financingRaw == "" && presetRate.FinancingBps > 0 {
					financingRaw = percent.Format(presetRate.FinancingBps)
				}
				if daysRaw == "" {
					daysRaw = strconv.FormatInt(presetRate.SettlementDays, 10)
				}
				if unitRaw == "" {
					unitRaw = string(presetRate.SettlementUnit)
				}
			}
		}
		if feeRaw == "" {
			add(row.feeField, "Falta la tasa actual de "+row.label+".")
			continue
		}
		fee, err := percent.Parse(feeRaw)
		if err != nil || fee > 10_000 {
			add(row.feeField, "Ingresá la tasa actual de "+row.label+", en %, con coma si hace falta.")
			continue
		}
		var financing int64
		if financingRaw != "" {
			financing, err = percent.Parse(financingRaw)
			if err != nil || financing > 10_000 {
				add(row.finField, "Ingresá el costo financiero de "+row.label+", en %, con coma si hace falta.")
				continue
			}
		}
		days := int64(0)
		if daysRaw != "" {
			parsed, ok := parseInt64(daysRaw)
			if !ok || parsed < 0 || parsed > rates.MaxCalendarDays {
				add(row.daysField, "El plazo de "+row.label+" tiene que ser entre 0 y 365 días.")
				continue
			}
			days = parsed
		}
		unit := rates.DayUnit(unitRaw)
		if unit == "" {
			unit = rates.CalendarDays
		}
		if unit != rates.CalendarDays && unit != rates.BusinessDays {
			add(row.unitField, "Elegí días hábiles o corridos.")
			continue
		}
		settlement := rates.Settlement{Days: days, Unit: unit}
		if unit == rates.BusinessDays && settlement.Calendar() > rates.MaxCalendarDays {
			add(row.daysField, "En días hábiles, el plazo no puede superar 260 días.")
			continue
		}
		in.Current.Rates = append(in.Current.Rates, rates.Rate{
			Method: row.method, Installments: 1, Settlement: settlement,
			FeeBps: fee, FinancingBps: financing,
		})
		in.Lines = append(in.Lines, rates.Line{Method: row.method, Installments: 1, Volume: parts[i]})
	}
	if source == "" {
		add("current_source", "Contá de dónde salieron las tasas actuales.")
	}
	in.CurrentSource = source
}

func buildRealSituation(r *web.Request, f draftForm, in *propsvc.DraftInput, add func(string, string), invalid *validation.Errors) {
	in.Situation = models.Real
	month := text(f.StatementMonth)
	if month == "" {
		add("statement_month", "Poné el mes de la liquidación.")
	} else if len([]rune(month)) > 60 {
		add("statement_month", "El mes puede tener hasta 60 caracteres.")
	}
	in.StatementMonth = month

	includesVAT := true
	switch text(f.StatementVAT) {
	case "", "with":
		includesVAT = true
	case "without":
		includesVAT = false
	default:
		add("statement_vat", "Elegí si los importes incluyen IVA.")
	}

	terminal, err := optionalPesos(text(f.CurrentTerminalFee))
	if err != nil || terminal > rates.MaxVolume {
		add("current_terminal_fee", "Ingresá el abono actual en pesos.")
	}
	in.Current.TerminalFee = terminal

	rows := formMethods(f)
	anyVolume := false
	for _, row := range rows {
		volume := int64(0)
		if row.volume != "" {
			parsed, err := money.Parse(row.volume)
			if err != nil {
				add(row.volField, "Ingresá el volumen de "+row.label+" en pesos.")
				continue
			}
			volume = parsed
		}
		if volume <= 0 {
			continue
		}
		anyVolume = true
		if row.charge == "" {
			add(row.chgField, "Copiá la comisión en pesos de "+row.label+".")
			continue
		}
		chargeAmount, err := money.Parse(row.charge)
		if err != nil {
			add(row.chgField, "Ingresá la comisión en pesos de "+row.label+".")
			continue
		}
		days := int64(0)
		if row.days != "" {
			parsed, ok := parseInt64(row.days)
			if !ok || parsed < 0 || parsed > rates.MaxCalendarDays {
				add(row.daysField, "El plazo de "+row.label+" tiene que ser entre 0 y 365 días.")
				continue
			}
			days = parsed
		}
		unit := rates.DayUnit(row.unit)
		if unit == "" {
			unit = rates.CalendarDays
		}
		if unit != rates.CalendarDays && unit != rates.BusinessDays {
			add(row.unitField, "Elegí días hábiles o corridos.")
			continue
		}
		settlement := rates.Settlement{Days: days, Unit: unit}
		if unit == rates.BusinessDays && settlement.Calendar() > rates.MaxCalendarDays {
			add(row.daysField, "En días hábiles, el plazo no puede superar 260 días.")
			continue
		}
		in.Lines = append(in.Lines, rates.Line{
			Method: row.method, Installments: 1, Volume: volume,
			Charge: &rates.Charge{Amount: chargeAmount, IncludesVAT: includesVAT, Settlement: settlement},
		})
	}
	if !anyVolume {
		add("statement_volume_debit", "Cargá el volumen de al menos un medio de pago.")
	}
}

func presetRateFor(preset models.Preset, method rates.Method, installments int64) *models.Rate {
	var best *models.Rate
	for i := range preset.Rates {
		r := &preset.Rates[i]
		if r.Method != method || r.Installments != installments {
			continue
		}
		if best == nil || r.SettlementDays < best.SettlementDays {
			best = r
		}
	}
	return best
}

func formFromProposal(p models.Proposal) initialForm {
	form := newInitialForm(nil)
	form.MerchantName = p.MerchantName
	form.TaxStatus = string(p.TaxStatus)
	form.Situation = string(p.Situation)
	if p.PlanID != nil {
		form.PlanID = strconv.FormatInt(*p.PlanID, 10)
	}
	form.Note = deref(p.Note)
	form.StatementMonth = deref(p.StatementMonth)
	form.CurrentSource = deref(p.CurrentSource)
	input, err := p.DecodeInput()
	if err != nil {
		return form
	}
	form.CurrentTerminalFee = editablePesos(input.Current.TerminalFee)
	if vat := propsvc.StatementVAT(input); vat != nil {
		if *vat {
			form.StatementVAT = "with"
		} else {
			form.StatementVAT = "without"
		}
	}

	var total int64
	byMethod := map[rates.Method]rates.Line{}
	for _, line := range input.Lines {
		if line.Installments != 1 {
			continue
		}
		total += line.Volume
		if _, exists := byMethod[line.Method]; !exists {
			byMethod[line.Method] = line
		}
	}
	form.VolumeTotal = editablePesos(total)

	shares := map[rates.Method]string{}
	if total > 0 {
		var largest rates.Method
		var largestVolume int64
		for _, method := range []rates.Method{rates.Debit, rates.Credit, rates.QR} {
			volume := byMethod[method].Volume
			if volume > largestVolume {
				largestVolume = volume
				largest = method
			}
		}
		var assigned int64
		for _, method := range []rates.Method{rates.Debit, rates.Credit, rates.QR} {
			if method == largest {
				continue
			}
			bps := (byMethod[method].Volume*10_000 + total/2) / total
			assigned += bps
			shares[method] = percent.Format(bps)
		}
		shares[largest] = percent.Format(10_000 - assigned)
	}

	rateByMethod := map[rates.Method]rates.Rate{}
	for _, r := range input.Current.Rates {
		if r.Installments == 1 {
			rateByMethod[r.Method] = r
		}
	}

	setMethod := func(method rates.Method, mix, fee, fin, days, unit, vol, chg string) {
		switch method {
		case rates.Debit:
			form.MixDebit, form.FeeDebit, form.FinancingDebit, form.DaysDebit, form.UnitDebit = mix, fee, fin, days, unit
			form.StatementVolumeDebit, form.StatementChargeDebit = vol, chg
		case rates.Credit:
			form.MixCredit, form.FeeCredit, form.FinancingCredit, form.DaysCredit, form.UnitCredit = mix, fee, fin, days, unit
			form.StatementVolumeCredit, form.StatementChargeCredit = vol, chg
		case rates.QR:
			form.MixQR, form.FeeQR, form.FinancingQR, form.DaysQR, form.UnitQR = mix, fee, fin, days, unit
			form.StatementVolumeQR, form.StatementChargeQR = vol, chg
		}
	}

	for _, method := range []rates.Method{rates.Debit, rates.Credit, rates.QR} {
		line, hasLine := byMethod[method]
		rate, hasRate := rateByMethod[method]
		if p.Situation == models.Real {
			vol, chg := "", ""
			days, unit := "10", "calendar"
			if hasLine {
				vol = editablePesos(line.Volume)
				if line.Charge != nil {
					chg = editablePesos(line.Charge.Amount)
					days = strconv.FormatInt(line.Charge.Settlement.Days, 10)
					unit = string(line.Charge.Settlement.Unit)
				}
			}
			setMethod(method, "", "", "", days, unit, vol, chg)
			continue
		}
		mix := shares[method]
		fee, fin, days, unit := "", "", "10", "calendar"
		if hasRate {
			fee = percent.Format(rate.FeeBps)
			if rate.FinancingBps > 0 {
				fin = percent.Format(rate.FinancingBps)
			}
			days = strconv.FormatInt(rate.Settlement.Days, 10)
			unit = string(rate.Settlement.Unit)
		}
		setMethod(method, mix, fee, fin, days, unit, "", "")
	}
	return form
}

func text(p *string) string {
	if p == nil {
		return ""
	}
	return strings.TrimSpace(*p)
}

func parseInt64(raw string) (int64, bool) {
	n, err := strconv.ParseInt(strings.TrimSpace(raw), 10, 64)
	return n, err == nil
}

func editablePesos(cents int64) string {
	if cents == 0 {
		return ""
	}
	pesos := cents / 100
	frac := cents % 100
	if frac == 0 {
		return fmt.Sprintf("%d", pesos)
	}
	return fmt.Sprintf("%d,%02d", pesos, frac)
}

// failDraft turns a draft or share failure into the form field the
// gestor has to fix.
func failDraft(err error) *web.Response {
	if errors.Is(err, propsvc.ErrPlanNotFound) {
		return web.Invalid("plan_id", "Elegí un plan activo de tu red.")
	}
	var lineErr *rates.LineError
	if errors.As(err, &lineErr) {
		return web.Invalid("proposal", lineMessage(lineErr))
	}
	return web.Fail(err)
}

func draftErrorMessage(err error) string {
	var lineErr *rates.LineError
	if errors.As(err, &lineErr) {
		return lineMessage(lineErr)
	}
	return "Revisá los datos para calcular el ahorro."
}

func lineMessage(e *rates.LineError) string {
	method := map[rates.Method]string{
		rates.Debit: "débito", rates.Credit: "crédito", rates.QR: "QR",
	}[e.Method]
	what := method
	if e.Installments > 1 {
		what = fmt.Sprintf("%s en %d cuotas", method, e.Installments)
	}
	switch {
	case errors.Is(e.Err, rates.ErrMissingRate) && e.Side == rates.ProposedSide:
		return "Falta la tasa del plan para " + what + ". Pedile a un admin que la cargue en el plan."
	case errors.Is(e.Err, rates.ErrMissingRate):
		return "Falta la tasa actual de " + what + "."
	case errors.Is(e.Err, rates.ErrAmbiguousRate):
		return "Hay varias tasas para " + what + " con distinto plazo. Dejá una sola por medio y cuotas."
	case errors.Is(e.Err, rates.ErrInvalidCharge):
		return "La comisión de " + what + " no puede superar el volumen del mes."
	default:
		return "Revisá los datos de " + what + " e intentá de nuevo."
	}
}

type summary struct {
	ID             int64   `json:"id"`
	MerchantName   string  `json:"merchant_name"`
	Status         string  `json:"status"`
	StatusLabel    string  `json:"status_label"`
	TaxLabel       string  `json:"tax_label"`
	ExpiresAtLabel string  `json:"expires_at_label,omitempty"`
	PublicURL      *string `json:"public_url"`
	ShareURL       *string `json:"share_url"`
	CanShare       bool    `json:"can_share"`
	CanRevoke      bool    `json:"can_revoke"`
	OpensCount     int64   `json:"opens_count"`
}

type timelineItem struct {
	Label     string `json:"label"`
	WhenLabel string `json:"when_label"`
}

// timeline loads the proposal's activity newest first. The load() in
// Show already scoped the proposal to the caller, and this query is
// scoped to the workspace again, so counts never leak across agents.
func timeline(r *web.Request, a access.Access, proposal models.Proposal) ([]timelineItem, int64, error) {
	if !proposal.IsShared() {
		return []timelineItem{}, 0, nil
	}
	events, err := access.Scoped[models.ProposalEvent](a).
		WhereEq("proposal_id", proposal.ID).
		OrderByDesc("occurred_at").OrderByDesc("id").Get(r)
	if err != nil {
		return nil, 0, err
	}
	items := make([]timelineItem, 0, len(events))
	var opens int64
	for _, event := range events {
		if event.Type == models.EventOpened {
			opens++
		}
		items = append(items, timelineItem{
			Label:     activity.TypeLabel(event.Type),
			WhenLabel: propsvc.FormatDateTimeES(event.OccurredAt),
		})
	}
	return items, opens, nil
}

// Show is the gestor's view of one proposal: the frozen picture when
// shared, the live draft picture while it is a draft.
func Show(r *web.Request) *web.Response {
	a, err := access.Resolve(r)
	if err != nil {
		return web.Fail(err)
	}
	proposal, err := load(a, r)
	if err != nil {
		return web.Fail(err)
	}
	now := date.Now(r)

	out := summary{
		ID: proposal.ID, MerchantName: proposal.MerchantName, Status: string(proposal.Status),
		StatusLabel: propsvc.StatusLabel(proposal, now), TaxLabel: propsvc.TaxLabel(proposal.TaxStatus),
		CanShare:  !proposal.Revoked(),
		CanRevoke: proposal.IsShared() && !proposal.Revoked(),
	}
	if proposal.ExpiresAt != nil && proposal.IsShared() {
		out.ExpiresAtLabel = propsvc.FormatDateES(*proposal.ExpiresAt)
	}

	var view *propsvc.View
	var errorLabel string
	if proposal.IsShared() {
		snap, err := proposal.SnapshotFrom()
		if err != nil {
			return web.Fail(err)
		}
		v := propsvc.BuildView(snap, snap.Result, false)
		view = &v
		if !proposal.Revoked() && proposal.Token != nil {
			url := publicURL(r, *proposal.Token)
			out.PublicURL = &url
			share := propsvc.ShareURL(snap, url)
			out.ShareURL = &share
		}
	} else {
		input, err := proposal.DecodeInput()
		if err != nil {
			return web.Fail(err)
		}
		res, err := rates.Compare(input)
		if err != nil {
			errorLabel = "Este borrador quedó sin una tasa. Recargalo o borralo y empezá de nuevo."
		} else {
			snap := models.Snapshot{
				MerchantName: proposal.MerchantName, TaxStatus: proposal.TaxStatus, VATBps: proposal.VATBps,
				Situation: proposal.Situation, Note: deref(proposal.Note), Input: input, Result: res,
				PlanName: planName(r, proposal), AnnualRateBps: &input.AnnualRateBps,
			}
			if proposal.StatementMonth != nil {
				snap.StatementMonth = *proposal.StatementMonth
			}
			if proposal.CurrentSource != nil {
				snap.CurrentSource = *proposal.CurrentSource
			}
			snap.StatementVAT = propsvc.StatementVAT(input)
			v := propsvc.BuildView(snap, res, false)
			view = &v
		}
	}

	timelineItems, opens, err := timeline(r, a, proposal)
	if err != nil {
		return web.Fail(err)
	}
	out.OpensCount = opens

	return a.Render(r, "ProposalDetail", inertia.Props{
		"proposal":    out,
		"view":        view,
		"error_label": errorLabel,
		"activity":    timelineItems,
	})
}

// PDF downloads the one-page PDF of a shared proposal, inside the
// same visibility as Show. Drafts have no snapshot yet and revoked
// links are down: both answer 404.
func PDF(r *web.Request) *web.Response {
	a, err := access.Resolve(r)
	if err != nil {
		return web.Fail(err)
	}
	proposal, err := load(a, r)
	if err != nil {
		return web.Fail(err)
	}
	if !proposal.IsShared() || proposal.Revoked() || proposal.Token == nil {
		return web.Abort(http.StatusNotFound)
	}
	snap, err := proposal.SnapshotFrom()
	if err != nil {
		return web.Fail(err)
	}
	logoPNG, _ := logos.Bytes(r, snap.LogoPath)
	pdf := propsvc.BuildPDF(snap, propsvc.PDFMeta{
		SharedAt:  proposal.SharedAt,
		ExpiresAt: proposal.ExpiresAt,
		Expired:   proposal.ExpiredAt(date.Now(r)),
		PublicURL: publicURL(r, *proposal.Token),
		LogoPNG:   logoPNG,
	})
	return web.Attachment(proposalpdf.FileName(snap.MerchantName), bytes.NewReader(pdf))
}

// Share freezes the draft and sends the gestor to WhatsApp with the
// message written. Sharing again returns the same link and snapshot.
func Share(r *web.Request) *web.Response {
	a, err := access.Resolve(r)
	if err != nil {
		return web.Fail(err)
	}
	proposal, err := load(a, r)
	if err != nil {
		return web.Fail(err)
	}
	_, _, err = shareInTx(r, a, proposal)
	if errors.Is(err, propsvc.ErrRevoked) {
		return web.Invalid("proposal", "Esta propuesta está dada de baja. Duplicá para corregirla.")
	}
	if err != nil {
		return failDraft(err)
	}
	return web.RedirectRoute("workspaces.proposals.show", "workspace", a.Workspace.ID, "proposal", proposal.ID).
		With("status", "Compartimos la propuesta. Abrirá igual aunque cambies el plan, el logo o la TNA.")
}

func shareInTx(r *web.Request, a access.Access, proposal models.Proposal) (models.Proposal, models.Snapshot, error) {
	var out models.Proposal
	var snap models.Snapshot
	err := db.Transaction(r, func(ctx context.Context) error {
		var err error
		out, snap, err = service(r).Share(ctx, a.Workspace, proposal)
		return err
	})
	return out, snap, err
}

// Duplicate starts a new editable draft from this proposal.
func Duplicate(r *web.Request) *web.Response {
	a, err := access.Resolve(r)
	if err != nil {
		return web.Fail(err)
	}
	source, err := load(a, r)
	if err != nil {
		return web.Fail(err)
	}
	var created models.Proposal
	err = db.Transaction(r, func(ctx context.Context) error {
		var err error
		created, err = service(r).Duplicate(ctx, a.Workspace, a.Member, source)
		return err
	})
	if err != nil {
		return failDraft(err)
	}
	return web.RedirectRoute("workspaces.proposals.show", "workspace", a.Workspace.ID, "proposal", created.ID).
		With("status", "Duplicamos la propuesta como borrador.")
}

// Revoke gives the link de baja. The proposal stays on record for
// the gestor and its token answers 404.
func Revoke(r *web.Request) *web.Response {
	a, err := access.Resolve(r)
	if err != nil {
		return web.Fail(err)
	}
	proposal, err := load(a, r)
	if err != nil {
		return web.Fail(err)
	}
	err = db.Transaction(r, func(ctx context.Context) error {
		_, err := service(r).Revoke(ctx, a.Workspace.ID, proposal)
		return err
	})
	if errors.Is(err, propsvc.ErrNotShared) {
		return web.Invalid("proposal", "Solo se puede dar de baja una propuesta compartida.")
	}
	if err != nil {
		return web.Fail(err)
	}
	return web.RedirectRoute("workspaces.proposals.show", "workspace", a.Workspace.ID, "proposal", proposal.ID).
		With("status", "Dimos de baja la propuesta. El link ya no abre.")
}

func planName(ctx context.Context, p models.Proposal) string {
	if p.PlanID == nil {
		return ""
	}
	plan, err := model.Query[models.Plan]().WhereEq("workspace_id", p.WorkspaceID).WhereEq("id", *p.PlanID).First(ctx)
	if err != nil {
		return ""
	}
	return plan.Name
}

func optionalPesos(raw string) (int64, error) {
	if strings.TrimSpace(raw) == "" {
		return 0, nil
	}
	return money.Parse(raw)
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

// publicURL builds the merchant link from the configured app URL, or
// from the current request when none is configured. The domain is
// never written literally in code.
func publicURL(r *web.Request, token string) string {
	base := strings.TrimRight(config.From(r).App.URL, "/")
	if base == "" {
		base = r.Root()
	}
	return base + "/p/" + token
}
