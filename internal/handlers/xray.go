package handlers

import (
	"errors"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"corp_secured_network_stand/internal/domain"
	"corp_secured_network_stand/internal/middleware"
	"corp_secured_network_stand/internal/repository/db"
	"corp_secured_network_stand/internal/services"
	xraysvc "corp_secured_network_stand/internal/services/xray"
)

type XrayHandler struct {
	q       *db.Queries
	svc     *xraysvc.Service
	auditor *services.Auditor
}

func NewXrayHandler(q *db.Queries, svc *xraysvc.Service, a *services.Auditor) *XrayHandler {
	return &XrayHandler{q: q, svc: svc, auditor: a}
}

func (h *XrayHandler) Issue(c *fiber.Ctx) error {
	userID, err := uuid.Parse(c.Params("user_id"))
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid user_id")
	}
	actor := middleware.CurrentUser(c)
	actorName := ""
	if actor != nil {
		actorName = actor.Username
	}

	// Тело запроса не обязательно: пустой POST по-прежнему допустим,
	// policy_id — опциональная привязка к политике доступа.
	var req domain.IssueClientRequest
	if len(c.Body()) > 0 {
		if err := c.BodyParser(&req); err != nil {
			return fiber.NewError(fiber.StatusBadRequest, "invalid body")
		}
	}

	client, err := h.svc.IssueClient(c.Context(), userID, actorName, req.PolicyID)
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}

	user, _ := h.q.GetUserByID(c.Context(), userID)
	dto := domain.ToXrayClientDTO(client, user.Username)
	dto.SubscriptionURL = h.svc.BuildURLForClient(client, user.Username)
	return c.Status(fiber.StatusCreated).JSON(fiber.Map{"client": dto})
}

func (h *XrayHandler) Me(c *fiber.Ctx) error {
	user := middleware.CurrentUser(c)
	if user == nil {
		return fiber.NewError(fiber.StatusUnauthorized, "not authenticated")
	}
	client, err := h.q.GetXrayClientByUserID(c.Context(), domain.PgUUID(user.ID))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return fiber.NewError(fiber.StatusNotFound, "no active client")
		}
		return err
	}
	dto := domain.ToXrayClientDTO(client, user.Username)
	dto.SubscriptionURL = h.svc.BuildURLForClient(client, user.Username)
	return c.JSON(fiber.Map{"client": dto})
}

func (h *XrayHandler) List(c *fiber.Ctx) error {
	rows, err := h.q.ListXrayClients(c.Context())
	if err != nil {
		return err
	}
	out := make([]domain.XrayClientDTO, 0, len(rows))
	for _, r := range rows {
		dto := domain.ToXrayClientDTOFromList(r)
		dto.SubscriptionToken = ""
		out = append(out, dto)
	}
	return c.JSON(fiber.Map{"clients": out})
}

func (h *XrayHandler) Revoke(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid id")
	}
	actor := middleware.CurrentUser(c)
	actorName := ""
	if actor != nil {
		actorName = actor.Username
	}
	updated, err := h.svc.RevokeClient(c.Context(), id, actorName)
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}
	return c.JSON(fiber.Map{"client": domain.ToXrayClientDTO(updated, "")})
}

func (h *XrayHandler) URL(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid id")
	}
	client, err := h.q.GetXrayClientByID(c.Context(), id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return fiber.NewError(fiber.StatusNotFound, "client not found")
		}
		return err
	}
	if !h.canAccessClient(c, client) {
		return fiber.NewError(fiber.StatusForbidden, "forbidden")
	}
	username := ""
	if client.UserID.Valid {
		if u, err := h.q.GetUserByID(c.Context(), uuid.UUID(client.UserID.Bytes)); err == nil {
			username = u.Username
		}
	}
	c.Set(fiber.HeaderContentType, "text/plain; charset=utf-8")
	return c.SendString(h.svc.BuildURLForClient(client, username))
}

func (h *XrayHandler) QR(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid id")
	}
	client, err := h.q.GetXrayClientByID(c.Context(), id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return fiber.NewError(fiber.StatusNotFound, "client not found")
		}
		return err
	}
	if !h.canAccessClient(c, client) {
		return fiber.NewError(fiber.StatusForbidden, "forbidden")
	}
	username := ""
	if client.UserID.Valid {
		if u, err := h.q.GetUserByID(c.Context(), uuid.UUID(client.UserID.Bytes)); err == nil {
			username = u.Username
		}
	}
	url := h.svc.BuildURLForClient(client, username)
	png, err := xraysvc.BuildQRPNG(url, 320)
	if err != nil {
		return err
	}
	c.Set(fiber.HeaderContentType, "image/png")
	return c.Send(png)
}

func (h *XrayHandler) PublicSubscription(c *fiber.Ctx) error {
	token := c.Params("token")
	if token == "" {
		return fiber.NewError(fiber.StatusNotFound, "not found")
	}
	client, err := h.q.GetXrayClientByToken(c.Context(), domain.PgText(token))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return fiber.NewError(fiber.StatusNotFound, "not found")
		}
		return err
	}
	if client.Status != "active" {
		return fiber.NewError(fiber.StatusNotFound, "not found")
	}
	username := ""
	target := domain.UUIDPtr(client.UserID)
	if client.UserID.Valid {
		if u, err := h.q.GetUserByID(c.Context(), uuid.UUID(client.UserID.Bytes)); err == nil {
			username = u.Username
		}
	}
	h.auditor.Log(c.Context(), services.Event{
		Actor:        "anonymous",
		TargetUserID: target,
		EventType:    "config_downloaded",
		Result:       "success",
		Details:      map[string]any{"client_id": client.ID.String()},
	})
	c.Set(fiber.HeaderContentType, "text/plain; charset=utf-8")
	return c.SendString(h.svc.BuildURLForClient(client, username))
}

func (h *XrayHandler) canAccessClient(c *fiber.Ctx, client db.XrayClient) bool {
	if middleware.CurrentRole(c) == "admin" {
		return true
	}
	cur := middleware.CurrentUser(c)
	if cur == nil || !client.UserID.Valid {
		return false
	}
	return uuid.UUID(client.UserID.Bytes) == cur.ID
}
