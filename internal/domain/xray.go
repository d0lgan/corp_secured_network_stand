package domain

import (
	"time"

	"github.com/google/uuid"

	"corp_secured_network_stand/internal/repository/db"
)

type XrayClientDTO struct {
	ID                uuid.UUID  `json:"id"`
	UserID            *uuid.UUID `json:"user_id"`
	Username          string     `json:"username,omitempty"`
	ClientUUID        uuid.UUID  `json:"client_uuid"`
	Email             string     `json:"email,omitempty"`
	Flow              string     `json:"flow"`
	ShortID           string     `json:"short_id,omitempty"`
	Status            string     `json:"status"`
	PolicyID          *int32     `json:"policy_id,omitempty"`
	SubscriptionURL   string     `json:"subscription_url,omitempty"`
	SubscriptionToken string     `json:"subscription_token,omitempty"`
	IssuedAt          time.Time  `json:"issued_at"`
	RevokedAt         *time.Time `json:"revoked_at,omitempty"`
}

// IssueClientRequest — необязательное тело запроса POST /xray/clients/issue/:user_id.
// Если policy_id указан, выпускаемый клиент будет привязан к этой политике;
// валидация существования политики выполняется в xray.Service.IssueClient.
type IssueClientRequest struct {
	PolicyID *int32 `json:"policy_id,omitempty"`
}

func ToXrayClientDTO(c db.XrayClient, username string) XrayClientDTO {
	dto := XrayClientDTO{
		ID:                c.ID,
		UserID:            UUIDPtr(c.UserID),
		Username:          username,
		ClientUUID:        c.ClientUuid,
		Email:             TextOr(c.Email),
		Flow:              c.Flow,
		ShortID:           TextOr(c.ShortID),
		Status:            c.Status,
		SubscriptionToken: TextOr(c.SubscriptionToken),
		IssuedAt:          c.IssuedAt.Time,
	}
	if c.PolicyID.Valid {
		v := c.PolicyID.Int32
		dto.PolicyID = &v
	}
	if c.RevokedAt.Valid {
		t := c.RevokedAt.Time
		dto.RevokedAt = &t
	}
	return dto
}

func ToXrayClientDTOFromList(r db.ListXrayClientsRow) XrayClientDTO {
	dto := XrayClientDTO{
		ID:                r.ID,
		UserID:            UUIDPtr(r.UserID),
		Username:          TextOr(r.Username),
		ClientUUID:        r.ClientUuid,
		Email:             TextOr(r.Email),
		Flow:              r.Flow,
		ShortID:           TextOr(r.ShortID),
		Status:            r.Status,
		SubscriptionToken: TextOr(r.SubscriptionToken),
		IssuedAt:          r.IssuedAt.Time,
	}
	if r.PolicyID.Valid {
		v := r.PolicyID.Int32
		dto.PolicyID = &v
	}
	if r.RevokedAt.Valid {
		t := r.RevokedAt.Time
		dto.RevokedAt = &t
	}
	return dto
}
