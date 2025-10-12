package tenant

import (
	tenantdomain "preizin/internal/domain/tenant"
)

type service struct {
	repo tenantdomain.Repository
}

func NewService(repo tenantdomain.Repository) tenantdomain.Service {
	return &service{repo: repo}
}

func (r *service) Save(tenant *tenantdomain.TenantEntity) error {
	return r.repo.Save(tenant)
}
