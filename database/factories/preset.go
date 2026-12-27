package factories

import (
	"go.laravel.com/date"
	"go.laravel.com/factory"

	"app/models"
)

var Preset = factory.New(func(fake *factory.Faker) models.Preset {
	return models.Preset{
		Competitor: "Mercado Pago" + fake.Unique().LastName(), Source: "Lista de precios de prueba",
		DatedOn: date.Of(fake.Now()), Active: true,
	}
})
