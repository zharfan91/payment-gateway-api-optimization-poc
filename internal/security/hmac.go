package security

import (
	"crypto/hmac"
	"crypto/sha512"
	"encoding/base64"
)

func GenerateHMACSHA512Base64(message, key string) string {
	mac := hmac.New(sha512.New, []byte(key))
	mac.Write([]byte(message))
	return base64.StdEncoding.EncodeToString(mac.Sum(nil))
}

func VerifyHMACSHA512Base64(signature, message, key string) bool {
	expectedMAC := hmac.New(sha512.New, []byte(key))
	expectedMAC.Write([]byte(message))

	provided, err := base64.StdEncoding.DecodeString(signature)
	if err != nil {
		return false
	}
	return hmac.Equal(provided, expectedMAC.Sum(nil))
}
