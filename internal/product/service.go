package product

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/lemadane/carinderia.pos/internal/httperror"
	"github.com/lemadane/carinderia.pos/internal/idgen"
	"github.com/lemadane/carinderia.pos/internal/money"
	"github.com/lemadane/masterkeeper"
)

type ProductDTO struct {
	Code        string
	Name        string
	Category    string
	Description string
	PriceRaw    string
	IsAvailable bool
}

type ProductService interface {
	Create(ctx context.Context, db *masterkeeper.Database, dto ProductDTO) (Product, error)
	Update(ctx context.Context, db *masterkeeper.Database, id string, dto ProductDTO) (Product, error)
	Archive(ctx context.Context, db *masterkeeper.Database, id string) error
	ToggleAvailability(ctx context.Context, db *masterkeeper.Database, id string) (Product, error)
}

type productService struct {
	repo ProductRepository
}

func NewProductService(repo ProductRepository) ProductService {
	return &productService{repo: repo}
}

func (s *productService) Create(ctx context.Context, db *masterkeeper.Database, dto ProductDTO) (Product, error) {
	// 1. Validation
	fields := make(map[string]string)
	dto.Code = strings.ToUpper(strings.TrimSpace(dto.Code))
	dto.Name = strings.TrimSpace(dto.Name)
	dto.Category = strings.TrimSpace(dto.Category)

	if dto.Code == "" {
		fields["code"] = "Product code is required."
	}
	if dto.Name == "" {
		fields["name"] = "Product name is required."
	}
	if dto.Category == "" {
		fields["category"] = "Category is required."
	}

	priceCentavos, err := money.ParsePesoStringToCentavos(dto.PriceRaw)
	if err != nil {
		fields["price"] = "Invalid price format. Use e.g. 120.50"
	} else if priceCentavos < 0 {
		fields["price"] = "Price cannot be negative."
	}

	if len(fields) > 0 {
		return Product{}, httperror.NewValidation(fields)
	}

	// 2. Database transaction
	var p Product
	err = db.Transaction(func(tx *masterkeeper.Transaction) error {
		// Check unique product code
		existing, found, txErr := s.repo.FindByCode(tx, dto.Code)
		if txErr != nil {
			return txErr
		}
		if found && !existing.IsArchived {
			return httperror.New(httperror.ErrDuplicateProductCode)
		}

		uuid, txErr := idgen.GenerateUUID()
		if txErr != nil {
			return txErr
		}

		p = Product{
			ID:            uuid,
			Code:          dto.Code,
			Name:          dto.Name,
			Category:      dto.Category,
			Description:   dto.Description,
			PriceCentavos: priceCentavos,
			IsAvailable:   dto.IsAvailable,
			IsArchived:    false,
			CreatedAt:     time.Now(),
			UpdatedAt:     time.Now(),
		}

		return s.repo.Insert(tx, p)
	})

	if err != nil {
		return Product{}, err
	}

	return p, nil
}

func (s *productService) Update(ctx context.Context, db *masterkeeper.Database, id string, dto ProductDTO) (Product, error) {
	// 1. Validation
	fields := make(map[string]string)
	dto.Code = strings.ToUpper(strings.TrimSpace(dto.Code))
	dto.Name = strings.TrimSpace(dto.Name)
	dto.Category = strings.TrimSpace(dto.Category)

	if dto.Code == "" {
		fields["code"] = "Product code is required."
	}
	if dto.Name == "" {
		fields["name"] = "Product name is required."
	}
	if dto.Category == "" {
		fields["category"] = "Category is required."
	}

	priceCentavos, err := money.ParsePesoStringToCentavos(dto.PriceRaw)
	if err != nil {
		fields["price"] = "Invalid price format. Use e.g. 120.50"
	} else if priceCentavos < 0 {
		fields["price"] = "Price cannot be negative."
	}

	if len(fields) > 0 {
		return Product{}, httperror.NewValidation(fields)
	}

	// 2. Database transaction
	var p Product
	err = db.Transaction(func(tx *masterkeeper.Transaction) error {
		// Find current product
		curr, found, txErr := s.repo.FindByID(tx, id)
		if txErr != nil {
			return txErr
		}
		if !found || curr.IsArchived {
			return httperror.New(httperror.ErrProductNotFound)
		}

		// Check code uniqueness
		existing, foundCode, txErr := s.repo.FindByCode(tx, dto.Code)
		if txErr != nil {
			return txErr
		}
		if foundCode && existing.ID != id && !existing.IsArchived {
			return httperror.New(httperror.ErrDuplicateProductCode)
		}

		p = curr
		p.Code = dto.Code
		p.Name = dto.Name
		p.Category = dto.Category
		p.Description = dto.Description
		p.PriceCentavos = priceCentavos
		p.IsAvailable = dto.IsAvailable
		p.UpdatedAt = time.Now()

		return s.repo.Update(tx, p)
	})

	if err != nil {
		return Product{}, err
	}

	return p, nil
}

func (s *productService) Archive(ctx context.Context, db *masterkeeper.Database, id string) error {
	return db.Transaction(func(tx *masterkeeper.Transaction) error {
		curr, found, txErr := s.repo.FindByID(tx, id)
		if txErr != nil {
			return txErr
		}
		if !found {
			return httperror.New(httperror.ErrProductNotFound)
		}

		curr.IsArchived = true
		curr.IsAvailable = false
		curr.UpdatedAt = time.Now()

		return s.repo.Update(tx, curr)
	})
}

func (s *productService) ToggleAvailability(ctx context.Context, db *masterkeeper.Database, id string) (Product, error) {
	var p Product
	err := db.Transaction(func(tx *masterkeeper.Transaction) error {
		curr, found, txErr := s.repo.FindByID(tx, id)
		if txErr != nil {
			return txErr
		}
		if !found {
			return httperror.New(httperror.ErrProductNotFound)
		}

		curr.IsAvailable = !curr.IsAvailable
		curr.UpdatedAt = time.Now()

		p = curr
		return s.repo.Update(tx, curr)
	})

	return p, err
}

// Helpers for PTE templates formatting
func (p Product) PriceFormatted() string {
	return money.CentavosToPesoString(p.PriceCentavos)
}

func (p Product) PriceFormattedRaw() string {
	// Format to 2 decimal places e.g. 120.00
	return fmt.Sprintf("%.2f", float64(p.PriceCentavos)/100.0)
}
