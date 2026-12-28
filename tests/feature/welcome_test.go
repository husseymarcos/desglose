package feature_test

import (
	"testing"

	"app/tests"
)

func TestTheWelcomePageRenders(t *testing.T) {
	client := tests.New(t)

	client.Get("/").AssertOK().AssertInertia("Welcome")
	client.Get("/up").AssertOK()
	client.Get("/design-system").AssertOK().AssertInertia("DesignSystem")
}
