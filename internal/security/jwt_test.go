package security

import (
	"testing"
	"time"

	"payment-gateway-api-optimization-poc/internal/domain"
)

func TestJWTGenerateAndValidate(t *testing.T) {
	manager := NewJWTManager("unit-test-secret", "payment-gateway-api")
	merchant := domain.Merchant{MerchantID: "008800223497", ClientID: "merchant-client-id"}

	token, err := manager.GenerateToken(merchant, time.Hour)
	if err != nil {
		t.Fatalf("generate token: %v", err)
	}
	claims, err := manager.ValidateToken(token)
	if err != nil {
		t.Fatalf("validate token: %v", err)
	}
	if claims.MerchantID != merchant.MerchantID || claims.ClientID != merchant.ClientID {
		t.Fatalf("unexpected claims: %#v", claims)
	}
}

func TestJWTRejectsInvalidToken(t *testing.T) {
	manager := NewJWTManager("unit-test-secret", "payment-gateway-api")
	if _, err := manager.ValidateToken("invalid.token.value"); err == nil {
		t.Fatal("expected invalid token error")
	}
}
