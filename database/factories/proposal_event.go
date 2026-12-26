package factories

import (
	"time"

	"go.laravel.com/factory"

	"app/models"
)

var ProposalEvent = factory.New(func(_ *factory.Faker) models.ProposalEvent {
	return models.ProposalEvent{
		Type:       models.EventOpened,
		VisitHash:  "test-visit-hash",
		OccurredAt: time.Now(),
	}
})
