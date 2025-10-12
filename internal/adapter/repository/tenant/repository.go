package tenant

import (
	tenantmapper "preizin/internal/adapter/persistence/mapper/tenant"
	tenantmodel "preizin/internal/adapter/persistence/model/tenant"
	// "preizin/internal/domain/tenant"
	tenantdomain "preizin/internal/domain/tenant"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type TenantRepository struct {
	db *gorm.DB
}

func NewTenantRepository(db *gorm.DB) *TenantRepository {
	return &TenantRepository{db: db}
}

func (r *TenantRepository) FindByID(uid uuid.UUID) (*tenantdomain.TenantEntity, error) {

	var tenant tenantmodel.TenantModel
	if err := r.db.Where("id = ?", uid).First(&tenant).
		Error; err != nil {
		return nil, err
	}

	return tenantmapper.TenantToDomain(&tenant), nil

}

func (r *TenantRepository) Save(role *tenantdomain.TenantEntity) error {
	model := tenantmapper.TenantToModel(role)
	return r.db.Save(model).Error
}
