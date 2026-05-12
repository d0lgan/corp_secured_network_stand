package domain

import (
	"time"

	"github.com/google/uuid"

	"corp_secured_network_stand/internal/repository/db"
)

type UserDTO struct {
	ID         uuid.UUID `json:"id"`
	Username   string    `json:"username"`
	Email      string    `json:"email,omitempty"`
	Role       string    `json:"role"`
	Department string    `json:"department,omitempty"`
	Status     string    `json:"status"`
	CreatedAt  time.Time `json:"created_at"`
}

type CreateUserRequest struct {
	Username   string `json:"username"`
	Email      string `json:"email"`
	Password   string `json:"password"`
	Role       string `json:"role"`
	Department string `json:"department"`
}

type UpdateUserRequest struct {
	Status string `json:"status"`
}

func ToUserDTO(u db.User, roleName string) UserDTO {
	return UserDTO{
		ID:         u.ID,
		Username:   u.Username,
		Email:      TextOr(u.Email),
		Role:       roleName,
		Department: TextOr(u.Department),
		Status:     u.Status,
		CreatedAt:  u.CreatedAt.Time,
	}
}

func ToUserDTOFromList(u db.ListUsersRow) UserDTO {
	return UserDTO{
		ID:         u.ID,
		Username:   u.Username,
		Email:      TextOr(u.Email),
		Role:       TextOr(u.RoleName),
		Department: TextOr(u.Department),
		Status:     u.Status,
		CreatedAt:  u.CreatedAt.Time,
	}
}
