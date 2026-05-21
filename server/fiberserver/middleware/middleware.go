package middleware

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v4"
	"github.com/youorg/event-backend/constants"
	routeutils "github.com/youorg/event-backend/internal/routes/utils"
	l "github.com/youorg/event-backend/logger"
)

type contextKey string

const (
	UserIDKey      contextKey = "userID"
	UserNameKey    contextKey = "userName"
	CompanyNameKey contextKey = "companyName"
	CompanyIDKey   contextKey = "companyID"
	RoleNameKey    contextKey = "roleName"
)

// JwtMiddleware validates the Bearer token and injects claims into the request context.
func JwtMiddleware() fiber.Handler {
	return func(c *fiber.Ctx) error {
		// Public paths — no token required
		publicPaths := []string{
			constants.HEALTHCHECK_PATH,
			constants.LOGIN_PATH,
			constants.REFRESH_TOKEN_PATH,
			constants.ADMIN_REGISTER_PATH,
		}
		for _, p := range publicPaths {
			if c.Path() == p {
				return c.Next()
			}
		}

		authHeader := c.Get("Authorization")
		if authHeader == "" {
			l.SLogger.Error("Missing authorization header")
			return HandleAuthError(c.UserContext(), c, "AuthHeaderError",
				fiber.StatusUnauthorized, "Missing authorization header",
				errors.New("missing authorization header"))
		}

		tokenString := strings.TrimPrefix(authHeader, "Bearer ")
		if tokenString == authHeader {
			return HandleAuthError(c.UserContext(), c, "InvalidTokenFormat",
				fiber.StatusUnauthorized, "Invalid token format",
				errors.New("invalid token format"))
		}

		claims, err := validateJwtToken(tokenString)
		if err != nil {
			l.SLogger.Error("Invalid or expired token: ", err)
			return HandleAuthError(c.UserContext(), c, "InvalidToken",
				fiber.StatusUnauthorized, "Invalid or expired token", err)
		}

		ctx := c.UserContext()
		ctx = context.WithValue(ctx, UserIDKey, claims.UserID)
		ctx = context.WithValue(ctx, UserNameKey, claims.UserName)
		ctx = context.WithValue(ctx, CompanyNameKey, claims.CompanyName)
		ctx = context.WithValue(ctx, CompanyIDKey, claims.CompanyID)
		ctx = context.WithValue(ctx, RoleNameKey, string(claims.RoleName))
		c.SetUserContext(ctx)

		return c.Next()
	}
}

func validateJwtToken(tokenString string) (*routeutils.JwtClaims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &routeutils.JwtClaims{}, func(token *jwt.Token) (interface{}, error) {
		return []byte(constants.JWT_SECRET_KEY), nil
	})
	if err != nil {
		return nil, errors.New("invalid token")
	}

	claims, ok := token.Claims.(*routeutils.JwtClaims)
	if !ok || !token.Valid {
		return nil, errors.New("invalid token claims")
	}

	if claims.ExpiresAt.Before(time.Now()) {
		return nil, errors.New("token expired")
	}

	return claims, nil
}
