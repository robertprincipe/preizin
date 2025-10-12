package user

import (
	"preizin/internal/adapter/persistence/model/role"
	"time"

	"github.com/google/uuid"
)

type UserModel struct {
	ID       uuid.UUID `json:"id,omitempty" gorm:"primaryKey;type:uuid;default:gen_random_uuid()"`
	Username string    `gorm:"unique"`
	Email    string    `json:"email" binding:"required" gorm:"unique"`
	Password string    `json:"password" binding:"required"`
	Status   bool      `gorm:"default:true"`

	RoleID uuid.UUID       `json:"role_id" gorm:"type:uuid;index;not null"`
	Role   *role.RoleModel `json:"role,omitempty" gorm:"foreignKey:RoleID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT"`

	CreatedAt time.Time `json:"created_at,omitempty" gorm:"autoCreateTime"`
	UpdatedAt time.Time `json:"updated_at,omitempty" gorm:"autoUpdateTime"`
}

func (u *UserModel) TableName() string {
	return "users"
}
