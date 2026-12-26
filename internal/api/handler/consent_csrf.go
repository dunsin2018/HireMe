package handler

import "github.com/gofiber/fiber/v2"

// requireSameOriginConsent guards the two consent POSTs (MCP OAuth
// authorize, extension connect) against cross-origin submission (S-13).
// The global refuseCrossOriginCookieWrites already covers cookie-carrying
// writes; this makes the consent routes refuse on their own, using the
// same browser-origin allowlist verdict, so a forged "allow" cannot mint
// a grant or session token even if the global gate changes.
func (h *authHandlers) requireSameOriginConsent(c *fiber.Ctx) error {
	if err := h.checkSameOrigin(c); err != nil {
		return err
	}
	return c.Next()
}
