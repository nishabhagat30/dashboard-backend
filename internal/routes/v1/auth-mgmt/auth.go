package authmgmt

import (
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/youorg/event-backend/databases/sqlops"
	"github.com/youorg/event-backend/internal/gen/db"
	routeutils "github.com/youorg/event-backend/internal/routes/utils"
	l "github.com/youorg/event-backend/logger"
	"golang.org/x/crypto/bcrypt"
)

// Login handles POST /api/v1/auth/login
func Login(c *fiber.Ctx) error {
	var req LoginRequest
	ctx, err := routeutils.SetupRoute(c, &req)
	if err != nil {
		return err
	}

	user, err := sqlops.Queries.AuthenticateUser(ctx, req.UserName)
	if err != nil {
		l.SLogger.Errorf("User not found: %s — %v", req.UserName, err)
		return routeutils.DefaultCustomStatusResponse(c, fiber.StatusUnauthorized, "Invalid credentials")
	}

	if err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)); err != nil {
		l.SLogger.Errorf("Invalid password for user: %s", req.UserName)
		return routeutils.DefaultCustomStatusResponse(c, fiber.StatusUnauthorized, "Invalid credentials")
	}

	accessToken, err := routeutils.GenerateJwtToken(user)
	if err != nil {
		return routeutils.DefaultCustomStatusResponse(c, fiber.StatusInternalServerError, "Failed to generate access token")
	}

	refreshToken, err := routeutils.GenerateRefreshToken(user, 7*24*time.Hour)
	if err != nil {
		return routeutils.DefaultCustomStatusResponse(c, fiber.StatusInternalServerError, "Failed to generate refresh token")
	}

	return routeutils.SuccessResponse(c, "Login successful", fiber.Map{
		"access_token":     accessToken,
		"refresh_token":    refreshToken,
		"user_name":        user.UserName,
		"first_name":       user.FirstName,
		"last_name":        user.LastName,
		"role_name":        user.RoleName,
		"company_id":       user.CompanyID,
		"company_name":     user.CompanyName,
		"is_password_set":  user.IsPasswordSet,
	})
}

// AdminSelfRegister handles POST /api/v1/auth/admin/register
// Creates a new Company + event.admin user in one shot.
func AdminSelfRegister(c *fiber.Ctx) error {
	var req AdminRegisterRequest
	ctx, err := routeutils.SetupRoute(c, &req)
	if err != nil {
		return err
	}

	// Check username uniqueness
	count, err := sqlops.Queries.CheckUserExists(ctx, req.UserName)
	if err != nil {
		return routeutils.DefaultCustomStatusResponse(c, fiber.StatusInternalServerError, "Database error")
	}
	if count > 0 {
		return routeutils.DefaultCustomStatusResponse(c, fiber.StatusConflict, "Username already taken")
	}

	// Check company name uniqueness
	compCount, err := sqlops.Queries.CheckCompanyNameExists(ctx, req.CompanyName)
	if err != nil {
		return routeutils.DefaultCustomStatusResponse(c, fiber.StatusInternalServerError, "Database error")
	}
	if compCount > 0 {
		return routeutils.DefaultCustomStatusResponse(c, fiber.StatusConflict, "Company name already registered")
	}

	// Create company
	companyID, err := sqlops.Queries.CreateCompany(ctx, db.CreateCompanyParams{
		CompanyName: req.CompanyName,
		DisplayName: req.DisplayName,
	})
	if err != nil {
		l.SLogger.Errorf("CreateCompany error: %v", err)
		return routeutils.DefaultCustomStatusResponse(c, fiber.StatusInternalServerError, "Failed to create company")
	}

	// Hash password
	hashed, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return routeutils.DefaultCustomStatusResponse(c, fiber.StatusInternalServerError, "Failed to hash password")
	}

	userID := uuid.New()
	var pgUserID pgtype.UUID
	pgUserID.Scan(userID.String())

	var pgPhone pgtype.Text
	if req.PhoneNumber != "" {
		pgPhone = pgtype.Text{String: req.PhoneNumber, Valid: true}
	}

	_, err = sqlops.Queries.CreateUser(ctx, db.CreateUserParams{
		UserID:             pgUserID,
		FirstName:          req.FirstName,
		LastName:           req.LastName,
		UserName:           req.UserName,
		Email:              pgtype.Text{String: req.Email, Valid: true},
		PhoneNumber:        pgPhone,
		Password:           string(hashed),
		CompanyID:          companyID,
		RoleName:           db.RolenamesEventAdmin,
		IsPasswordSet:      true,
	})
	if err != nil {
		l.SLogger.Errorf("CreateUser error: %v", err)
		return routeutils.DefaultCustomStatusResponse(c, fiber.StatusInternalServerError, "Failed to create admin user")
	}

	return routeutils.CreatedResponse(c, "Admin registered successfully", fiber.Map{
		"user_name":   req.UserName,
		"company_id":  companyID,
		"role":        "event.admin",
	})
}

// ChangePassword handles POST /api/v1/auth/change_password
func ChangePassword(c *fiber.Ctx) error {
	var req ChangePasswordRequest
	ctx, err := routeutils.SetupRoute(c, &req)
	if err != nil {
		return err
	}

	userID, ok := ctx.Value(interface{}("userID")).(pgtype.UUID)
	if !ok {
		return routeutils.DefaultCustomStatusResponse(c, fiber.StatusUnauthorized, "Unauthorized")
	}

	// Fetch current password
	userName, ok2 := ctx.Value(interface{}("userName")).(string)
	if !ok2 {
		return routeutils.DefaultCustomStatusResponse(c, fiber.StatusUnauthorized, "Unauthorized")
	}

	row, err := sqlops.Queries.GetUserByUserName(ctx, userName)
	if err != nil {
		return routeutils.DefaultCustomStatusResponse(c, fiber.StatusNotFound, "User not found")
	}

	if err = bcrypt.CompareHashAndPassword([]byte(row.Password), []byte(req.OldPassword)); err != nil {
		return routeutils.DefaultCustomStatusResponse(c, fiber.StatusUnauthorized, "Old password is incorrect")
	}

	newHash, err := bcrypt.GenerateFromPassword([]byte(req.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		return routeutils.DefaultCustomStatusResponse(c, fiber.StatusInternalServerError, "Failed to hash password")
	}

	if err = sqlops.Queries.ChangePassword(ctx, db.ChangePasswordParams{
		Password: string(newHash),
		UserID:   userID,
	}); err != nil {
		return routeutils.DefaultCustomStatusResponse(c, fiber.StatusInternalServerError, "Failed to update password")
	}

	return routeutils.SuccessResponse(c, "Password changed successfully", nil)
}

// RefreshToken handles POST /api/v1/auth/refresh_token
func RefreshToken(c *fiber.Ctx) error {
	return routeutils.DefaultCustomStatusResponse(c, fiber.StatusNotImplemented, "Refresh token endpoint — implement with refresh secret validation")
}

// Logout handles POST /api/v1/auth/logout  (stateless JWT — client discards token)
func Logout(c *fiber.Ctx) error {
	return routeutils.SuccessResponse(c, "Logged out successfully", nil)
}
