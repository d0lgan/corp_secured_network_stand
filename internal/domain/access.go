package domain

import (
	"time"

	"github.com/google/uuid"

	"corp_secured_network_stand/internal/repository/db"
)

type CreateAccessRequestRequest struct {
	Purpose            string    `json:"purpose"`
	RequestedResources []string  `json:"requested_resources"`
	ValidFrom          time.Time `json:"valid_from"`
	ValidUntil         time.Time `json:"valid_until"`
}

type AccessRequestDTO struct {
	ID                 uuid.UUID  `json:"id"`
	UserID             *uuid.UUID `json:"user_id,omitempty"`
	RequestedBy        *uuid.UUID `json:"requested_by,omitempty"`
	ApprovedBy         *uuid.UUID `json:"approved_by,omitempty"`
	Purpose            string     `json:"purpose"`
	RequestedResources []string   `json:"requested_resources"`
	ValidFrom          time.Time  `json:"valid_from"`
	ValidUntil         time.Time  `json:"valid_until"`
	Status             string     `json:"status"`
	CreatedAt          time.Time  `json:"created_at"`
}

func ToAccessRequestDTO(r db.AccessRequest) AccessRequestDTO {
	return AccessRequestDTO{
		ID:                 r.ID,
		UserID:             UUIDPtr(r.UserID),
		RequestedBy:        UUIDPtr(r.RequestedBy),
		ApprovedBy:         UUIDPtr(r.ApprovedBy),
		Purpose:            TextOr(r.Purpose),
		RequestedResources: ParseStringSlice(r.RequestedResources),
		ValidFrom:          r.ValidFrom.Time,
		ValidUntil:         r.ValidUntil.Time,
		Status:             r.Status,
		CreatedAt:          r.CreatedAt.Time,
	}
}
