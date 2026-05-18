package xray

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"log/slog"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"corp_secured_network_stand/internal/domain"
	"corp_secured_network_stand/internal/repository/db"
	"corp_secured_network_stand/internal/services"
)

type Service struct {
	q       *db.Queries
	cfg     *ConfigManager
	reload  *Reloader
	params  URLParams
	auditor *services.Auditor
	log     *slog.Logger
}

func New(q *db.Queries, cfg *ConfigManager, reload *Reloader, params URLParams, auditor *services.Auditor, log *slog.Logger) *Service {
	return &Service{q: q, cfg: cfg, reload: reload, params: params, auditor: auditor, log: log}
}

func (s *Service) IssueClient(ctx context.Context, userID uuid.UUID, actor string, policyID *int32) (db.XrayClient, error) {
	user, err := s.q.GetUserByID(ctx, userID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return db.XrayClient{}, fmt.Errorf("user not found")
		}
		return db.XrayClient{}, err
	}
	if user.Status != "active" {
		return db.XrayClient{}, fmt.Errorf("user not active")
	}

	if existing, err := s.q.GetXrayClientByUserID(ctx, domain.PgUUID(userID)); err == nil {
		_ = existing
		return db.XrayClient{}, fmt.Errorf("user already has active client")
	} else if !errors.Is(err, pgx.ErrNoRows) {
		return db.XrayClient{}, err
	}

	policyArg := pgtype.Int4{Valid: false}
	if policyID != nil {
		if _, err := s.q.GetPolicy(ctx, *policyID); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return db.XrayClient{}, fmt.Errorf("policy_id %d not found", *policyID)
			}
			return db.XrayClient{}, err
		}
		policyArg = pgtype.Int4{Int32: *policyID, Valid: true}
	}

	clientUUID := uuid.New()
	token, err := generateToken(32)
	if err != nil {
		return db.XrayClient{}, err
	}
	email := user.Username + "@vpn"

	created, err := s.q.CreateXrayClient(ctx, db.CreateXrayClientParams{
		UserID:            domain.PgUUID(userID),
		ClientUuid:        clientUUID,
		Flow:              s.params.Flow,
		Email:             domain.PgText(email),
		ShortID:           domain.PgText(s.params.ShortID),
		SubscriptionToken: domain.PgText(token),
		PolicyID:          policyArg,
	})
	if err != nil {
		return db.XrayClient{}, err
	}

	if err := s.cfg.AddClient(ClientEntry{ID: clientUUID.String(), Email: email, Flow: s.params.Flow}); err != nil {
		s.rollback(ctx, created, clientUUID.String())
		return db.XrayClient{}, fmt.Errorf("update xray config: %w", err)
	}

	if err := s.reload.Restart(ctx); err != nil {
		s.rollback(ctx, created, clientUUID.String())
		return db.XrayClient{}, fmt.Errorf("reload xray: %w", err)
	}

	details := map[string]any{
		"client_id":   created.ID.String(),
		"client_uuid": clientUUID.String(),
		"email":       email,
	}
	if policyID != nil {
		details["policy_id"] = *policyID
	}
	s.auditor.Log(ctx, services.Event{
		Actor:        actor,
		TargetUserID: &userID,
		EventType:    "client_created",
		Result:       "success",
		Details:      details,
	})

	return created, nil
}

func (s *Service) RevokeClient(ctx context.Context, clientID uuid.UUID, actor string) (db.XrayClient, error) {
	client, err := s.q.GetXrayClientByID(ctx, clientID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return db.XrayClient{}, fmt.Errorf("client not found")
		}
		return db.XrayClient{}, err
	}
	if client.Status == "revoked" {
		return db.XrayClient{}, fmt.Errorf("already revoked")
	}

	if err := s.cfg.RemoveClientByID(client.ClientUuid.String()); err != nil {
		s.log.Warn("xray config remove failed", "err", err, "client_uuid", client.ClientUuid.String())
	}
	if err := s.reload.Restart(ctx); err != nil {
		return db.XrayClient{}, fmt.Errorf("reload xray: %w", err)
	}

	updated, err := s.q.RevokeXrayClient(ctx, clientID)
	if err != nil {
		return db.XrayClient{}, err
	}

	target := domain.UUIDPtr(client.UserID)
	s.auditor.Log(ctx, services.Event{
		Actor:        actor,
		TargetUserID: target,
		EventType:    "client_revoked",
		Result:       "success",
		Details: map[string]any{
			"client_id":   updated.ID.String(),
			"client_uuid": client.ClientUuid.String(),
		},
	})

	return updated, nil
}

func (s *Service) BuildURLForClient(client db.XrayClient, username string) string {
	p := s.params
	p.ClientUUID = client.ClientUuid.String()
	p.Name = username
	if client.ShortID.Valid {
		p.ShortID = client.ShortID.String
	}
	if client.Flow != "" {
		p.Flow = client.Flow
	}
	return BuildVlessURL(p)
}

func (s *Service) Params() URLParams { return s.params }

func (s *Service) rollback(ctx context.Context, client db.XrayClient, clientUUID string) {
	if _, err := s.q.RevokeXrayClient(ctx, client.ID); err != nil {
		s.log.Warn("rollback revoke failed", "err", err, "client_id", client.ID.String())
	}
	if err := s.cfg.RemoveClientByID(clientUUID); err != nil {
		s.log.Warn("rollback config remove failed", "err", err, "client_uuid", clientUUID)
	}
}

func generateToken(n int) (string, error) {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}
