package permission

import (
	permissiondomain "preizin/internal/domain/permission"

	"github.com/google/uuid"
)

type service struct {
	repo permissiondomain.Repository
}

func NewService(repo permissiondomain.Repository) permissiondomain.Service {
	return &service{repo: repo}
}

func (r *service) FindByID(uid uuid.UUID) (*permissiondomain.PermissionEntity, error) {
	return r.repo.FindByID(uid)
}
