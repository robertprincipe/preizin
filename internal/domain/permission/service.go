package permission

import "github.com/google/uuid"

type Service interface {
	FindByID(id uuid.UUID) (*PermissionEntity, error)
}
