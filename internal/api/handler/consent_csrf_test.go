package handler

import (
	"context"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v2"
)

func TestRequireSameOriginConsent(t *testing.T) {
	h := &authHandlers{browserOrigins: []string{"https://hiremetoday.ca"}}
	app := fiber.New(fiber.Config{ErrorHandler: RenderError})
	app.Post("/api/v1/oauth/authorize", h.requireSameOriginConsent, func(c *fiber.Ctx) error {
		return c.SendStatus(fiber.StatusOK)
	})
	cases := []struct {
		name    string
		headers map[string]string
		want    int
	}{
		{"cross-origin refused", map[string]string{"Origin": "https://attacker.example"}, fiber.StatusForbidden},
		{"same-site subdomain refused", map[string]string{"Origin": "https://evil.hiremetoday.ca", "Sec-Fetch-Site": "same-site"}, fiber.StatusForbidden},
		{"cross-site fetch metadata refused", map[string]string{"Sec-Fetch-Site": "cross-site"}, fiber.StatusForbidden},
		{"same-origin passes", map[string]string{"Origin": "https://hiremetoday.ca", "Sec-Fetch-Site": "same-origin"}, fiber.StatusOK},
		{"no browser headers passes", nil, fiber.StatusOK},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequestWithContext(context.Background(), fiber.MethodPost,
				"/api/v1/oauth/authorize", strings.NewReader("decision=allow"))
			req.Host = "hiremetoday.ca"
			req.Header.Set(fiber.HeaderContentType, fiber.MIMEApplicationForm)
			for k, v := range tc.headers {
				req.Header.Set(k, v)
			}
			resp, err := app.Test(req)
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = resp.Body.Close() }()
			if resp.StatusCode != tc.want {
				t.Fatalf("status = %d, want %d", resp.StatusCode, tc.want)
			}
		})
	}
}
