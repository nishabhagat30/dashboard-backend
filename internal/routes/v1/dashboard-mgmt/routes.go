package dashboardmgmt

import (
	"github.com/gofiber/fiber/v2"
	"github.com/youorg/event-backend/constants"
	"github.com/youorg/event-backend/server/fiberserver/middleware"
)

func RegisterRoutes(router fiber.Router, _ chan error) {
	adminOnly := middleware.RequireRoles(constants.ROLE_SUPER_ADMIN, constants.ROLE_EVENT_ADMIN)
	superOnly := middleware.RequireRoles(constants.ROLE_SUPER_ADMIN)

	// Global summary (super admin only)
	router.Get("/summary",                    superOnly,  GetGlobalSummary)

	// Company-scoped analytics (event admin of that company)
	router.Get("/company/:company_id/summary",          adminOnly, GetCompanySummary)
	router.Get("/company/:company_id/events/leads",     adminOnly, GetLeadCountPerEvent)
	router.Get("/company/:company_id/locations/leads",  adminOnly, GetLeadCountPerLocation)
	router.Get("/company/:company_id/leads/source",     adminOnly, GetLeadSourceBreakdown)
	router.Get("/company/:company_id/leads/daily",      adminOnly, GetLeadsByDay)
	router.Get("/company/:company_id/events/top",       adminOnly, GetTopEventsByLeads)
	router.Get("/company/:company_id/users/leads",      adminOnly, GetLeadCountPerUser)
	router.Get("/company/:company_id/events/status",    adminOnly, GetEventStatusSummary)
	router.Get("/company/:company_id/leads/recent",     adminOnly, GetRecentLeads)

	// Single event drill-down
	router.Get("/event/:event_id/leads/hourly", adminOnly, GetLeadsByHourForEvent)
}
