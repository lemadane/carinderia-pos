package repository

import (
	"github.com/lemadane/carinderia.pos/internal/platform/model"
	"github.com/lemadane/masterkeeper"
)

type TenantRepository interface {
	FindByID(tx *masterkeeper.Transaction, id string) (model.Tenant, bool, error)
	FindBySlug(tx *masterkeeper.Transaction, slug string) (model.Tenant, bool, error)
	List(tx *masterkeeper.Transaction) ([]model.Tenant, error)
	Insert(tx *masterkeeper.Transaction, tenant model.Tenant) error
	Update(tx *masterkeeper.Transaction, tenant model.Tenant) error
}

type tenantRepository struct {
	table *masterkeeper.Table[string, model.Tenant]
}

func NewTenantRepository(db *masterkeeper.Database) (TenantRepository, error) {
	table, err := masterkeeper.GetTable[string, model.Tenant](db, "tenants")
	if err != nil {
		return nil, err
	}
	return &tenantRepository{table: table}, nil
}

func (r *tenantRepository) FindByID(tx *masterkeeper.Transaction, id string) (model.Tenant, bool, error) {
	return r.table.FindByID(tx, id)
}

func (r *tenantRepository) FindBySlug(tx *masterkeeper.Transaction, slug string) (model.Tenant, bool, error) {
	res, found, err := r.table.Query(tx).
		Where(masterkeeper.Eq("Slug", slug)).
		FindFirst()
	if err != nil {
		return model.Tenant{}, false, err
	}
	return res, found, nil
}

func (r *tenantRepository) List(tx *masterkeeper.Transaction) ([]model.Tenant, error) {
	return r.table.Query(tx).
		OrderBy(masterkeeper.Desc("CreatedAt")).
		List()
}

func (r *tenantRepository) Insert(tx *masterkeeper.Transaction, tenant model.Tenant) error {
	return r.table.Insert(tx, tenant)
}

func (r *tenantRepository) Update(tx *masterkeeper.Transaction, tenant model.Tenant) error {
	return r.table.Update(tx, tenant)
}
