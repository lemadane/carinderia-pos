package sale

import (
	"context"
	"os"
	"testing"

	"github.com/lemadane/carinderia.pos/internal/product"
	"github.com/lemadane/masterkeeper"
)

func TestSaleCreationAndValidation(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "carinderia-sale-test-*")
	if err != nil {
		t.Fatalf("create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	opts := masterkeeper.DefaultOptions()
	opts.RegisterTypes(Sale{}, SaleItem{}, Sequence{}, product.Product{})
	db, err := masterkeeper.Open(tempDir, opts)
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	defer db.Close()

	productRepo, err := product.NewProductRepository(db)
	if err != nil {
		t.Fatalf("init product repo: %v", err)
	}

	repo, err := NewSaleRepository(db)
	if err != nil {
		t.Fatalf("init sale repo: %v", err)
	}

	service := NewSaleService(repo, productRepo)

	// Seed products
	err = db.Transaction(func(tx *masterkeeper.Transaction) error {
		p1 := product.Product{
			ID:            "prod-1",
			Code:          "ADB01",
			Name:          "Adobo",
			Category:      "Ulam",
			PriceCentavos: 12000,
			IsAvailable:   true,
		}
		p2 := product.Product{
			ID:            "prod-2",
			Code:          "RCE01",
			Name:          "Rice",
			Category:      "Extra",
			PriceCentavos: 2000,
			IsAvailable:   true,
		}
		p3 := product.Product{
			ID:            "prod-3",
			Code:          "UNA01",
			Name:          "Unavailable Dish",
			Category:      "Ulam",
			PriceCentavos: 10000,
			IsAvailable:   false, // UNAVAILABLE
		}
		_ = productRepo.Insert(tx, p1)
		_ = productRepo.Insert(tx, p2)
		_ = productRepo.Insert(tx, p3)
		return nil
	})
	if err != nil {
		t.Fatalf("seed products failed: %v", err)
	}

	// 1. Successful sale creation (Cash payment)
	cartJSON := `[{"product_id":"prod-1","quantity":2},{"product_id":"prod-2","quantity":3}]`
	dto := CreateSaleDTO{
		CartJSON:         cartJSON,
		DiscountPeso:     "20.00", // 2000 centavos
		PaymentMethod:    PayMethodCash,
		CashReceivedPeso: "300.00", // 30000 centavos
		Notes:            "Table 4",
	}

	// Recalculation expectation:
	// Subtotal: (12000 * 2) + (2000 * 3) = 24000 + 6000 = 30000 centavos (₱300.00)
	// Discount: 2000 centavos (₱20.00)
	// Total: 30000 - 2000 = 28000 centavos (₱280.00)
	// Cash Received: 30000 centavos (₱300.00)
	// Change: 30000 - 28000 = 2000 centavos (₱20.00)
	// Item Count: 2 + 3 = 5

	sale, err := service.Create(context.Background(), db, dto)
	if err != nil {
		t.Fatalf("failed to create sale: %v", err)
	}

	if sale.SubtotalCentavos != 30000 {
		t.Errorf("expected subtotal 30000, got %d", sale.SubtotalCentavos)
	}
	if sale.TotalCentavos != 28000 {
		t.Errorf("expected total 28000, got %d", sale.TotalCentavos)
	}
	if sale.ChangeCentavos != 2000 {
		t.Errorf("expected change 2000, got %d", sale.ChangeCentavos)
	}
	if sale.ItemCount != 5 {
		t.Errorf("expected item count 5, got %d", sale.ItemCount)
	}
	if sale.ReceiptNumber == "" {
		t.Error("expected generated receipt number, got empty")
	}

	// Verify sale items list
	items, err := repo.FindItemsBySaleID(nil, sale.ID)
	if err != nil {
		t.Fatalf("failed to find items: %v", err)
	}
	if len(items) != 2 {
		t.Errorf("expected 2 sale items, got %d", len(items))
	}

	// Check snapshots
	for _, item := range items {
		if item.ProductID == "prod-1" {
			if item.ProductCodeSnapshot != "ADB01" || item.ProductNameSnapshot != "Adobo" {
				t.Errorf("invalid product snapshot: %+v", item)
			}
			if item.UnitPriceCentavos != 12000 || item.LineTotalCentavos != 24000 {
				t.Errorf("invalid pricing snapshot: %+v", item)
			}
		}
	}

	// 2. Reject Insufficient Cash received
	insufficientDTO := dto
	insufficientDTO.CashReceivedPeso = "250.00" // 25000 centavos, which is < 28000 total

	_, err = service.Create(context.Background(), db, insufficientDTO)
	if err == nil {
		t.Error("expected insufficient cash error, got nil")
	}

	// 3. Reject Unavailable Product
	unavailableCart := `[{"product_id":"prod-3","quantity":1}]`
	unavailableDTO := dto
	unavailableDTO.CartJSON = unavailableCart

	_, err = service.Create(context.Background(), db, unavailableDTO)
	if err == nil {
		t.Error("expected unavailable product error, got nil")
	}

	// 4. Void Sale
	err = service.Void(context.Background(), db, sale.ID)
	if err != nil {
		t.Fatalf("failed to void sale: %v", err)
	}

	voidedSale, found, err := repo.FindByID(nil, sale.ID)
	if err != nil || !found {
		t.Fatalf("failed to find voided sale: %v", err)
	}

	if voidedSale.Status != StatusVoided {
		t.Errorf("expected status to be voided, got %q", voidedSale.Status)
	}
}
