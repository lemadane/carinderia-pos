package sale

import (
	"strings"
	"time"

	"github.com/lemadane/masterkeeper"
)

type SaleFilter struct {
	Query         string
	PaymentMethod string
	Status        string
	Date          string // YYYY-MM-DD
}

type SaleRepository interface {
	FindByID(tx *masterkeeper.Transaction, id string) (Sale, bool, error)
	FindItemsBySaleID(tx *masterkeeper.Transaction, saleID string) ([]SaleItem, error)
	List(tx *masterkeeper.Transaction, filter SaleFilter) ([]Sale, error)
	Insert(tx *masterkeeper.Transaction, sale Sale) error
	InsertItem(tx *masterkeeper.Transaction, item SaleItem) error
	Update(tx *masterkeeper.Transaction, sale Sale) error
	GetNextSequenceValue(tx *masterkeeper.Transaction) (int64, error)
}

type saleRepository struct {
	saleTable  *masterkeeper.Table[string, Sale]
	itemTable  *masterkeeper.Table[string, SaleItem]
	seqTable   *masterkeeper.Table[string, Sequence]
}

func NewSaleRepository(db *masterkeeper.Database) (SaleRepository, error) {
	saleTable, err := masterkeeper.GetTable[string, Sale](db, "sales")
	if err != nil {
		return nil, err
	}
	itemTable, err := masterkeeper.GetTable[string, SaleItem](db, "sale_items")
	if err != nil {
		return nil, err
	}
	seqTable, err := masterkeeper.GetTable[string, Sequence](db, "sequences")
	if err != nil {
		return nil, err
	}
	return &saleRepository{
		saleTable: saleTable,
		itemTable: itemTable,
		seqTable:  seqTable,
	}, nil
}

func (r *saleRepository) FindByID(tx *masterkeeper.Transaction, id string) (Sale, bool, error) {
	return r.saleTable.FindByID(tx, id)
}

func (r *saleRepository) FindItemsBySaleID(tx *masterkeeper.Transaction, saleID string) ([]SaleItem, error) {
	// Query by index SaleID
	items, err := r.itemTable.Query(tx).
		Where(masterkeeper.Eq("SaleID", saleID)).
		List()
	if err != nil {
		return nil, err
	}
	return items, nil
}

func (r *saleRepository) List(tx *masterkeeper.Transaction, filter SaleFilter) ([]Sale, error) {
	// Read committed state list
	list, err := r.saleTable.Query(tx).
		OrderBy(masterkeeper.Desc("CreatedAt")).
		List()
	if err != nil {
		return nil, err
	}

	var results []Sale
	for _, s := range list {
		if filter.PaymentMethod != "" && s.PaymentMethod != filter.PaymentMethod {
			continue
		}
		if filter.Status != "" && s.Status != filter.Status {
			continue
		}
		if filter.Date != "" {
			// CreatedAt formatted YYYY-MM-DD
			sDate := s.CreatedAt.Format("2006-01-02")
			if sDate != filter.Date {
				continue
			}
		}
		if filter.Query != "" {
			if !strings.Contains(strings.ToLower(s.ReceiptNumber), strings.ToLower(filter.Query)) {
				continue
			}
		}
		results = append(results, s)
	}

	return results, nil
}

func (r *saleRepository) Insert(tx *masterkeeper.Transaction, sale Sale) error {
	return r.saleTable.Insert(tx, sale)
}

func (r *saleRepository) InsertItem(tx *masterkeeper.Transaction, item SaleItem) error {
	return r.itemTable.Insert(tx, item)
}

func (r *saleRepository) Update(tx *masterkeeper.Transaction, sale Sale) error {
	return r.saleTable.Update(tx, sale)
}

func (r *saleRepository) GetNextSequenceValue(tx *masterkeeper.Transaction) (int64, error) {
	seq, found, err := r.seqTable.FindByID(tx, ReceiptSequenceID)
	if err != nil {
		return 0, err
	}

	if !found {
		seq = Sequence{
			ID:        ReceiptSequenceID,
			Value:     1,
			UpdatedAt: time.Now(),
		}
		if err := r.seqTable.Insert(tx, seq); err != nil {
			return 0, err
		}
		return 1, nil
	}

	seq.Value++
	seq.UpdatedAt = time.Now()
	if err := r.seqTable.Update(tx, seq); err != nil {
		return 0, err
	}

	return seq.Value, nil
}
