package dto

type TransactionNotificationRequest struct {
	RequestID           string `json:"request_id" binding:"required"`
	CustomerPAN         string `json:"customer_pan" binding:"required"`
	Amount              string `json:"amount" binding:"required"`
	TransactionDatetime string `json:"transaction_datetime" binding:"required"`
	RRN                 string `json:"rrn" binding:"required"`
	BillNumber          string `json:"bill_number" binding:"required"`
	CustomerName        string `json:"customer_name" binding:"required"`
	MerchantID          string `json:"merchant_id" binding:"required"`
	MerchantName        string `json:"merchant_name" binding:"required"`
	MerchantCity        string `json:"merchant_city" binding:"required"`
	CurrencyCode        string `json:"currency_code" binding:"required"`
	PaymentStatus       string `json:"payment_status" binding:"required"`
	PaymentDescription  string `json:"payment_description" binding:"required"`
}

type CheckStatusRequest struct {
	RequestID  string `json:"request_id" binding:"required"`
	BillNumber string `json:"bill_number" binding:"required"`
}

type CheckStatusResponse struct {
	Code                string  `json:"code"`
	Message             string  `json:"message"`
	RequestID           string  `json:"request_id"`
	CustomerPAN         string  `json:"customer_pan"`
	Amount              float64 `json:"amount"`
	TransactionDatetime string  `json:"transaction_datetime"`
	RRN                 string  `json:"rrn"`
	BillNumber          string  `json:"bill_number"`
	CustomerName        string  `json:"customer_name"`
	MerchantID          string  `json:"merchant_id"`
	MerchantName        string  `json:"merchant_name"`
	MerchantCity        string  `json:"merchant_city"`
	CurrencyCode        string  `json:"currency_code"`
	PaymentStatus       string  `json:"payment_status"`
	PaymentDescription  string  `json:"payment_description"`
}
