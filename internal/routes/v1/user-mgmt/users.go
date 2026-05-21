package usermgmt

import (
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/youorg/event-backend/databases/sqlops"
	"github.com/youorg/event-backend/internal/gen/db"
	routeutils "github.com/youorg/event-backend/internal/routes/utils"
	l "github.com/youorg/event-backend/logger"
	"golang.org/x/crypto/bcrypt"
)

func GetAllUsers(c *fiber.Ctx) error {
	ctx, err := routeutils.SetupRoute(c, nil)
	if err != nil {
		return err
	}
	users, err := sqlops.Queries.GetAllUsers(ctx)
	if err != nil {
		l.SLogger.Errorf("GetAllUsers: %v", err)
		return routeutils.DefaultCustomStatusResponse(c, fiber.StatusInternalServerError, "Failed to fetch users")
	}
	return routeutils.SuccessResponse(c, "Users fetched", users)
}

func GetUsersByCompany(c *fiber.Ctx) error {
	ctx, err := routeutils.SetupRoute(c, nil)
	if err != nil {
		return err
	}
	var compID pgtype.UUID
	if err = compID.Scan(c.Params("company_id")); err != nil {
		return routeutils.DefaultCustomStatusResponse(c, fiber.StatusBadRequest, "Invalid company_id")
	}
	users, err := sqlops.Queries.GetUsersByCompanyID(ctx, compID)
	if err != nil {
		return routeutils.DefaultCustomStatusResponse(c, fiber.StatusInternalServerError, "Failed to fetch users")
	}
	return routeutils.SuccessResponse(c, "Users fetched", users)
}

func GetUserByID(c *fiber.Ctx) error {
	ctx, err := routeutils.SetupRoute(c, nil)
	if err != nil {
		return err
	}
	var userID pgtype.UUID
	if err = userID.Scan(c.Params("user_id")); err != nil {
		return routeutils.DefaultCustomStatusResponse(c, fiber.StatusBadRequest, "Invalid user_id")
	}
	user, err := sqlops.Queries.GetUserByID(ctx, userID)
	if err != nil {
		return routeutils.DefaultCustomStatusResponse(c, fiber.StatusNotFound, "User not found")
	}
	return routeutils.SuccessResponse(c, "User fetched", user)
}

func CreateUser(c *fiber.Ctx) error {
	var req CreateUserRequest
	ctx, err := routeutils.SetupRoute(c, &req)
	if err != nil {
		return err
	}

	// Unique checks
	count, _ := sqlops.Queries.CheckUserExists(ctx, req.UserName)
	if count > 0 {
		return routeutils.DefaultCustomStatusResponse(c, fiber.StatusConflict, "Username already taken")
	}
	if req.Email != "" {
		ec, _ := sqlops.Queries.CheckUserEmailExists(ctx, req.Email)
		if ec > 0 {
			return routeutils.DefaultCustomStatusResponse(c, fiber.StatusConflict, "Email already in use")
		}
	}

	hashed, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return routeutils.DefaultCustomStatusResponse(c, fiber.StatusInternalServerError, "Failed to hash password")
	}

	uid := uuid.New()
	var pgUID pgtype.UUID
	pgUID.Scan(uid.String())

	langPref := db.LanguagepreferencesEN
	if req.LanguagePreference == "HI" {
		langPref = db.LanguagepreferencesHI
	}

	roleName := db.RolenamesEventUser
	if req.RoleName == "event.admin" {
		roleName = db.RolenamesEventAdmin
	} else if req.RoleName == "super.admin" {
		roleName = db.RolenamesSuperAdmin
	}

	// Get admin's company_id from context if not super admin
	ctxCompanyID, _ := ctx.Value(interface{}("companyID")).(pgtype.UUID)
	companyID := req.CompanyID
	if !companyID.Valid {
		companyID = ctxCompanyID
	}

	// Get caller user_id as parent
	callerID, _ := ctx.Value(interface{}("userID")).(pgtype.UUID)

	_, err = sqlops.Queries.CreateUser(ctx, db.CreateUserParams{
		UserID:             pgUID,
		FirstName:          req.FirstName,
		LastName:           req.LastName,
		UserName:           req.UserName,
		Email:              pgtype.Text{String: req.Email, Valid: req.Email != ""},
		PhoneNumber:        pgtype.Text{String: req.PhoneNumber, Valid: req.PhoneNumber != ""},
		Password:           string(hashed),
		CompanyID:          companyID,
		LocationID:         req.LocationID,
		RoleName:           roleName,
		LanguagePreference: langPref,
		IsPasswordSet:      false,
		ParentUserID:       callerID,
	})
	if err != nil {
		l.SLogger.Errorf("CreateUser: %v", err)
		return routeutils.DefaultCustomStatusResponse(c, fiber.StatusInternalServerError, "Failed to create user")
	}

	return routeutils.CreatedResponse(c, "User created successfully", fiber.Map{
		"user_id":   uid.String(),
		"user_name": req.UserName,
	})
}

