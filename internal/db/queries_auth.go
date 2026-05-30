package db

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/angelsinghal/logsense/internal/models"
)

var (
	ErrUserNotFound       = errors.New("user not found")
	ErrUserExists         = errors.New("user already exists")
	ErrOrganizationExists = errors.New("organization already exists")
	ErrBootstrapComplete  = errors.New("admin already registered; bootstrap is closed")
)

func (p *PGPool) CountUsers(ctx context.Context) (int64, error) {
	var count int64
	err := p.Pool.QueryRow(ctx, `SELECT COUNT(*) FROM users`).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("count users: %w", err)
	}
	return count, nil
}

func (p *PGPool) CreateOrganization(ctx context.Context, name string) (models.Organization, error) {
	org := models.Organization{
		ID:   uuid.NewString(),
		Name: strings.TrimSpace(name),
	}

	row := p.Pool.QueryRow(ctx, `
		INSERT INTO organizations (id, name)
		VALUES ($1, $2)
		RETURNING id, name, created_at
	`, org.ID, org.Name)

	if err := row.Scan(&org.ID, &org.Name, &org.CreatedAt); err != nil {
		if isUniqueViolation(err) {
			return models.Organization{}, ErrOrganizationExists
		}
		return models.Organization{}, fmt.Errorf("create organization: %w", err)
	}
	return org, nil
}

func (p *PGPool) CreateUser(ctx context.Context, user models.User) (models.User, error) {
	row := p.Pool.QueryRow(ctx, `
		INSERT INTO users (id, organization_id, email, password_hash, name, role)
		VALUES ($1, $2, LOWER($3), $4, $5, $6)
		RETURNING id, organization_id, email, password_hash, name, role, created_at
	`, user.ID, user.OrganizationID, user.Email, user.PasswordHash, user.Name, string(user.Role))

	created, err := scanUser(row)
	if err != nil {
		if isUniqueViolation(err) {
			return models.User{}, ErrUserExists
		}
		return models.User{}, fmt.Errorf("create user: %w", err)
	}
	return created, nil
}

func (p *PGPool) GetUserByEmail(ctx context.Context, email string) (models.User, error) {
	row := p.Pool.QueryRow(ctx, `
		SELECT id, organization_id, email, password_hash, name, role, created_at
		FROM users
		WHERE LOWER(email) = LOWER($1)
	`, email)

	user, err := scanUser(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return models.User{}, ErrUserNotFound
		}
		return models.User{}, fmt.Errorf("get user by email: %w", err)
	}
	return user, nil
}

func (p *PGPool) GetUserByID(ctx context.Context, id string) (models.User, error) {
	row := p.Pool.QueryRow(ctx, `
		SELECT id, organization_id, email, password_hash, name, role, created_at
		FROM users
		WHERE id = $1
	`, id)

	user, err := scanUser(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return models.User{}, ErrUserNotFound
		}
		return models.User{}, fmt.Errorf("get user by id: %w", err)
	}
	return user, nil
}

func (p *PGPool) GetOrganizationByID(ctx context.Context, id string) (models.Organization, error) {
	var org models.Organization
	err := p.Pool.QueryRow(ctx, `
		SELECT id, name, created_at FROM organizations WHERE id = $1
	`, id).Scan(&org.ID, &org.Name, &org.CreatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return models.Organization{}, errors.New("organization not found")
		}
		return models.Organization{}, fmt.Errorf("get organization: %w", err)
	}
	return org, nil
}

func scanUser(row rowScanner) (models.User, error) {
	var user models.User
	var role string
	err := row.Scan(
		&user.ID,
		&user.OrganizationID,
		&user.Email,
		&user.PasswordHash,
		&user.Name,
		&role,
		&user.CreatedAt,
	)
	if err != nil {
		return models.User{}, err
	}
	user.Role = models.UserRole(role)
	return user, nil
}

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}
