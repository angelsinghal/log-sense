package middleware

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/angelsinghal/logsense/internal/api/httputil"
	"github.com/angelsinghal/logsense/internal/auth"
	"github.com/angelsinghal/logsense/internal/models"
)

func Authenticate(jwtManager *auth.JWTManager, cookieCfg auth.CookieConfig) gin.HandlerFunc {
	return func(c *gin.Context) {
		token := auth.TokenFromRequest(c.Request, cookieCfg.Name)
		if token == "" {
			httputil.AbortWithError(c, http.StatusUnauthorized, "authentication required")
			return
		}

		claims, err := jwtManager.Parse(token)
		if err != nil {
			if errors.Is(err, auth.ErrInvalidToken) {
				httputil.AbortWithError(c, http.StatusUnauthorized, "invalid or expired session")
				return
			}
			httputil.AbortWithError(c, http.StatusUnauthorized, "authentication failed")
			return
		}

		SetClaims(c, claims)
		c.Next()
	}
}

func RequireAdmin() gin.HandlerFunc {
	return func(c *gin.Context) {
		claims := MustClaims(c)
		if claims == nil {
			httputil.AbortWithError(c, http.StatusUnauthorized, "authentication required")
			return
		}
		if claims.Role != models.RoleAdmin {
			httputil.AbortWithError(c, http.StatusForbidden, "admin access required")
			return
		}
		c.Next()
	}
}
