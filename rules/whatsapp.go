// Package rules holds the validation rules that several forms share.
package rules

import (
	"context"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	"app/internal/phone"
)

// Whatsapp accepts any number that phone can turn into its international form.
var Whatsapp = rule.Func(func(_ context.Context, field validation.Field) error {
	if _, _, err := phone.ParseOptional(field.String()); err != nil {
		return field.Fail("Ingresá un WhatsApp con código de área, por ejemplo 11 5555 0142.")
	}
	return nil
})
