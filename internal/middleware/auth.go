package middleware

import (
	"net/http"
	"strings"

	"payment-gateway-api-optimization-poc/internal/dto"
	"payment-gateway-api-optimization-poc/internal/security"

	"github.com/gin-gonic/gin"
)

const ClaimsKey = "jwt_claims"

func Auth(jwtManager *security.JWTManager) gin.HandlerFunc {
	return func(c *gin.Context) {
		header := c.GetHeader("Authorization")
		if header == "" || !strings.HasPrefix(header, "Bearer ") {
			c.AbortWithStatusJSON(http.StatusUnauthorized, dto.ErrorResponse{Code: "UNAUTHORIZED", Message: "missing bearer token"})
			return
		}
		token := strings.TrimSpace(strings.TrimPrefix(header, "Bearer "))
		if token == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, dto.ErrorResponse{Code: "UNAUTHORIZED", Message: "missing bearer token"})
			return
		}
		claims, err := jwtManager.ValidateToken(token)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, dto.ErrorResponse{Code: "UNAUTHORIZED", Message: "invalid bearer token"})
			return
		}
		c.Set(ClaimsKey, claims)
		c.Next()
	}
}

func Claims(c *gin.Context) (*security.Claims, bool) {
	value, exists := c.Get(ClaimsKey)
	if !exists {
		return nil, false
	}
	claims, ok := value.(*security.Claims)
	return claims, ok
}
