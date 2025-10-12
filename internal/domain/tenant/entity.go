package tenant

import (
	"time"

	"github.com/google/uuid"
)

type TenantEntity struct {
	ID        uuid.UUID
	Name      string
	Domain    string
	Dns       string
	CreatedAt time.Time
	UpdatedAt time.Time
}
