package services

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/angelsinghal/logsense/internal/auth"
	"github.com/angelsinghal/logsense/internal/db"
	"github.com/angelsinghal/logsense/internal/models"
)

var (
	ErrForbiddenRole       = errors.New("only developer accounts can be created")
	ErrOrganizationMismatch = errors.New("cannot manage users outside your organization")
)

type UserService struct {
	pg *db.PGPool
}

func NewUserService(pg *db.PGPool) *UserService {
	return &UserService{pg: pg}
}

func (s *UserService) ListUsers(ctx context.Context, organizationID string) ([]models.UserResponse, error) {
	users, err := s.pg.ListUsersByOrganization(ctx, organizationID)
	if err != nil {
		return nil, err
	}

	responses := make([]models.UserResponse, len(users))
	for i, user := range users {
		responses[i] = models.UserToResponse(user)
	}
	return responses, nil
}

func (s *UserService) CreateDeveloper(
	ctx context.Context,
	adminOrganizationID string,
	req models.CreateDeveloperRequest,
) (models.UserResponse, error) {
	hash, err := auth.HashPassword(req.Password)
	if err != nil {
		return models.UserResponse{}, err
	}

	user, err := s.pg.CreateUser(ctx, models.User{
		ID:             uuid.NewString(),
		OrganizationID: adminOrganizationID,
		Email:          strings.TrimSpace(strings.ToLower(req.Email)),
		PasswordHash:   hash,
		Name:           strings.TrimSpace(req.Name),
		Role:           models.RoleDeveloper,
	})
	if err != nil {
		return models.UserResponse{}, err
	}

	return models.UserToResponse(user), nil
}

func ValidateAdminOrganization(claimsOrgID, targetOrgID string) error {
	if claimsOrgID != targetOrgID {
		return fmt.Errorf("%w", ErrOrganizationMismatch)
	}
	return nil
}
