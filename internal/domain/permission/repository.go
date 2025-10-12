package permission

import "github.com/google/uuid"

type Repository interface {
	FindByID(id uuid.UUID) (*PermissionEntity, error)
}
