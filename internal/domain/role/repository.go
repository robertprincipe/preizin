package role

import "github.com/google/uuid"

type Repository interface {
	FindByID(uid uuid.UUID) (*RoleEntity, error)
}
