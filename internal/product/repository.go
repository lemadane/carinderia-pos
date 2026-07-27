package product

import (
	"strings"

	"github.com/lemadane/masterkeeper"
)

type ProductSearchQuery struct {
	Query    string
	Category string
}

type ProductRepository interface {
	FindByID(tx *masterkeeper.Transaction, id string) (Product, bool, error)
	FindByCode(tx *masterkeeper.Transaction, code string) (Product, bool, error)
	Search(tx *masterkeeper.Transaction, q ProductSearchQuery) ([]Product, error)
	Insert(tx *masterkeeper.Transaction, product Product) error
	Update(tx *masterkeeper.Transaction, product Product) error
}

type productRepository struct {
	table *masterkeeper.Table[string, Product]
}

func NewProductRepository(db *masterkeeper.Database) (ProductRepository, error) {
	table, err := masterkeeper.GetTable[string, Product](db, "products")
	if err != nil {
		return nil, err
	}
	return &productRepository{table: table}, nil
}

func (r *productRepository) FindByID(tx *masterkeeper.Transaction, id string) (Product, bool, error) {
	return r.table.FindByID(tx, id)
}

func (r *productRepository) FindByCode(tx *masterkeeper.Transaction, code string) (Product, bool, error) {
	res, found, err := r.table.Query(tx).
		Where(masterkeeper.Eq("Code", code)).
		FindFirst()
	if err != nil {
		return Product{}, false, err
	}
	return res, found, nil
}

func (r *productRepository) Search(tx *masterkeeper.Transaction, q ProductSearchQuery) ([]Product, error) {
	var list []Product
	var err error

	// If filtering only by category, we can leverage the index
	if q.Category != "" && q.Query == "" {
		list, err = r.table.Query(tx).
			Where(masterkeeper.Eq("Category", q.Category)).
			OrderBy(masterkeeper.Asc("Name")).
			List()
		if err != nil {
			return nil, err
		}
	} else {
		// Full list and filter in memory
		list, err = r.table.Query(tx).
			OrderBy(masterkeeper.Asc("Name")).
			List()
		if err != nil {
			return nil, err
		}
	}

	// Filter in memory for substring matches or category
	var results []Product
	for _, p := range list {
		if p.IsArchived {
			continue
		}
		if q.Category != "" && p.Category != q.Category {
			continue
		}
		if q.Query != "" {
			nameMatch := strings.Contains(strings.ToLower(p.Name), strings.ToLower(q.Query))
			codeMatch := strings.Contains(strings.ToLower(p.Code), strings.ToLower(q.Query))
			if !nameMatch && !codeMatch {
				continue
			}
		}
		results = append(results, p)
	}

	return results, nil
}

func (r *productRepository) Insert(tx *masterkeeper.Transaction, product Product) error {
	return r.table.Insert(tx, product)
}

func (r *productRepository) Update(tx *masterkeeper.Transaction, product Product) error {
	return r.table.Update(tx, product)
}
