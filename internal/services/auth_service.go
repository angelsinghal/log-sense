package services

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/angelsinghal/logsense/internal/auth"
	"github.com/angelsinghal/logsense/internal/db"
	"github.com/angelsinghal/logsense/internal/models"
)

type AuthService struct {
	pg         *db.PGPool
	jwt        *auth.JWTManager
	cookieCfg  auth.CookieConfig
}

func NewAuthService(pg *db.PGPool, jwt *auth.JWTManager, cookieCfg auth.CookieConfig) *AuthService {
	return &AuthService{
		pg:        pg,
		jwt:       jwt,
		cookieCfg: cookieCfg,
	}
}

func (s *AuthService) CookieConfig() auth.CookieConfig {
	return s.cookieCfg
}

func (s *AuthService) RegisterAdmin(ctx context.Context, req models.RegisterAdminRequest) (models.UserProfile, string, time.Time, error) {
	count, err := s.pg.CountUsers(ctx)
	if err != nil {
		return models.UserProfile{}, "", time.Time{}, err
	}
	if count > 0 {
		return models.UserProfile{}, "", time.Time{}, db.ErrBootstrapComplete
	}

	hash, err := auth.HashPassword(req.Password)
	if err != nil {
		return models.UserProfile{}, "", time.Time{}, err
	}

	org, err := s.pg.CreateOrganization(ctx, req.OrganizationName)
	if err != nil {
		return models.UserProfile{}, "", time.Time{}, err
	}

	user, err := s.pg.CreateUser(ctx, models.User{
		ID:             uuid.NewString(),
		OrganizationID: org.ID,
		Email:          strings.TrimSpace(strings.ToLower(req.Email)),
		PasswordHash:   hash,
		Name:           strings.TrimSpace(req.Name),
		Role:           models.RoleAdmin,
	})
	if err != nil {
		return models.UserProfile{}, "", time.Time{}, err
	}

	token, expires, err := s.issueToken(user)
	if err != nil {
		return models.UserProfile{}, "", time.Time{}, err
	}

	profile := models.UserProfile{
		ID:               user.ID,
		Email:            user.Email,
		Name:             user.Name,
		Role:             user.Role,
		OrganizationID:   org.ID,
		OrganizationName: org.Name,
	}
	return profile, token, expires, nil
}

func (s *AuthService) Login(ctx context.Context, req models.LoginRequest) (models.UserProfile, string, time.Time, error) {
	user, err := s.pg.GetUserByEmail(ctx, req.Email)
	if err != nil {
		if errors.Is(err, db.ErrUserNotFound) {
			return models.UserProfile{}, "", time.Time{}, auth.ErrInvalidPassword
		}
		return models.UserProfile{}, "", time.Time{}, err
	}

	if err := auth.CheckPassword(user.PasswordHash, req.Password); err != nil {
		return models.UserProfile{}, "", time.Time{}, auth.ErrInvalidPassword
	}

	org, err := s.pg.GetOrganizationByID(ctx, user.OrganizationID)
	if err != nil {
		return models.UserProfile{}, "", time.Time{}, err
	}

	token, expires, err := s.issueToken(user)
	if err != nil {
		return models.UserProfile{}, "", time.Time{}, err
	}

	profile := models.UserProfile{
		ID:               user.ID,
		Email:            user.Email,
		Name:             user.Name,
		Role:             user.Role,
		OrganizationID:   org.ID,
		OrganizationName: org.Name,
	}
	return profile, token, expires, nil
}

func (s *AuthService) GetProfile(ctx context.Context, userID string) (models.UserProfile, error) {
	user, err := s.pg.GetUserByID(ctx, userID)
	if err != nil {
		return models.UserProfile{}, err
	}

	org, err := s.pg.GetOrganizationByID(ctx, user.OrganizationID)
	if err != nil {
		return models.UserProfile{}, err
	}

	return models.UserProfile{
		ID:               user.ID,
		Email:            user.Email,
		Name:             user.Name,
		Role:             user.Role,
		OrganizationID:   org.ID,
		OrganizationName: org.Name,
	}, nil
}

func (s *AuthService) issueToken(user models.User) (string, time.Time, error) {
	expires := time.Now().UTC().Add(s.jwt.Expiration())
	token, err := s.jwt.Generate(user.ID, user.OrganizationID, user.Email, user.Role)
	if err != nil {
		return "", time.Time{}, fmt.Errorf("issue token: %w", err)
	}
	return token, expires, nil
}
