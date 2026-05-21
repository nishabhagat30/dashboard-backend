package usermgmt

import (
	"github.com/gofiber/fiber/v2"
	"github.com/youorg/event-backend/constants"
	"github.com/youorg/event-backend/server/fiberserver/middleware"
)

func RegisterRoutes(router fiber.Router, _ chan error) {
	adminOnly := middleware.RequireRoles(constants.ROLE_SUPER_ADMIN, constants.ROLE_EVENT_ADMIN)
	superOnly := middleware.RequireRoles(constants.ROLE_SUPER_ADMIN)

	router.Get("/",                        superOnly,  GetAllUsers)               // super admin sees everyone
	router.Get("/company/:company_id",     adminOnly,  GetUsersByCompany)          // admin sees own company users
	router.Post("/",                       adminOnly,  CreateUser)                 // admin creates user
	router.Get("/:user_id",                adminOnly,  GetUserByID)
	router.Put("/:user_id",                adminOnly,  UpdateUser)
	router.Delete("/:user_id",             adminOnly,  DeleteUser)
	router.Patch("/:user_id/role",         adminOnly,  UpdateUserRole)             // change role
	router.Patch("/:user_id/status",       adminOnly,  UpdateUserStatus)           // activate/deactivate
	router.Post("/:user_id/reset_password", adminOnly, ResetUserPassword)          // admin resets user password
}
