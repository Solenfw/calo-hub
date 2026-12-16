// Package router defines the application route table and the helper used to wire
// all HTTP handlers into a single chi router.
//
// The router is intentionally thin: it does not contain business logic itself,
// only the registration step that connects each handler to the correct URL
// pattern and shared middleware stack.
package router

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/cors"
)

// routable is the minimal interface an HTTP component must satisfy to be
// attached to the application router. This keeps the router generic and allows
// catalog and report handlers to register their routes without knowing about the
// concrete implementation of the other components.
type routable interface {
	RegisterRoutes(r chi.Router)
}

// HealthPath is the public liveness probe used by the hosting platform
// (Render's health check).
const HealthPath = "/healthz"

// health reports that the process is up. It deliberately does not check the
// database: if Postgres has a blip, restarting this process would not help.
func health(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	_, _ = w.Write([]byte(`{"status":"ok"}` + "\n"))
}

// authGate registers the public auth routes and supplies the middleware that
// guards every other route.
type authGate interface {
	routable
	RequireAuth(next http.Handler) http.Handler
}

// New builds a chi router: the auth routes are public and every handler in
// protected requires a logged-in session.
//
// allowedOrigins lists browser origins allowed to call the API directly with
// cookies. The frontend normally reaches the API through its own /api proxy
// (same origin), so this is usually empty and no CORS headers are sent.
func New(auth authGate, allowedOrigins []string, protected ...routable) chi.Router {
	r := chi.NewRouter()
	if len(allowedOrigins) > 0 {
		r.Use(cors.Handler(cors.Options{
			AllowedOrigins:   allowedOrigins,
			AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
			AllowedHeaders:   []string{"Accept", "Content-Type"},
			AllowCredentials: true,
			MaxAge:           300, // Maximum value not ignored by any of major browsers
		}))
	}

	r.Get(HealthPath, health)
	r.Head(HealthPath, health)

	auth.RegisterRoutes(r)
	r.Group(func(r chi.Router) {
		r.Use(auth.RequireAuth)
		for _, h := range protected {
			h.RegisterRoutes(r)
		}
	})

	return r
}
