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
)

type AccessHandler struct {
	q       *db.Queries
	auditor *services.Auditor
}

func NewAccessHandler(q *db.Queries, a *services.Auditor) *AccessHandler {
	return &AccessHandler{q: q, auditor: a}
}

func (h *AccessHandler) Create(c *fiber.Ctx) error {
	user := middleware.CurrentUser(c)
	if user == nil {
		return fiber.NewError(fiber.StatusUnauthorized, "not authenticated")
	}
	var req domain.CreateAccessRequestRequest
	if err := c.BodyParser(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid body")
	}

	r, err := h.q.CreateAccessRequest(c.Context(), db.CreateAccessRequestParams{
		UserID:             domain.PgUUID(user.ID),
		RequestedBy:        domain.PgUUID(user.ID),
		Purpose:            domain.PgText(req.Purpose),
		RequestedResources: domain.MarshalStringSlice(req.RequestedResources),
		ValidFrom:          pgtype.Timestamptz{Time: req.ValidFrom, Valid: !req.ValidFrom.IsZero()},
		ValidUntil:         pgtype.Timestamptz{Time: req.ValidUntil, Valid: !req.ValidUntil.IsZero()},
		Status:             pgtype.Text{Valid: false},
	})
	if err != nil {
		return err
	}

	h.auditor.Log(c.Context(), services.Event{
		Actor:        user.Username,
		TargetUserID: &user.ID,
		EventType:    "access_requested",
		Result:       "success",
		Details: map[string]any{
			"request_id": r.ID.String(),
			"purpose":    req.Purpose,
			"resources":  req.RequestedResources,
		},
	})

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{"request": domain.ToAccessRequestDTO(r)})
}

func (h *AccessHandler) List(c *fiber.Ctx) error {
	statusArg := pgtype.Text{Valid: false}
	if s := c.Query("status"); s != "" {
		statusArg = pgtype.Text{String: s, Valid: true}
	}

	var (
		rows []db.AccessRequest
		err  error
	)
	if middleware.CurrentRole(c) == "user" {
		user := middleware.CurrentUser(c)
		if user == nil {
			return fiber.NewError(fiber.StatusUnauthorized, "not authenticated")
		}
		rows, err = h.q.ListAccessRequestsByRequester(c.Context(), db.ListAccessRequestsByRequesterParams{
			RequestedBy: domain.PgUUID(user.ID),
			Status:      statusArg,
		})
	} else {
		rows, err = h.q.ListAccessRequests(c.Context(), statusArg)
	}
	if err != nil {
		return err
	}
	out := make([]domain.AccessRequestDTO, 0, len(rows))
	for _, r := range rows {
		out = append(out, domain.ToAccessRequestDTO(r))
	}
	return c.JSON(fiber.Map{"requests": out})
}

func (h *AccessHandler) Approve(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid id")
	}
	user := middleware.CurrentUser(c)
	if user == nil {
		return fiber.NewError(fiber.StatusUnauthorized, "not authenticated")
	}

	r, err := h.q.ApproveAccessRequest(c.Context(), db.ApproveAccessRequestParams{
		ID:         id,
		ApprovedBy: domain.PgUUID(user.ID),
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return fiber.NewError(fiber.StatusNotFound, "access request not found")
		}
		return err
	}

	target := domain.UUIDPtr(r.UserID)
	h.auditor.Log(c.Context(), services.Event{
		Actor:        user.Username,
		TargetUserID: target,
		EventType:    "access_approved",
		Result:       "success",
		Details:      map[string]any{"request_id": r.ID.String()},
	})

	return c.JSON(fiber.Map{"request": domain.ToAccessRequestDTO(r)})
}

func (h *AccessHandler) Reject(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid id")
	}
	user := middleware.CurrentUser(c)
	if user == nil {
		return fiber.NewError(fiber.StatusUnauthorized, "not authenticated")
	}

	r, err := h.q.RejectAccessRequest(c.Context(), db.RejectAccessRequestParams{
		ID:         id,
		ApprovedBy: domain.PgUUID(user.ID),
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return fiber.NewError(fiber.StatusNotFound, "access request not found")
		}
		return err
	}

	target := domain.UUIDPtr(r.UserID)
	h.auditor.Log(c.Context(), services.Event{
		Actor:        user.Username,
		TargetUserID: target,
		EventType:    "access_rejected",
		Result:       "success",
		Details:      map[string]any{"request_id": r.ID.String()},
	})

	return c.JSON(fiber.Map{"request": domain.ToAccessRequestDTO(r)})
}
