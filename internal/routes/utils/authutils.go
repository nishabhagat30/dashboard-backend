package utils

import (
	"os"
	"time"

	"github.com/golang-jwt/jwt/v4"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/youorg/event-backend/internal/gen/db"
	l "github.com/youorg/event-backend/logger"
)

var jwtSecretKey = os.Getenv("JWT_SECRET_KEY")
var refreshTokenSecret = os.Getenv("REFRESH_TOKEN_SECRET")

type JwtClaims struct {
	UserID      pgtype.UUID  `json:"user_id"`
	UserName    string       `json:"user_name"`
	CompanyName string       `json:"company_name"`
	CompanyID   pgtype.UUID  `json:"company_id"`
	RoleName    db.Rolenames `json:"role_name"`
	jwt.RegisteredClaims
}

type RefreshClaims struct {
	UserName string `json:"user_name"`
	jwt.RegisteredClaims
}

func GenerateJwtToken(user db.AuthenticateUserRow) (string, error) {
	claims := JwtClaims{
		UserName:    user.UserName,
		UserID:      user.UserID,
		CompanyName: user.CompanyName,
		CompanyID:   user.CompanyID,
		RoleName:    user.RoleName,
		RegisteredClaims: jwt.RegisteredClaims{
			ID:        uuid.NewString(),
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(8 * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			Issuer:    "event_backend",
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString([]byte(jwtSecretKey))
	if err != nil {
		l.SLogger.Error("Error signing JWT token: ", err)
		return "", err
	}
	return signed, nil
}

func GenerateRefreshToken(user db.AuthenticateUserRow, expireTime time.Duration) (string, error) {
	claims := RefreshClaims{
		UserName: user.UserName,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(expireTime)),
			Issuer:    "event_backend",
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString([]byte(refreshTokenSecret))
	if err != nil {
		l.SLogger.Error("Error signing refresh token: ", err)
		return "", err
	}
	return signed, nil
}
