package authmgmt

// LoginRequest is the body for POST /auth/login
type LoginRequest struct {
	UserName string `json:"user_name" validate:"required"`
	Password string `json:"password"  validate:"required"`
}

// AdminRegisterRequest is the body for POST /auth/admin/register
// Any user can self-register as event.admin (company is created alongside).
type AdminRegisterRequest struct {
	FirstName   string `json:"first_name"   validate:"required"`
	LastName    string `json:"last_name"    validate:"required"`
	UserName    string `json:"user_name"    validate:"required,min=3"`
	Email       string `json:"email"        validate:"required,email"`
	PhoneNumber string `json:"phone_number" validate:"omitempty"`
	Password    string `json:"password"     validate:"required,min=8"`
	CompanyName string `json:"company_name" validate:"required"`
	DisplayName string `json:"display_name" validate:"required"`
}

// ChangePasswordRequest is the body for POST /auth/change_password
type ChangePasswordRequest struct {
	OldPassword string `json:"old_password" validate:"required"`
	NewPassword string `json:"new_password" validate:"required,min=8"`
}

// RefreshTokenRequest is the body for POST /auth/refresh_token
type RefreshTokenRequest struct {
	RefreshToken string `json:"refresh_token" validate:"required"`
}
