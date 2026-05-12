package handlers

import (
	"errors"
	"strconv"

	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5"

	"corp_secured_network_stand/internal/domain"
	"corp_secured_network_stand/internal/middleware"
	"corp_secured_network_stand/internal/repository/db"
	"corp_secured_network_stand/internal/services"
)

type PoliciesHandler struct {
	q       *db.Queries
	auditor *services.Auditor
}

func NewPoliciesHandler(q *db.Queries, a *services.Auditor) *PoliciesHandler {
	return &PoliciesHandler{q: q, auditor: a}
}

func (h *PoliciesHandler) List(c *fiber.Ctx) error {
	rows, err := h.q.ListPolicies(c.Context())
	if err != nil {
		return err
	}
	out := make([]domain.PolicyDTO, 0, len(rows))
	for _, p := range rows {
		out = append(out, domain.ToPolicyDTO(p))
	}
	return c.JSON(fiber.Map{"policies": out})
}

func (h *PoliciesHandler) Create(c *fiber.Ctx) error {
	var req domain.CreatePolicyRequest
	if err := c.BodyParser(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid body")
	}
	if req.Name == "" {
		return fiber.NewError(fiber.StatusBadRequest, "name is required")
	}
	p, err := h.q.CreatePolicy(c.Context(), db.CreatePolicyParams{
		Name:            req.Name,
		AllowedNetworks: domain.MarshalStringSlice(req.AllowedNetworks),
		Description:     domain.PgText(req.Description),
	})
	if err != nil {
		return err
	}

	actor := middleware.CurrentUser(c)
	actorName := ""
	if actor != nil {
		actorName = actor.Username
	}
	h.auditor.Log(c.Context(), services.Event{
		Actor:     actorName,
		EventType: "policy_created",
		Result:    "success",
		Details:   map[string]any{"policy_id": p.ID, "name": p.Name},
	})
	return c.Status(fiber.StatusCreated).JSON(fiber.Map{"policy": domain.ToPolicyDTO(p)})
}

func (h *PoliciesHandler) Update(c *fiber.Ctx) error {
	idRaw := c.Params("id")
	idInt, err := strconv.Atoi(idRaw)
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid id")
	}
	var req domain.UpdatePolicyRequest
	if err := c.BodyParser(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid body")
	}
	p, err := h.q.UpdatePolicy(c.Context(), db.UpdatePolicyParams{
		ID:              int32(idInt),
		Name:            req.Name,
		AllowedNetworks: domain.MarshalStringSlice(req.AllowedNetworks),
		Description:     domain.PgText(req.Description),
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return fiber.NewError(fiber.StatusNotFound, "policy not found")
		}
		return err
	}

	actor := middleware.CurrentUser(c)
	actorName := ""
	if actor != nil {
		actorName = actor.Username
	}
	h.auditor.Log(c.Context(), services.Event{
		Actor:     actorName,
		EventType: "policy_updated",
		Result:    "success",
		Details:   map[string]any{"policy_id": p.ID, "name": p.Name},
	})
	return c.JSON(fiber.Map{"policy": domain.ToPolicyDTO(p)})
}
