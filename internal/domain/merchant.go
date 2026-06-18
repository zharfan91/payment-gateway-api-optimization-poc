package domain

import "time"

type Merchant struct {
	ID               int64     `json:"id"`
	MerchantID       string    `json:"merchant_id"`
	ClientID         string    `json:"client_id"`
	ClientSecretHash string    `json:"client_secret_hash"`
	Name             string    `json:"name"`
	Status           string    `json:"status"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

func (m Merchant) IsActive() bool {
	return m.Status == "active"
}
