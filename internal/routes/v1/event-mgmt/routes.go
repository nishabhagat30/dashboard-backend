package eventmgmt

import (
	"github.com/gofiber/fiber/v2"
	"github.com/youorg/event-backend/constants"
	"github.com/youorg/event-backend/server/fiberserver/middleware"
)

func RegisterRoutes(router fiber.Router, _ chan error) {
	adminOnly  := middleware.RequireRoles(constants.ROLE_SUPER_ADMIN, constants.ROLE_EVENT_ADMIN)
	allRoles   := middleware.RequireRoles(constants.ROLE_SUPER_ADMIN, constants.ROLE_EVENT_ADMIN, constants.ROLE_EVENT_USER)

	// Event CRUD — admin manages, users can read
	router.Get("/",                       allRoles,  GetAllEvents)
	router.Post("/",                      adminOnly, CreateEvent)
	router.Get("/:event_id",              allRoles,  GetEventByID)
	router.Put("/:event_id",              adminOnly, UpdateEvent)
	router.Delete("/:event_id",           adminOnly, DeleteEvent)
	router.Patch("/:event_id/status",     adminOnly, UpdateEventStatus)

	// Assignment — who is working at which event
	router.Get("/:event_id/users",                    adminOnly, GetAssignedUsers)
	router.Post("/:event_id/users",                   adminOnly, AssignUser)
	router.Delete("/:event_id/users/:user_id",        adminOnly, RemoveUser)

	// My events (for event.user)
	router.Get("/my/events", allRoles, GetMyEvents)
}
