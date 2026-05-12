package services

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	"corp_secured_network_stand/internal/repository/db"
)

type Auditor struct {
	q   *db.Queries
	log *slog.Logger
}

type Event struct {
	Actor        string
	TargetUserID *uuid.UUID
	EventType    string
	Result       string
	Details      map[string]any
}

func NewAuditor(q *db.Queries, log *slog.Logger) *Auditor {
	return &Auditor{q: q, log: log}
}

// Log пишет событие в audit_log. Если запись падает — логируем и идём
// дальше, основная операция не должна падать из-за журнала (компромисс
// для стенда; в проде fail-closed audit).
func (a *Auditor) Log(ctx context.Context, e Event) {
	seq, err := a.q.GetNextAuditSeq(ctx)
	if err != nil {
		a.log.Error("audit seq failed", "err", err, "event_type", e.EventType)
		return
	}
	eventID := fmt.Sprintf("evt-%d-%06d", time.Now().UTC().Year(), seq)

	var details []byte
	if e.Details != nil {
		details, _ = json.Marshal(e.Details)
	}

	actor := pgtype.Text{Valid: false}
	if e.Actor != "" {
		actor = pgtype.Text{String: e.Actor, Valid: true}
	}

	target := pgtype.UUID{Valid: false}
	if e.TargetUserID != nil {
		target = pgtype.UUID{Bytes: *e.TargetUserID, Valid: true}
	}

	if _, err := a.q.CreateAuditEvent(ctx, db.CreateAuditEventParams{
		EventID:      eventID,
		Actor:        actor,
		TargetUserID: target,
		EventType:    e.EventType,
		Result:       e.Result,
		Details:      details,
	}); err != nil {
		a.log.Error("audit write failed", "err", err, "event_id", eventID, "event_type", e.EventType)
	}
}