func UpdateUser(c *fiber.Ctx) error {
	var req UpdateUserRequest
	ctx, err := routeutils.SetupRoute(c, &req)
	if err != nil {
		return err
	}
	var userID pgtype.UUID
	if err = userID.Scan(c.Params("user_id")); err != nil {
		return routeutils.DefaultCustomStatusResponse(c, fiber.StatusBadRequest, "Invalid user_id")
	}

	langPref := db.LanguagepreferencesEN
	if req.LanguagePreference == "HI" {
		langPref = db.LanguagepreferencesHI
	}

	roleName := db.RolenamesEventUser
	if req.RoleName == "event.admin" {
		roleName = db.RolenamesEventAdmin
	}

	if err = sqlops.Queries.UpdateUser(ctx, db.UpdateUserParams{
		FirstName:          req.FirstName,
		LastName:           req.LastName,
		UserName:           req.UserName,
		Email:              pgtype.Text{String: req.Email, Valid: req.Email != ""},
		PhoneNumber:        pgtype.Text{String: req.PhoneNumber, Valid: req.PhoneNumber != ""},
		LocationID:         req.LocationID,
		RoleName:           roleName,
		LanguagePreference: langPref,
		UserID:             userID,
	}); err != nil {
		l.SLogger.Errorf("UpdateUser: %v", err)
		return routeutils.DefaultCustomStatusResponse(c, fiber.StatusInternalServerError, "Failed to update user")
	}
	return routeutils.SuccessResponse(c, "User updated", nil)
}

func UpdateUserRole(c *fiber.Ctx) error {
	var req UpdateUserRoleRequest
	ctx, err := routeutils.SetupRoute(c, &req)
	if err != nil {
		return err
	}
	var userID pgtype.UUID
	if err = userID.Scan(c.Params("user_id")); err != nil {
		return routeutils.DefaultCustomStatusResponse(c, fiber.StatusBadRequest, "Invalid user_id")
	}

	roleName := db.RolenamesEventUser
	if req.RoleName == "event.admin" {
		roleName = db.RolenamesEventAdmin
	} else if req.RoleName == "super.admin" {
		roleName = db.RolenamesSuperAdmin
	}

	if err = sqlops.Queries.UpdateUserRole(ctx, db.UpdateUserRoleParams{
		RoleName: roleName,
		UserID:   userID,
	}); err != nil {
		return routeutils.DefaultCustomStatusResponse(c, fiber.StatusInternalServerError, "Failed to update role")
	}
	return routeutils.SuccessResponse(c, "User role updated", nil)
}

func UpdateUserStatus(c *fiber.Ctx) error {
	var req UpdateUserStatusRequest
	ctx, err := routeutils.SetupRoute(c, &req)
	if err != nil {
		return err
	}
	var userID pgtype.UUID
	if err = userID.Scan(c.Params("user_id")); err != nil {
		return routeutils.DefaultCustomStatusResponse(c, fiber.StatusBadRequest, "Invalid user_id")
	}
	if err = sqlops.Queries.UpdateUserStatus(ctx, db.UpdateUserStatusParams{
		IsActive: req.IsActive,
		UserID:   userID,
	}); err != nil {
		return routeutils.DefaultCustomStatusResponse(c, fiber.StatusInternalServerError, "Failed to update status")
	}
	return routeutils.SuccessResponse(c, "User status updated", nil)
}

func DeleteUser(c *fiber.Ctx) error {
	ctx, err := routeutils.SetupRoute(c, nil)
	if err != nil {
		return err
	}
	var userID pgtype.UUID
	if err = userID.Scan(c.Params("user_id")); err != nil {
		return routeutils.DefaultCustomStatusResponse(c, fiber.StatusBadRequest, "Invalid user_id")
	}
	if err = sqlops.Queries.DeleteUser(ctx, userID); err != nil {
		return routeutils.DefaultCustomStatusResponse(c, fiber.StatusInternalServerError, "Failed to delete user")
	}
	return routeutils.SuccessResponse(c, "User deleted", nil)
}

func ResetUserPassword(c *fiber.Ctx) error {
	var req ResetPasswordRequest
	ctx, err := routeutils.SetupRoute(c, &req)
	if err != nil {
		return err
	}
	var userID pgtype.UUID
	if err = userID.Scan(c.Params("user_id")); err != nil {
		return routeutils.DefaultCustomStatusResponse(c, fiber.StatusBadRequest, "Invalid user_id")
	}
	hashed, err := bcrypt.GenerateFromPassword([]byte(req.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		return routeutils.DefaultCustomStatusResponse(c, fiber.StatusInternalServerError, "Failed to hash password")
	}
	if err = sqlops.Queries.ResetPassword(ctx, db.ResetPasswordParams{
		Password: string(hashed),
		UserID:   userID,
	}); err != nil {
		return routeutils.DefaultCustomStatusResponse(c, fiber.StatusInternalServerError, "Failed to reset password")
	}
	return routeutils.SuccessResponse(c, "Password reset successfully", nil)
}
