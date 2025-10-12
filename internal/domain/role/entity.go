package role

import (
	"github.com/google/uuid"
)

type RoleEntity struct {
	ID   uuid.UUID
	Name string
}
