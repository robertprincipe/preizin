package permission

import "github.com/google/uuid"

type PermissionModel struct {
	ID   uuid.UUID `json:"id,omitempty" gorm:"primaryKey;type:uuid;default:gen_random_uuid()"`
	Name string    `json:"name"`
}

func (p *PermissionModel) TableName() string {
	return "permissions"
}
