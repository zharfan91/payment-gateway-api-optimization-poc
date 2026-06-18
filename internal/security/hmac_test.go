package security

import "testing"

func TestHMACSHA512Base64(t *testing.T) {
	message := "XwVjF5zfuHhrDZuW:123456789012:008800223497"
	key := "speskilltest"

	signature := GenerateHMACSHA512Base64(message, key)
	if signature == "" {
		t.Fatal("expected signature")
	}
	if !VerifyHMACSHA512Base64(signature, message, key) {
		t.Fatal("expected valid signature")
	}
	if VerifyHMACSHA512Base64(signature, message+":tampered", key) {
		t.Fatal("expected tampered message to fail")
	}
	if VerifyHMACSHA512Base64("not-base64", message, key) {
		t.Fatal("expected invalid base64 signature to fail")
	}
}
