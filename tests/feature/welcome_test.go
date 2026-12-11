package feature_test

import (
	"testing"

	laravel "go.laravel.com"

	"app/tests"
)

func TestTheWelcomePageRenders(t *testing.T) {
	client := tests.New(t)

	client.Get("/").AssertOK().AssertInertia("Welcome").AssertProp("laravelVersion", laravel.Version)
}

func TestPrivacyPolicyIsPublic(t *testing.T) {
	client := tests.New(t)

	client.Get("/politica-de-privacidad").AssertOK().AssertInertia("PrivacyPolicy")
}
