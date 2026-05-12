package handlers

import (
	"strconv"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	"corp_secured_network_stand/internal/domain"
	"corp_secured_network_stand/internal/repository/db"
)

type AuditHandler struct {
	q *db.Queries
}

func NewAuditHandler(q *db.Queries) *AuditHandler {
	return &AuditHandler{q: q}
}

const (
	defaultAuditLimit = 50
	maxAuditLimit     = 500
)

func (h *AuditHandler) List(c *fiber.Ctx) error {
	limit := defaultAuditLimit
	if v := c.Query("limit"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			limit = n
		}
	}
	if limit > maxAuditLimit {
		limit = maxAuditLimit
	}

	offset := 0
	if v := c.Query("offset"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n >= 0 {
			offset = n
		}
	}

	eventType := pgtype.Text{Valid: false}
	if v := c.Query("event_type"); v != "" {
		eventType = pgtype.Text{String: v, Valid: true}
	}

	actor := pgtype.Text{Valid: false}
	if v := c.Query("actor"); v != "" {
		actor = pgtype.Text{String: v, Valid: true}
	}

	target := pgtype.UUID{Valid: false}
	if v := c.Query("target_user_id"); v != "" {
		if u, err := uuid.Parse(v); err == nil {
			target = pgtype.UUID{Bytes: u, Valid: true}
		} else {
			return fiber.NewError(fiber.StatusBadRequest, "invalid target_user_id")
		}
	}

	from := pgtype.Timestamptz{Valid: false}
	if v := c.Query("from"); v != "" {
		t, err := time.Parse(time.RFC3339, v)
		if err != nil {
			return fiber.NewError(fiber.StatusBadRequest, "invalid from (RFC3339)")
		}
		from = pgtype.Timestamptz{Time: t, Valid: true}
	}

	to := pgtype.Timestamptz{Valid: false}
	if v := c.Query("to"); v != "" {
		t, err := time.Parse(time.RFC3339, v)
		if err != nil {
			return fiber.NewError(fiber.StatusBadRequest, "invalid to (RFC3339)")
		}
		to = pgtype.Timestamptz{Time: t, Valid: true}
	}

	events, err := h.q.ListAuditEvents(c.Context(), db.ListAuditEventsParams{
		EventType:    eventType,
		Actor:        actor,
		TargetUserID: target,
		FromTime:     from,
		ToTime:       to,
		OffsetN:      int32(offset),
		LimitN:       int32(limit),
	})
	if err != nil {
		return err
	}
	total, err := h.q.CountAuditEvents(c.Context(), db.CountAuditEventsParams{
		EventType:    eventType,
		Actor:        actor,
		TargetUserID: target,
		FromTime:     from,
		ToTime:       to,
	})
	if err != nil {
		return err
	}

	out := make([]domain.AuditEventDTO, 0, len(events))
	for _, e := range events {
		out = append(out, domain.ToAuditEventDTO(e))
	}

	return c.JSON(domain.AuditListResponse{
		Events: out,
		Total:  total,
		Limit:  limit,
		Offset: offset,
	})
}
