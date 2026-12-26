package handler

import "github.com/gofiber/fiber/v2"

// rawBodyWebhookPaths are the only routes exempt from rejectEncodedBodies.
// Both read c.Request().Body() (the bytes as received) and never call
// BodyParser/FormFile, so Fiber's decompression never runs for them and the
// provider signature covers exactly what arrived.
var rawBodyWebhookPaths = map[string]bool{
	"/api/v1/billing/stripe/webhook":     true,
	"/api/v1/billing/revenuecat/webhook": true,
}

// rejectEncodedBodies refuses any request carrying a Content-Encoding
// header before routing reaches a handler (S-03). Fiber's Ctx.Body()
// transparently decompresses chained layers with no ceiling on the
// decompressed size, while BodyLimit bounds only the wire bytes. No
// legitimate client of this API gzips request bodies, so the header is
// refused outright; "identity" means no encoding and passes.
func rejectEncodedBodies(c *fiber.Ctx) error {
	enc := c.Get(fiber.HeaderContentEncoding)
	if enc == "" || enc == "identity" || rawBodyWebhookPaths[c.Path()] {
		return c.Next()
	}
	return fiber.NewError(fiber.StatusUnsupportedMediaType, "encoded request bodies are not accepted")
}
