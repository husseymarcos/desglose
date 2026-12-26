package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var Plan = factory.New(func(fake *factory.Faker) models.Plan {
	return models.Plan{Name: "Plan " + fake.Unique().LastName(), Active: true}
})
