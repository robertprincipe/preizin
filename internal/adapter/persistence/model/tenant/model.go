package tenant

import (
	"time"

	"github.com/google/uuid"
)

type TenantModel struct {
	ID        uuid.UUID `json:"id,omitempty" gorm:"primaryKey;type:uuid;default:gen_random_uuid()"`
	Name      string    `json:"last_name" binding:"required"`
	Domain    string    `json:"domain" binding:"required"`
	Dns       string    `json:"dns"`
	CreatedAt time.Time `json:"created_at,omitempty" gorm:"autoCreateTime"`
	UpdatedAt time.Time `json:"updated_at,omitempty" gorm:"autoUpdateTime"`
}

func (t *TenantModel) TableName() string {
	return "tenants"
}
