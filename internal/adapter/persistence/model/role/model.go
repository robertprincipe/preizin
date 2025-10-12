package role

import (
	"preizin/internal/adapter/persistence/model/permission"
	"time"

	"github.com/google/uuid"
)

type RoleModel struct {
	ID          uuid.UUID                    `json:"id,omitempty" gorm:"primaryKey;type:uuid;default:gen_random_uuid()"`
	Name        string                       `json:"name"`
	CreatedAt   time.Time                    `json:"created_at,omitempty" gorm:"autoCreateTime"`
	UpdatedAt   time.Time                    `json:"updated_at,omitempty" gorm:"autoUpdateTime"`
	Permissions []permission.PermissionModel `json:"permissions" gorm:"many2many:role_permissions;"`
}

func (r *RoleModel) TableName() string {
	return "roles"
}
