package domain

import (
	"time"

	"github.com/shopspring/decimal"
)

type Transaction struct {
	ID                  int64           `json:"id"`
	RequestID           string          `json:"request_id"`
	CustomerPAN         string          `json:"customer_pan"`
	Amount              decimal.Decimal `json:"amount"`
	TransactionDatetime time.Time       `json:"transaction_datetime"`
	RRN                 string          `json:"rrn"`
	BillNumber          string          `json:"bill_number"`
	CustomerName        string          `json:"customer_name"`
	MerchantID          string          `json:"merchant_id"`
	MerchantName        string          `json:"merchant_name"`
	MerchantCity        string          `json:"merchant_city"`
	CurrencyCode        string          `json:"currency_code"`
	PaymentStatus       string          `json:"payment_status"`
	PaymentDescription  string          `json:"payment_description"`
	CreatedAt           time.Time       `json:"created_at"`
	UpdatedAt           time.Time       `json:"updated_at"`
}
