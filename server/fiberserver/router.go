package fiberserver

import (
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/compress"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/helmet"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/gofiber/fiber/v2/middleware/requestid"
	"github.com/youorg/event-backend/constants"
	healthcheck "github.com/youorg/event-backend/internal/routes/healthcheck"
	authmgmt "github.com/youorg/event-backend/internal/routes/v1/auth-mgmt"
	companymgmt "github.com/youorg/event-backend/internal/routes/v1/company-mgmt"
	dashboardmgmt "github.com/youorg/event-backend/internal/routes/v1/dashboard-mgmt"
	eventmgmt "github.com/youorg/event-backend/internal/routes/v1/event-mgmt"
	leadmgmt "github.com/youorg/event-backend/internal/routes/v1/lead-mgmt"
	usermgmt "github.com/youorg/event-backend/internal/routes/v1/user-mgmt"
	"github.com/youorg/event-backend/server/fiberserver/middleware"
)

func ConfigureFiberRouter(app *fiber.App, errCh chan error) {
	// Global middleware
	app.Use(cors.New(cors.Config{
		AllowOriginsFunc: func(origin string) bool { return true },
		AllowCredentials: true,
	}))
	app.Use(recover.New())
	app.Use(requestid.New())
	app.Use(helmet.New())
	app.Use(middleware.JwtMiddleware())
	app.Use(compress.New(compress.Config{
		Level: compress.LevelBestCompression,
	}))

	// Health check (public)
	app.Get(constants.HEALTHCHECK_PATH, healthcheck.HealthCheck)

	// Versioned API group
	v1 := app.Group("/api/v1")

	// Auth  — /api/v1/auth/...
	authRouter := v1.Group("/auth")
	authmgmt.RegisterRoutes(authRouter, errCh)

	// Companies  — /api/v1/companies/...
	companyRouter := v1.Group("/companies")
	companymgmt.RegisterRoutes(companyRouter, errCh)

	// Users  — /api/v1/users/...
	userRouter := v1.Group("/users")
	usermgmt.RegisterRoutes(userRouter, errCh)

	// Events  — /api/v1/events/...
	eventRouter := v1.Group("/events")
	eventmgmt.RegisterRoutes(eventRouter, errCh)

	// Leads  — /api/v1/leads/...
	leadRouter := v1.Group("/leads")
	leadmgmt.RegisterRoutes(leadRouter, errCh)

	// Dashboard  — /api/v1/dashboard/...
	dashboardRouter := v1.Group("/dashboard")
	dashboardmgmt.RegisterRoutes(dashboardRouter, errCh)
}
