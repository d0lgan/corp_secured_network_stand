package handlers

import (
	"errors"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"corp_secured_network_stand/internal/domain"
	"corp_secured_network_stand/internal/middleware"
	"corp_secured_network_stand/internal/repository/db"
	"corp_secured_network_stand/internal/services"
	"corp_secured_network_stand/internal/services/auth"
)

type UsersHandler struct {
	q       *db.Queries
	auditor *services.Auditor
}

func NewUsersHandler(q *db.Queries, a *services.Auditor) *UsersHandler {
	return &UsersHandler{q: q, auditor: a}
}

func (h *UsersHandler) List(c *fiber.Ctx) error {
	rows, err := h.q.ListUsers(c.Context())
	if err != nil {
		return err
	}
	out := make([]domain.UserDTO, 0, len(rows))
	for _, r := range rows {
		out = append(out, domain.ToUserDTOFromList(r))
	}
	return c.JSON(fiber.Map{"users": out})
}

func (h *UsersHandler) Create(c *fiber.Ctx) error {
	var req domain.CreateUserRequest
	if err := c.BodyParser(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid body")
	}
	if req.Username == "" || req.Password == "" || req.Role == "" {
		return fiber.NewError(fiber.StatusBadRequest, "username, password and role are required")
	}

	role, err := h.q.GetRoleByName(c.Context(), req.Role)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return fiber.NewError(fiber.StatusBadRequest, "unknown role: "+req.Role)
		}
		return err
	}

	hash, err := auth.HashPassword(req.Password)
	if err != nil {
		return err
	}

	user, err := h.q.CreateUser(c.Context(), db.CreateUserParams{
		Username:     req.Username,
		Email:        domain.PgText(req.Email),
		PasswordHash: hash,
		RoleID:       pgtype.Int4{Int32: role.ID, Valid: true},
		Department:   domain.PgText(req.Department),
		Status:       "active",
	})
	if err != nil {
		return fiber.NewError(fiber.StatusConflict, "could not create user (username already exists?)")
	}

	actor := middleware.CurrentUser(c)
	actorName := ""
	if actor != nil {
		actorName = actor.Username
	}
	h.auditor.Log(c.Context(), services.Event{
		Actor:        actorName,
		TargetUserID: &user.ID,
		EventType:    "user_created",
		Result:       "success",
		Details: map[string]any{
			"username": user.Username,
			"role":     req.Role,
		},
	})

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"user": domain.ToUserDTO(user, role.Name),
	})
}

func (h *UsersHandler) Get(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid id")
	}

	// admin/manager — могут смотреть кого угодно, остальные — только себя.
	role := middleware.CurrentRole(c)
	if role != "admin" && role != "manager" {
		cur := middleware.CurrentUser(c)
		if cur == nil || cur.ID != id {
			return fiber.NewError(fiber.StatusForbidden, "forbidden")
		}
	}

	user, err := h.q.GetUserByID(c.Context(), id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return fiber.NewError(fiber.StatusNotFound, "user not found")
		}
		return err
	}

	roleName := ""
	if user.RoleID.Valid {
		r, err := h.q.GetRoleByID(c.Context(), user.RoleID.Int32)
		if err == nil {
			roleName = r.Name
		}
	}
	return c.JSON(fiber.Map{"user": domain.ToUserDTO(user, roleName)})
}

func (h *UsersHandler) Update(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid id")
	}
	var req domain.UpdateUserRequest
	if err := c.BodyParser(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid body")
	}
	if req.Status != "active" && req.Status != "suspended" && req.Status != "revoked" {
		return fiber.NewError(fiber.StatusBadRequest, "invalid status")
	}

	if err := h.q.UpdateUserStatus(c.Context(), db.UpdateUserStatusParams{
		ID:     id,
		Status: req.Status,
	}); err != nil {
		return err
	}

	actor := middleware.CurrentUser(c)
	actorName := ""
	if actor != nil {
		actorName = actor.Username
	}
	h.auditor.Log(c.Context(), services.Event{
		Actor:        actorName,
		TargetUserID: &id,
		EventType:    "user_updated",
		Result:       "success",
		Details:      map[string]any{"status": req.Status},
	})

	return c.JSON(fiber.Map{"status": "ok"})
}

func (h *UsersHandler) Delete(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid id")
	}
	if err := h.q.UpdateUserStatus(c.Context(), db.UpdateUserStatusParams{
		ID:     id,
		Status: "revoked",
	}); err != nil {
		return err
	}
	actor := middleware.CurrentUser(c)
	actorName := ""
	if actor != nil {
		actorName = actor.Username
	}
	h.auditor.Log(c.Context(), services.Event{
		Actor:        actorName,
		TargetUserID: &id,
		EventType:    "user_deleted",
		Result:       "success",
	})
	return c.JSON(fiber.Map{"status": "ok"})
}
