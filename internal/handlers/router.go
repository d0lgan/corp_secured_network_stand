package handlers

import (
	"time"

	"github.com/gofiber/fiber/v2"

	"corp_secured_network_stand/internal/middleware"
	"corp_secured_network_stand/internal/repository/db"
	"corp_secured_network_stand/internal/services"
	"corp_secured_network_stand/internal/services/auth"
	xraysvc "corp_secured_network_stand/internal/services/xray"
)

type Deps struct {
	Queries *db.Queries
	JWT     *auth.JWTService
	Auditor *services.Auditor
	Xray    *xraysvc.Service
}

func SetupRoutes(app *fiber.App, deps Deps) {
	api := app.Group("/api/v1")

	// public
	api.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"status": "ok",
			"time":   time.Now().UTC().Format(time.RFC3339),
		})
	})

	authH := NewAuthHandler(deps.Queries, deps.JWT, deps.Auditor)
	api.Post("/auth/login", authH.Login)

	// public subscription endpoint (NO JWT) — должен быть до auth-группы
	xrayH := NewXrayHandler(deps.Queries, deps.Xray, deps.Auditor)
	api.Get("/sub/:token", xrayH.PublicSubscription)

	// authenticated
	auth := api.Group("", middleware.JWTAuth(deps.JWT, deps.Queries))
	auth.Get("/auth/me", authH.Me)
	auth.Post("/auth/logout", authH.Logout)

	// users
	usersH := NewUsersHandler(deps.Queries, deps.Auditor)
	auth.Get("/users", middleware.RequireRole("admin"), usersH.List)
	auth.Post("/users", middleware.RequireRole("admin"), usersH.Create)
	auth.Get("/users/:id", usersH.Get) // ролевая логика внутри
	auth.Patch("/users/:id", middleware.RequireRole("admin"), usersH.Update)
	auth.Delete("/users/:id", middleware.RequireRole("admin"), usersH.Delete)

	// access requests
	accessH := NewAccessHandler(deps.Queries, deps.Auditor)
	auth.Post("/access-requests", accessH.Create)
	auth.Get("/access-requests", middleware.RequireRole("admin", "manager", "auditor"), accessH.List)
	auth.Post("/access-requests/:id/approve", middleware.RequireRole("admin", "manager"), accessH.Approve)
	auth.Post("/access-requests/:id/reject", middleware.RequireRole("admin", "manager"), accessH.Reject)

	// policies
	policiesH := NewPoliciesHandler(deps.Queries, deps.Auditor)
	auth.Get("/policies", middleware.RequireRole("admin", "manager", "auditor"), policiesH.List)
	auth.Post("/policies", middleware.RequireRole("admin"), policiesH.Create)
	auth.Patch("/policies/:id", middleware.RequireRole("admin"), policiesH.Update)

	// xray clients
	auth.Post("/xray/clients/issue/:user_id", middleware.RequireRole("admin"), xrayH.Issue)
	auth.Get("/xray/clients/me", xrayH.Me)
	auth.Get("/xray/clients", middleware.RequireRole("admin"), xrayH.List)
	auth.Post("/xray/clients/:id/revoke", middleware.RequireRole("admin"), xrayH.Revoke)
	auth.Get("/xray/clients/:id/url", xrayH.URL)
	auth.Get("/xray/clients/:id/qr", xrayH.QR)

	// audit
	auditH := NewAuditHandler(deps.Queries)
	auth.Get("/audit", middleware.RequireRole("admin", "auditor"), auditH.List)
}
