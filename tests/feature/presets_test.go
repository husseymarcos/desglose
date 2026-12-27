package feature_test

import (
	"fmt"
	"net/url"
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/model"

	"app/internal/rates"
	"app/models"
	"app/tests"
)

func presetFormForm(competitor, source, datedOn, fee string, rates ...func(url.Values)) url.Values {
	form := url.Values{
		"competitor": {competitor}, "source": {source}, "dated_on": {datedOn}, "terminal_fee": {fee},
	}
	for _, rate := range rates {
		rate(form)
	}
	return form
}

func TestAdminsCreateAndEditPresets(t *testing.T) {
	client := tests.New(t)
	tm := newTeam(client)
	admin := client.ActingAs(&tm.admin)
	today := date.Today(client.Context()).String()

	// Nothing comes preloaded, only suggested names.
	admin.Get(tm.path+"/presets/new").AssertOK().AssertInertia("PresetForm").
		AssertProp("competitor_suggestions.0", "Mercado Pago")
	client.ActingAs(&tm.agent).Get(tm.path+"/presets").AssertOK().AssertInertia("Presets").
		AssertPropCount("presets", 0)

	for field, form := range map[string]url.Values{
		"source":     presetFormForm("Mercado Pago", "", today, "0", creditRate("4,19")),
		"dated_on":   presetFormForm("Mercado Pago", "Lista de septiembre", "", "0", creditRate("4,19")),
		"competitor": presetFormForm("", "Lista de septiembre", today, "0", creditRate("4,19")),
		"rates":      presetFormForm("Mercado Pago", "Lista de septiembre", today, "0"),
	} {
		admin.Post(tm.path+"/presets", form).AssertInvalid(field)
	}
	future := date.Today(client.Context()).AddDays(1).String()
	admin.Post(tm.path+"/presets", presetFormForm("Mercado Pago", "Lista", future, "0", creditRate("4,19"))).
		AssertInvalid("dated_on")
	if count, _ := model.Query[models.Preset]().Count(client.Context()); count != 0 {
		t.Fatalf("invalid presets were saved: %d", count)
	}

	form := presetFormForm(" Mercado Pago ", "Lista de precios, septiembre de 2026", today, "8.000", func(form url.Values) {
		addRateForm(form, 0, "credit", 1, 10, "calendar", "5,19", "")
	}, func(form url.Values) {
		addRateForm(form, 1, "qr", 1, 0, "calendar", "1,2", "0,3")
	})
	admin.Post(tm.path+"/presets", form).AssertRedirect(tm.path + "/presets")

	preset, err := model.Query[models.Preset]().WhereEq("workspace_id", tm.workspace.ID).Sole(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if preset.Competitor != "Mercado Pago" || preset.Source != "Lista de precios, septiembre de 2026" ||
		preset.TerminalFeeCents != 800_000 || !preset.Active || preset.DatedOn.String() != today {
		t.Errorf("preset = %+v", preset)
	}
	rows, err := model.Query[models.Rate]().WhereEq("preset_id", preset.ID).OrderBy("id").Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 2 {
		t.Fatalf("preset rates = %d, want 2", len(rows))
	}
	if rows[0].Method != rates.Credit || rows[0].FeeBps != 519 || rows[0].PlanID != nil || *rows[0].PresetID != preset.ID {
		t.Errorf("credit preset rate = %+v", rows[0])
	}
	if rows[1].Method != rates.QR || rows[1].SettlementDays != 0 || rows[1].FeeBps != 120 || rows[1].FinancingBps != 30 {
		t.Errorf("qr preset rate = %+v", rows[1])
	}

	// Agents see it with its source and date; still fresh at 90 days.
	client.ActingAs(&tm.agent).Get(tm.path+"/presets").AssertOK().AssertInertia("Presets").
		AssertProp("presets.0.competitor", "Mercado Pago").
		AssertProp("presets.0.source", "Lista de precios, septiembre de 2026").
		AssertProp("presets.0.terminal_fee_label", "$ 8.000").
		AssertProp("presets.0.stale", false).
		AssertProp("presets.0.stale_warning", nil)
	client.Travel(90 * 24 * time.Hour)
	client.ActingAs(&tm.agent).Get(tm.path+"/presets").AssertOK().
		AssertProp("presets.0.stale", false)
	client.Travel(24 * time.Hour)
	stale := client.ActingAs(&tm.agent).Get(tm.path + "/presets").AssertOK()
	stale.AssertProp("presets.0.stale", true)
	stale.AssertProp("presets.0.stale_warning", "La fuente tiene 91 días (más de 90). Revisala antes de usarla.")
	editPath := fmt.Sprintf("%s/presets/%d/edit", tm.path, preset.ID)
	client.ActingAs(&tm.admin).Get(editPath).AssertOK().AssertInertia("PresetForm").
		AssertProp("preset.competitor", "Mercado Pago").
		AssertProp("preset.dated_on", today).
		AssertProp("stale_warning", "La fuente tiene 91 días (más de 90). Revisala antes de usarla.")

	// Editing replaces the rates and can refresh the date.
	newDate := date.Today(client.Context()).String()
	update := presetFormForm("Getnet", "Lista nueva", newDate, "0", func(form url.Values) {
		addRateForm(form, 0, "debit", 1, 1, "business", "1,00", "")
	})
	client.ActingAs(&tm.admin).Post(fmt.Sprintf("%s/presets/%d", tm.path, preset.ID), update).
		AssertRedirect(tm.path + "/presets")
	updated, err := model.Find[models.Preset](client.Context(), preset.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updated.Competitor != "Getnet" || updated.Source != "Lista nueva" || updated.TerminalFeeCents != 0 ||
		!updated.Active || updated.DatedOn.String() != newDate {
		t.Errorf("updated preset = %+v", updated)
	}
	rows, err = model.Query[models.Rate]().WhereEq("preset_id", preset.ID).Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1 || rows[0].Method != rates.Debit || *rows[0].PresetID != preset.ID {
		t.Errorf("updated preset rates = %+v", rows)
	}

	// Duplicate copies source, date and rates.
	client.ActingAs(&tm.admin).Post(fmt.Sprintf("%s/presets/%d/duplicate", tm.path, preset.ID), nil).
		AssertRedirectContains(tm.path + "/presets/")
	copies, err := model.Query[models.Preset]().WhereEq("workspace_id", tm.workspace.ID).OrderBy("id").Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(copies) != 2 || copies[1].Competitor != "Getnet (copia)" || copies[1].Source != "Lista nueva" ||
		copies[1].DatedOn != updated.DatedOn || !copies[1].Active {
		t.Fatalf("preset copies = %+v", copies)
	}
	copiedRates, err := model.Query[models.Rate]().WhereEq("preset_id", copies[1].ID).Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(copiedRates) != 1 || copiedRates[0].FeeBps != 100 || *copiedRates[0].PresetID != copies[1].ID {
		t.Errorf("copied preset rates = %+v", copiedRates)
	}

	// Archive keeps the row and its rates, and can be restored.
	client.ActingAs(&tm.admin).Post(fmt.Sprintf("%s/presets/%d/archive", tm.path, preset.ID), nil).
		AssertRedirect(tm.path + "/presets")
	archived, _ := model.Find[models.Preset](client.Context(), preset.ID)
	if archived.Active {
		t.Error("preset was not archived")
	}
	client.ActingAs(&tm.admin).Post(fmt.Sprintf("%s/presets/%d/restore", tm.path, preset.ID), nil)
	if restored, _ := model.Find[models.Preset](client.Context(), preset.ID); !restored.Active {
		t.Error("preset was not restored")
	}
}
