package auth

import (
	"github.com/golang-jwt/jwt/v5"
	"github.com/angelsinghal/logsense/internal/models"
)

type Claims struct {
	UserID         string           `json:"user_id"`
	OrganizationID string           `json:"organization_id"`
	Email          string           `json:"email"`
	Role           models.UserRole  `json:"role"`
	jwt.RegisteredClaims
}
