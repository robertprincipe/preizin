package permission

import (
	"github.com/google/uuid"
)

type PermissionEntity struct {
	ID   uuid.UUID
	Name string
}
