package handler

import (
	"bytes"
	"compress/gzip"
	"context"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"
)

func TestRejectEncodedBodies(t *testing.T) {
	app := fiber.New()
	app.Use(rejectEncodedBodies)
	app.Post("/api/v1/auth/login", func(c *fiber.Ctx) error { return c.SendStatus(fiber.StatusOK) })
	app.Post("/api/v1/billing/stripe/webhook", func(c *fiber.Ctx) error { return c.SendStatus(fiber.StatusOK) })
	var gz bytes.Buffer
	w := gzip.NewWriter(&gz)
	if _, err := w.Write(bytes.Repeat([]byte("a"), 1<<20)); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		name, path, encoding string
		body                 []byte
		want                 int
	}{
		{"gzipped login refused", "/api/v1/auth/login", "gzip", gz.Bytes(), fiber.StatusUnsupportedMediaType},
		{"chained refused", "/api/v1/auth/login", "gzip, gzip", gz.Bytes(), fiber.StatusUnsupportedMediaType},
		{"plain passes", "/api/v1/auth/login", "", []byte(`{}`), fiber.StatusOK},
		{"identity passes", "/api/v1/auth/login", "identity", []byte(`{}`), fiber.StatusOK},
		{"webhook exempt", "/api/v1/billing/stripe/webhook", "gzip", []byte(`{}`), fiber.StatusOK},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequestWithContext(context.Background(), fiber.MethodPost, tc.path, bytes.NewReader(tc.body))
			if tc.encoding != "" {
				req.Header.Set(fiber.HeaderContentEncoding, tc.encoding)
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
