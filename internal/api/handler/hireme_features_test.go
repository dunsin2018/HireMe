package handler

import (
	"context"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"
)

func TestHireMeFeatureGateDefaultsOff(t *testing.T) {
	if f := featuresFromConfig(Config{}); f.employerInbox || f.sponsoredClicks || f.paidPostingRemoval ||
		f.gmailSecurityCode || f.standingConsentAutoApply || f.talentRecruiterAccess {
		t.Fatal("a HireMeToday feature gate defaulted on")
	}
	app := fiber.New()
	app.Get("/gated", gate(false), func(c *fiber.Ctx) error { return c.SendStatus(fiber.StatusOK) })
	app.Get("/open", gate(true), func(c *fiber.Ctx) error { return c.SendStatus(fiber.StatusOK) })
	for path, want := range map[string]int{"/gated": fiber.StatusNotFound, "/open": fiber.StatusOK} {
		resp, err := app.Test(httptest.NewRequestWithContext(context.Background(), fiber.MethodGet, path, nil))
		if err != nil {
			t.Fatal(err)
		}
		_ = resp.Body.Close()
		if resp.StatusCode != want {
			t.Errorf("%s = %d, want %d", path, resp.StatusCode, want)
		}
	}
}
