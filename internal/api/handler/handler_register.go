package handler

import (
	"github.com/gofiber/fiber/v2"

	"github.com/strelov1/freehire/internal/ai/browsertools"
	"github.com/strelov1/freehire/internal/identity/auth"
	"github.com/strelov1/freehire/internal/platform/db"
)

// newAPI builds the shared API value and installs the middleware every route
// sits behind. Split from Register so handler.go stays under the file-size limit.
func newAPI(app *fiber.App, cfg Config, queries *db.Queries) *API {
	// S-03: refuse Content-Encoding before any route can decompress a bomb.
	app.Use(rejectEncodedBodies)
	a := &API{
		pool:         cfg.Pool,
		queries:      queries,
		issuer:       auth.NewIssuer(cfg.JWTSecret, cfg.JWTTTL),
		browserTools: browsertools.New(),
		features:     featuresFromConfig(cfg),
	}
	app.Use(externalCaller(cfg.AuthIntrospectionSecret))
	if cfg.APIUsage != nil {
		app.Use(countAPIUsage(cfg.APIUsage))
	}
	app.Get("/internal/auth/introspect", newAuthIntrospection(queries, a.issuer, cfg.AuthIntrospectionSecret))

	return a
}
