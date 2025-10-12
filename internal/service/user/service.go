package user

import (
	userdomain "preizin/internal/domain/user"

	"github.com/google/uuid"
)

type service struct {
	repo userdomain.Repository
}

func NewService(repo userdomain.Repository) userdomain.Service {
	return &service{repo: repo}
}

func (r *service) Profile(id uuid.UUID) (*userdomain.UserEntity, error) {
	return r.repo.FindByID(id)
}
