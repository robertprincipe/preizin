package role

import (
	roledomain "preizin/internal/domain/role"

	"github.com/google/uuid"
)

type service struct {
	repo roledomain.Repository
}

func NewService(repo roledomain.Repository) roledomain.Service {
	return &service{repo: repo}
}

func (r *service) FindByID(uid uuid.UUID) (*roledomain.RoleEntity, error) {
	return r.repo.FindByID(uid)
}
