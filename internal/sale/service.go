package sale

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/lemadane/carinderia.pos/internal/httperror"
	"github.com/lemadane/carinderia.pos/internal/idgen"
	"github.com/lemadane/carinderia.pos/internal/money"
	"github.com/lemadane/carinderia.pos/internal/product"
	"github.com/lemadane/masterkeeper"
)

type CartItemDTO struct {
	ProductID string `json:"product_id"`
	Quantity  int    `json:"quantity"`
}

type CreateSaleDTO struct {
	CartJSON          string
	DiscountPeso      string
	PaymentMethod     string
	CashReceivedPeso  string
	Notes             string
}

type SaleService interface {
	Create(ctx context.Context, db *masterkeeper.Database, dto CreateSaleDTO) (Sale, error)
	Void(ctx context.Context, db *masterkeeper.Database, id string) error
}

type saleService struct {
	repo        SaleRepository
	productRepo product.ProductRepository
}

func NewSaleService(repo SaleRepository, productRepo product.ProductRepository) SaleService {
	return &saleService{
		repo:        repo,
		productRepo: productRepo,
	}
}

func (s *saleService) Create(ctx context.Context, db *masterkeeper.Database, dto CreateSaleDTO) (Sale, error) {
	// 1. Parse Cart Items
	var items []CartItemDTO
	if err := json.Unmarshal([]byte(dto.CartJSON), &items); err != nil {
		return Sale{}, fmt.Errorf("%w: invalid cart JSON format", httperror.ErrInvalidCart)
	}

	if len(items) == 0 {
		return Sale{}, httperror.ErrInvalidCart
	}

	// 2. Parse money inputs
	discountCentavos, err := money.ParsePesoStringToCentavos(dto.DiscountPeso)
	if err != nil {
		discountCentavos = 0
	}
	if discountCentavos < 0 {
		return Sale{}, fmt.Errorf("%w: discount cannot be negative", httperror.ErrInvalidCart)
	}

	var cashReceived int64
	if dto.PaymentMethod == PayMethodCash {
		cashReceived, err = money.ParsePesoStringToCentavos(dto.CashReceivedPeso)
		if err != nil {
			return Sale{}, httperror.ErrInsufficientCash
		}
	}

	if dto.PaymentMethod != PayMethodCash && dto.PaymentMethod != PayMethodGCash && dto.PaymentMethod != PayMethodOther {
		return Sale{}, fmt.Errorf("%w: invalid payment method", httperror.ErrInvalidCart)
	}

	var createdSale Sale

	// 3. Database Transaction
	err = db.Transaction(func(tx *masterkeeper.Transaction) error {
		var subtotal int64
		var itemCount int
		var saleItems []SaleItem

		saleID, txErr := idgen.GenerateUUID()
		if txErr != nil {
			return txErr
		}

		// Validate products and compute totals
		for _, cartItem := range items {
			if cartItem.Quantity <= 0 {
				return httperror.ErrInvalidCart
			}

			p, found, txErr := s.productRepo.FindByID(tx, cartItem.ProductID)
			if txErr != nil {
				return txErr
			}
			if !found || p.IsArchived || !p.IsAvailable {
				return httperror.ErrProductUnavailable
			}

			lineTotal := p.PriceCentavos * int64(cartItem.Quantity)
			subtotal += lineTotal
			itemCount += cartItem.Quantity

			itemID, txErr := idgen.GenerateUUID()
			if txErr != nil {
				return txErr
			}

			saleItems = append(saleItems, SaleItem{
				ID:                  itemID,
				SaleID:              saleID,
				ProductID:           p.ID,
				ProductCodeSnapshot: p.Code,
				ProductNameSnapshot: p.Name,
				UnitPriceCentavos:   p.PriceCentavos,
				Quantity:            cartItem.Quantity,
				LineTotalCentavos:   lineTotal,
			})
		}

		// Apply discount
		total := subtotal - discountCentavos
		if total < 0 {
			total = 0
		}

		var change int64
		if dto.PaymentMethod == PayMethodCash {
			if cashReceived < total {
				return httperror.ErrInsufficientCash
			}
			change = cashReceived - total
		}

		// Generate sequential receipt number
		seqVal, txErr := s.repo.GetNextSequenceValue(tx)
		if txErr != nil {
			return txErr
		}
		// e.g. CRD-20260727-000001
		dateStr := time.Now().Format("20060102")
		receiptNum := fmt.Sprintf("CRD-%s-%06d", dateStr, seqVal)

		createdSale = Sale{
			ID:               saleID,
			ReceiptNumber:    receiptNum,
			Status:           StatusCompleted,
			PaymentMethod:    dto.PaymentMethod,
			SubtotalCentavos: subtotal,
			DiscountCentavos: discountCentavos,
			TotalCentavos:    total,
			CashReceived:     cashReceived,
			ChangeCentavos:   change,
			ItemCount:        itemCount,
			Notes:            dto.Notes,
			CreatedAt:        time.Now(),
		}

		// Insert Sale
		if txErr := s.repo.Insert(tx, createdSale); txErr != nil {
			return txErr
		}

		// Insert SaleItems
		for _, item := range saleItems {
			if txErr := s.repo.InsertItem(tx, item); txErr != nil {
				return txErr
			}
		}

		return nil
	})

	if err != nil {
		return Sale{}, err
	}

	return createdSale, nil
}

func (s *saleService) Void(ctx context.Context, db *masterkeeper.Database, id string) error {
	return db.Transaction(func(tx *masterkeeper.Transaction) error {
		sale, found, txErr := s.repo.FindByID(tx, id)
		if txErr != nil {
			return txErr
		}
		if !found {
			return httperror.ErrSaleNotFound
		}

		sale.Status = StatusVoided
		return s.repo.Update(tx, sale)
	})
}

// Helpers for templates
func (s Sale) SubtotalFormatted() string {
	return money.CentavosToPesoString(s.SubtotalCentavos)
}

func (s Sale) DiscountFormatted() string {
	return money.CentavosToPesoString(s.DiscountCentavos)
}

func (s Sale) TotalFormatted() string {
	return money.CentavosToPesoString(s.TotalCentavos)
}

func (s Sale) CashReceivedFormatted() string {
	return money.CentavosToPesoString(s.CashReceived)
}

func (s Sale) ChangeFormatted() string {
	return money.CentavosToPesoString(s.ChangeCentavos)
}

func (s Sale) TimeFormatted() string {
	// Format nicely for Philippine timezone (assuming timezone was set correctly)
	return s.CreatedAt.Format("Jan 02, 2006 03:04 PM")
}

func (si SaleItem) PriceFormatted() string {
	return money.CentavosToPesoString(si.UnitPriceCentavos)
}

func (si SaleItem) TotalFormatted() string {
	return money.CentavosToPesoString(si.LineTotalCentavos)
}
