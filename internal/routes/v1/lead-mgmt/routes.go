package leadmgmt

import (
	"github.com/gofiber/fiber/v2"
	"github.com/youorg/event-backend/constants"
	"github.com/youorg/event-backend/server/fiberserver/middleware"
)

func RegisterRoutes(router fiber.Router, _ chan error) {
	allRoles  := middleware.RequireRoles(constants.ROLE_SUPER_ADMIN, constants.ROLE_EVENT_ADMIN, constants.ROLE_EVENT_USER)
	adminOnly := middleware.RequireRoles(constants.ROLE_SUPER_ADMIN, constants.ROLE_EVENT_ADMIN)

	router.Post("/",                        allRoles,  CreateLead)           // any field user can capture a lead
	router.Get("/event/:event_id",          allRoles,  GetLeadsByEvent)
	router.Get("/company/:company_id",      adminOnly, GetLeadsByCompany)
	router.Get("/me",                       allRoles,  GetMyLeads)           // leads captured by calling user
	router.Get("/:lead_id",                 allRoles,  GetLeadByID)
	router.Put("/:lead_id",                 allRoles,  UpdateLead)
	router.Delete("/:lead_id",              adminOnly, DeleteLead)

	// Supabase file upload endpoints (boilerplate — hook into storage.UploadFile)
	router.Post("/upload/voice_note",    allRoles, UploadVoiceNote)
	router.Post("/upload/visiting_card", allRoles, UploadVisitingCard)
	router.Post("/upload/qr_image",      allRoles, UploadQRImage)
}
