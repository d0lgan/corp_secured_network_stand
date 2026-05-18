package handlers

import (
	"errors"

	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5"

	"corp_secured_network_stand/internal/domain"
	"corp_secured_network_stand/internal/middleware"
	"corp_secured_network_stand/internal/repository/db"
	"corp_secured_network_stand/internal/services"
	"corp_secured_network_stand/internal/services/auth"
)

type AuthHandler struct {
	q       *db.Queries
	jwt     *auth.JWTService
	auditor *services.Auditor
}

func NewAuthHandler(q *db.Queries, jwt *auth.JWTService, a *services.Auditor) *AuthHandler {
	return &AuthHandler{q: q, jwt: jwt, auditor: a}
}

// FIXME(security): token сейчас отдаётся в JSON-теле и хранится фронтом
// в localStorage — это упрощение для стенда, но открывает поверхность XSS.
// Направление развития: переключить выдачу на Set-Cookie с флагами
// HttpOnly + Secure + SameSite=Strict и парсить токен на стороне backend
// из cookie, а не из заголовка Authorization. Симметрично — убрать
// чтение/запись localStorage в frontend/src/stores/auth.ts.
func (h *AuthHandler) Login(c *fiber.Ctx) error {
	var req domain.LoginRequest
	if err := c.BodyParser(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid body")
	}
	if req.Username == "" || req.Password == "" {
		return fiber.NewError(fiber.StatusBadRequest, "username and password are required")
	}

	user, err := h.q.GetUserByUsername(c.Context(), req.Username)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			h.auditor.Log(c.Context(), services.Event{
				Actor:     req.Username,
				EventType: "login_failed",
				Result:    "denied",
				Details:   map[string]any{"reason": "user_not_found"},
			})
			return fiber.NewError(fiber.StatusUnauthorized, "invalid credentials")
		}
		return err
	}

	if user.Status != "active" {
		h.auditor.Log(c.Context(), services.Event{
			Actor:        req.Username,
			TargetUserID: &user.ID,
			EventType:    "login_failed",
			Result:       "denied",
			Details:      map[string]any{"reason": "inactive", "status": user.Status},
		})
		return fiber.NewError(fiber.StatusUnauthorized, "user not active")
	}

	ok, err := auth.VerifyPassword(req.Password, user.PasswordHash)
	if err != nil || !ok {
		h.auditor.Log(c.Context(), services.Event{
			Actor:        req.Username,
			TargetUserID: &user.ID,
			EventType:    "login_failed",
			Result:       "denied",
			Details:      map[string]any{"reason": "bad_password"},
		})
		return fiber.NewError(fiber.StatusUnauthorized, "invalid credentials")
	}

	roleName := ""
	if user.RoleID.Valid {
		role, err := h.q.GetRoleByID(c.Context(), user.RoleID.Int32)
		if err == nil {
			roleName = role.Name
		}
	}

	token, err := h.jwt.Generate(user.ID, user.Username, roleName)
	if err != nil {
		return err
	}

	h.auditor.Log(c.Context(), services.Event{
		Actor:        user.Username,
		TargetUserID: &user.ID,
		EventType:    "login_success",
		Result:       "success",
	})

	return c.JSON(domain.LoginResponse{
		Token: token,
		User:  domain.ToUserDTO(user, roleName),
	})
}

func (h *AuthHandler) Me(c *fiber.Ctx) error {
	user := middleware.CurrentUser(c)
	if user == nil {
		return fiber.NewError(fiber.StatusUnauthorized, "not authenticated")
	}
	return c.JSON(domain.CurrentUserResponse{
		User: domain.ToUserDTO(*user, middleware.CurrentRole(c)),
	})
}

func (h *AuthHandler) Logout(c *fiber.Ctx) error {
	user := middleware.CurrentUser(c)
	if user != nil {
		h.auditor.Log(c.Context(), services.Event{
			Actor:        user.Username,
			TargetUserID: &user.ID,
			EventType:    "logout",
			Result:       "success",
		})
	}
	return c.JSON(fiber.Map{"status": "ok"})
}
