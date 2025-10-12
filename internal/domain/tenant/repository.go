package tenant

type Repository interface {
	Save(*TenantEntity) error
}
