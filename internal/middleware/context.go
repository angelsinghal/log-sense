package middleware

import (
	"github.com/gin-gonic/gin"
	"github.com/angelsinghal/logsense/internal/auth"
)

type contextKey string

const claimsKey contextKey = "auth_claims"

func SetClaims(c *gin.Context, claims *auth.Claims) {
	c.Set(string(claimsKey), claims)
}

func GetClaims(c *gin.Context) (*auth.Claims, bool) {
	value, ok := c.Get(string(claimsKey))
	if !ok {
		return nil, false
	}
	claims, ok := value.(*auth.Claims)
	return claims, ok
}

func MustClaims(c *gin.Context) *auth.Claims {
	claims, ok := GetClaims(c)
	if !ok || claims == nil {
		return nil
	}
	return claims
}
