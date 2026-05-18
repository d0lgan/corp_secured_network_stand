// Листинг А.09 — методы IssueClient и RevokeClient сервиса xray.Service
// Из файла: internal/services/xray/service.go
// Версия проекта: a5426e9

func (s *Service) IssueClient(ctx context.Context, userID uuid.UUID, actor string) (db.XrayClient, error) {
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

	s.auditor.Log(ctx, services.Event{
		Actor:        actor,
		TargetUserID: &userID,
		EventType:    "client_created",
		Result:       "success",
		Details: map[string]any{
			"client_id":   created.ID.String(),
			"client_uuid": clientUUID.String(),
			"email":       email,
		},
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
