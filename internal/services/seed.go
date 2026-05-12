package services

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"corp_secured_network_stand/internal/repository/db"
	"corp_secured_network_stand/internal/services/auth"
)

func Seed(ctx context.Context, q *db.Queries, log *slog.Logger) error {
	if err := seedRoles(ctx, q, log); err != nil {
		return err
	}
	if err := seedPolicy(ctx, q, log); err != nil {
		return err
	}
	if err := seedAdmin(ctx, q, log); err != nil {
		return err
	}
	log.Info("seed completed")
	return nil
}

func seedRoles(ctx context.Context, q *db.Queries, log *slog.Logger) error {
	roles := []struct {
		name, description string
	}{
		{"admin", "Полный доступ к системе"},
		{"manager", "Руководитель подразделения (согласование заявок)"},
		{"auditor", "Аудитор (только просмотр журнала)"},
		{"user", "Конечный пользователь (получение своей конфигурации)"},
	}

	for _, r := range roles {
		if _, err := q.GetRoleByName(ctx, r.name); err == nil {
			continue
		} else if !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		if _, err := q.CreateRole(ctx, db.CreateRoleParams{
			Name:        r.name,
			Description: pgtype.Text{String: r.description, Valid: true},
		}); err != nil {
			return err
		}
		log.Info("seed: role created", "name", r.name)
	}
	return nil
}

func seedPolicy(ctx context.Context, q *db.Queries, log *slog.Logger) error {
	const name = "Все корпоративные сети"
	if _, err := q.GetPolicyByName(ctx, name); err == nil {
		return nil
	} else if !errors.Is(err, pgx.ErrNoRows) {
		return err
	}

	networks, err := json.Marshal([]string{
		"10.0.0.0/8",
		"172.16.0.0/12",
		"192.168.0.0/16",
	})
	if err != nil {
		return err
	}
	if _, err := q.CreatePolicy(ctx, db.CreatePolicyParams{
		Name:            name,
		AllowedNetworks: networks,
		Description:     pgtype.Text{String: "Доступ к корпоративным RFC1918-сетям", Valid: true},
	}); err != nil {
		return err
	}
	log.Info("seed: policy created", "name", name)
	return nil
}

func seedAdmin(ctx context.Context, q *db.Queries, log *slog.Logger) error {
	if _, err := q.GetUserByUsername(ctx, "admin"); err == nil {
		return nil
	} else if !errors.Is(err, pgx.ErrNoRows) {
		return err
	}

	role, err := q.GetRoleByName(ctx, "admin")
	if err != nil {
		return err
	}
	hash, err := auth.HashPassword("admin")
	if err != nil {
		return err
	}

	if _, err := q.CreateUser(ctx, db.CreateUserParams{
		Username:     "admin",
		Email:        pgtype.Text{String: "admin@localhost", Valid: true},
		PasswordHash: hash,
		RoleID:       pgtype.Int4{Int32: role.ID, Valid: true},
		Department:   pgtype.Text{String: "IT", Valid: true},
		Status:       "active",
	}); err != nil {
		return err
	}
	log.Info("seed: admin user created", "username", "admin")
	return nil
}
