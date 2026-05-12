package middleware

import (
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"

	"corp_secured_network_stand/internal/repository/db"
	"corp_secured_network_stand/internal/services/auth"
)

const (
	localsUser   = "user"
	localsRole   = "role"
	localsClaims = "claims"
)

func JWTAuth(svc *auth.JWTService, q *db.Queries) fiber.Handler {
	return func(c *fiber.Ctx) error {
		hdr := c.Get("Authorization")
		if hdr == "" || !strings.HasPrefix(hdr, "Bearer ") {
			return fiber.NewError(fiber.StatusUnauthorized, "missing or malformed Authorization header")
		}
		raw := strings.TrimSpace(strings.TrimPrefix(hdr, "Bearer "))
		if raw == "" {
			return fiber.NewError(fiber.StatusUnauthorized, "empty bearer token")
		}

		claims, err := svc.Parse(raw)
		if err != nil {
			return fiber.NewError(fiber.StatusUnauthorized, "invalid token")
		}

		userID, err := uuid.Parse(claims.Subject)
		if err != nil {
			return fiber.NewError(fiber.StatusUnauthorized, "invalid token subject")
		}

		user, err := q.GetUserByID(c.Context(), userID)
		if err != nil {
			return fiber.NewError(fiber.StatusUnauthorized, "user not found")
		}
		if user.Status != "active" {
			return fiber.NewError(fiber.StatusUnauthorized, "user not active")
		}

		c.Locals(localsUser, &user)
		c.Locals(localsRole, claims.Role)
		c.Locals(localsClaims, claims)
		return c.Next()
	}
}

func RequireRole(allowed ...string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		role := CurrentRole(c)
		for _, a := range allowed {
			if a == role {
				return c.Next()
			}
		}
		return fiber.NewError(fiber.StatusForbidden, "insufficient role")
	}
}

func CurrentUser(c *fiber.Ctx) *db.User {
	if v, ok := c.Locals(localsUser).(*db.User); ok {
		return v
	}
	return nil
}

func CurrentRole(c *fiber.Ctx) string {
	if v, ok := c.Locals(localsRole).(string); ok {
		return v
	}
	return ""
}
