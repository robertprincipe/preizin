package tenant

type Service interface {
	Save(*TenantEntity) error
}
