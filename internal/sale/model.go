package sale

import "time"

const (
	StatusCompleted = "completed"
	StatusVoided    = "voided"

	PayMethodCash  = "cash"
	PayMethodGCash = "gcash"
	PayMethodOther = "other"

	ReceiptSequenceID = "receipt-sequence"
)

type Sale struct {
	ID               string    `keeper:"id"`
	ReceiptNumber    string    `keeper:"unique"`
	Status           string    `keeper:"index"`
	PaymentMethod    string    `keeper:"index"`
	SubtotalCentavos int64
	DiscountCentavos int64
	TotalCentavos    int64
	CashReceived     int64
	ChangeCentavos   int64
	ItemCount        int
	Notes            string
	CreatedAt        time.Time `keeper:"ordered"`
}

type SaleItem struct {
	ID                  string `keeper:"id"`
	SaleID              string `keeper:"index"`
	ProductID           string `keeper:"index"`
	ProductCodeSnapshot string
	ProductNameSnapshot string
	UnitPriceCentavos   int64
	Quantity            int
	LineTotalCentavos   int64
}

type Sequence struct {
	ID        string `keeper:"id"`
	Value     int64
	UpdatedAt time.Time
}
