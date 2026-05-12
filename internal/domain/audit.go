package domain

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"

	"corp_secured_network_stand/internal/repository/db"
)

type AuditEventDTO struct {
	EventID      string         `json:"event_id"`
	EventTime    time.Time      `json:"event_time"`
	Actor        string         `json:"actor,omitempty"`
	TargetUserID *uuid.UUID     `json:"target_user_id,omitempty"`
	EventType    string         `json:"event_type"`
	Result       string         `json:"result"`
	Details      map[string]any `json:"details,omitempty"`
}

type AuditFilter struct {
	EventType    *string    `json:"event_type,omitempty"`
	Actor        *string    `json:"actor,omitempty"`
	TargetUserID *uuid.UUID `json:"target_user_id,omitempty"`
	From         *time.Time `json:"from,omitempty"`
	To           *time.Time `json:"to,omitempty"`
	Limit        int        `json:"limit"`
	Offset       int        `json:"offset"`
}

type AuditListResponse struct {
	Events []AuditEventDTO `json:"events"`
	Total  int64           `json:"total"`
	Limit  int             `json:"limit"`
	Offset int             `json:"offset"`
}

func ToAuditEventDTO(e db.AuditLog) AuditEventDTO {
	dto := AuditEventDTO{
		EventID:      e.EventID,
		EventTime:    e.EventTime.Time,
		Actor:        TextOr(e.Actor),
		TargetUserID: UUIDPtr(e.TargetUserID),
		EventType:    e.EventType,
		Result:       e.Result,
	}
	if len(e.Details) > 0 {
		var details map[string]any
		if err := json.Unmarshal(e.Details, &details); err == nil {
			dto.Details = details
		}
	}
	return dto
}
