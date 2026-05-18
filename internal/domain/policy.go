package domain

import "corp_secured_network_stand/internal/repository/db"

type PolicyDTO struct {
	ID              int32    `json:"id"`
	Name            string   `json:"name"`
	Description     string   `json:"description,omitempty"`
	AllowedNetworks []string `json:"allowed_networks"`
}

type CreatePolicyRequest struct {
	Name            string   `json:"name"`
	Description     string   `json:"description"`
	AllowedNetworks []string `json:"allowed_networks"`
}

type UpdatePolicyRequest struct {	
	Name            string   `json:"name"`
	Description     string   `json:"description"`
	AllowedNetworks []string `json:"allowed_networks"`
}

func ToPolicyDTO(p db.Policy) PolicyDTO {
	return PolicyDTO{
		ID:              p.ID,
		Name:            p.Name,
		Description:     TextOr(p.Description),
		AllowedNetworks: ParseStringSlice(p.AllowedNetworks),
	}
}
