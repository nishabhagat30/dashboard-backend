package usermgmt

import "github.com/jackc/pgx/v5/pgtype"

type CreateUserRequest struct {
	FirstName          string      `json:"first_name"          validate:"required"`
	LastName           string      `json:"last_name"           validate:"required"`
	UserName           string      `json:"user_name"           validate:"required,min=3"`
	Email              string      `json:"email"               validate:"omitempty,email"`
	PhoneNumber        string      `json:"phone_number"        validate:"omitempty"`
	Password           string      `json:"password"            validate:"required,min=8"`
	CompanyID          pgtype.UUID `json:"company_id"          validate:"required"`
	LocationID         pgtype.UUID `json:"location_id"`
	RoleName           string      `json:"role_name"           validate:"required"`
	LanguagePreference string      `json:"language_preference" default:"EN"`
}

type UpdateUserRequest struct {
	FirstName          string      `json:"first_name"          validate:"required"`
	LastName           string      `json:"last_name"           validate:"required"`
	UserName           string      `json:"user_name"           validate:"required,min=3"`
	Email              string      `json:"email"               validate:"omitempty,email"`
	PhoneNumber        string      `json:"phone_number"`
	LocationID         pgtype.UUID `json:"location_id"`
	RoleName           string      `json:"role_name"           validate:"required"`
	LanguagePreference string      `json:"language_preference" default:"EN"`
}

type UpdateUserRoleRequest struct {
	RoleName string `json:"role_name" validate:"required"`
}

type UpdateUserStatusRequest struct {
	IsActive bool `json:"is_active"`
}

type ResetPasswordRequest struct {
	NewPassword string `json:"new_password" validate:"required,min=8"`
}
