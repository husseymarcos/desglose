package activity

import (
	"context"
	"errors"
	"log/slog"
	"testing"

	"app/models"
)

func TestTryRecordSwallowsCreateFailure(t *testing.T) {
	slog.SetDefault(slog.New(slog.DiscardHandler))
	svc := Service{create: func(context.Context, *models.ProposalEvent) error {
		return errors.New("boom")
	}}
	proposal := models.Proposal{WorkspaceID: 1, ID: 2}

	if err := svc.Record(context.Background(), proposal, models.EventWhatsApp, "hash"); err == nil {
		t.Error("Record = nil, want the create failure")
	}
	// Best-effort recording must not propagate the failure.
	svc.TryRecord(context.Background(), proposal, models.EventWhatsApp, "hash")
}

func TestOpenedNeedsAVisit(t *testing.T) {
	err := New().Record(context.Background(), models.Proposal{WorkspaceID: 1, ID: 2}, models.EventOpened, "")
	if !errors.Is(err, ErrNoVisit) {
		t.Errorf("err = %v, want ErrNoVisit", err)
	}
}

func TestTypeLabels(t *testing.T) {
	for typ, want := range map[models.ProposalEventType]string{
		models.EventOpened:    "Se abrió",
		models.EventSimulated: "Usó el simulador",
		models.EventPDF:       "Bajó el PDF",
		models.EventWhatsApp:  "Tocó WhatsApp",
	} {
		if got := TypeLabel(typ); got != want {
			t.Errorf("TypeLabel(%q) = %q, want %q", typ, got, want)
		}
	}
}
