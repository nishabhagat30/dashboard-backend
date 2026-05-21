package companymgmt

import (
	"github.com/gofiber/fiber/v2"
	"github.com/youorg/event-backend/constants"
	"github.com/youorg/event-backend/server/fiberserver/middleware"
)

func RegisterRoutes(router fiber.Router, _ chan error) {
	adminOnly := middleware.RequireRoles(constants.ROLE_SUPER_ADMIN, constants.ROLE_EVENT_ADMIN)

	// Company CRUD
	router.Get("/",              adminOnly, GetAllCompanies)
	router.Post("/",             adminOnly, CreateCompany)
	router.Get("/:company_id",   adminOnly, GetCompanyByID)
	router.Put("/:company_id",   adminOnly, UpdateCompany)
	router.Delete("/:company_id", adminOnly, DeleteCompany)
	router.Patch("/:company_id/status", adminOnly, UpdateCompanyStatus)

	// Location CRUD (nested under company context)
	router.Get("/:company_id/locations",              adminOnly, GetLocationsByCompany)
	router.Post("/:company_id/locations",             adminOnly, CreateLocation)
	router.Get("/:company_id/locations/:location_id", adminOnly, GetLocationByID)
	router.Put("/:company_id/locations/:location_id", adminOnly, UpdateLocation)
	router.Delete("/:company_id/locations/:location_id", adminOnly, DeleteLocation)
}
