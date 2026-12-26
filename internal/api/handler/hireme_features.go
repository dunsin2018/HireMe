package handler

import "github.com/gofiber/fiber/v2"

// HireMeToday feature gates. These upstream surfaces are off by default in the
// HireMeToday fork until their legal/consent gates clear (see
// docs/hireme-feature-gates.md). A gated route answers 404, the same as a
// route that does not exist, and gated route groups are not mounted at all
// where mountRoutes can decide.
type hiremeFeatures struct {
	employerInbox            bool
	sponsoredClicks          bool
	paidPostingRemoval       bool
	gmailSecurityCode        bool
	standingConsentAutoApply bool
	talentRecruiterAccess    bool
}

func featuresFromConfig(cfg Config) hiremeFeatures {
	return hiremeFeatures{
		employerInbox:            cfg.FeatureEmployerInbox,
		sponsoredClicks:          cfg.FeatureSponsoredClicks,
		paidPostingRemoval:       cfg.FeaturePaidPostingRemoval,
		gmailSecurityCode:        cfg.FeatureGmailSecurityCode,
		standingConsentAutoApply: cfg.FeatureStandingConsentAutoApply,
		talentRecruiterAccess:    cfg.FeatureTalentRecruiterAccess,
	}
}

// gate refuses with 404 unless enabled.
func gate(enabled bool) fiber.Handler {
	return func(c *fiber.Ctx) error {
		if !enabled {
			return fiber.NewError(fiber.StatusNotFound, "not found")
		}
		return c.Next()
	}
}
