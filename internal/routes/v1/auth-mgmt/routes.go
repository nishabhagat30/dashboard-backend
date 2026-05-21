package authmgmt

import "github.com/gofiber/fiber/v2"

func RegisterRoutes(router fiber.Router, _ chan error) {
	router.Post("/login",           Login)
	router.Post("/admin/register",  AdminSelfRegister)
	router.Post("/refresh_token",   RefreshToken)
	router.Post("/change_password", ChangePassword)
	router.Post("/logout",          Logout)
}
