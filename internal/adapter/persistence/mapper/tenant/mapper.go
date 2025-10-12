package tenant

import (
	tenantmodel "preizin/internal/adapter/persistence/model/tenant"
	tenantdomain "preizin/internal/domain/tenant"
)

func TenantToModel(r *tenantdomain.TenantEntity) *tenantmodel.TenantModel {
	return &tenantmodel.TenantModel{
		ID:     r.ID,
		Name:   r.Name,
		Domain: r.Domain,
		Dns:    r.Dns,
	}
}

func TenantToDomain(r *tenantmodel.TenantModel) *tenantdomain.TenantEntity {
	return &tenantdomain.TenantEntity{
		ID:     r.ID,
		Name:   r.Name,
		Domain: r.Domain,
		Dns:    r.Dns,
	}
}
