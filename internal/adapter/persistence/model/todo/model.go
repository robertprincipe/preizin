package todo

import (
	"time"

	"github.com/google/uuid"
)

type TodoModel struct {
	ID          uuid.UUID `json:"id,omitempty" gorm:"primaryKey;type:uuid;default:gen_random_uuid()"`
	Name        string    `gorm:"uniqueIndex;not null"` // TEXT UNIQUE
	Description string    `gorm:"type:text"`
	Status      string    `gorm:"type:text;not null;default:pending"`
	CreatedAt   time.Time `json:"created_at,omitempty" gorm:"autoCreateTime"`
	UpdatedAt   time.Time `json:"updated_at,omitempty" gorm:"autoUpdateTime"`
}

// (Opcional) Forzar el nombre exacto de la tabla.
func (TodoModel) TableName() string { return "todos" }
