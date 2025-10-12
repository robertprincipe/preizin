package role

import "github.com/google/uuid"

type Service interface {
	FindByID(uid uuid.UUID) (*RoleEntity, error)
}
