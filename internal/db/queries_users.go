package db

import (
	"context"
	"fmt"

	"github.com/angelsinghal/logsense/internal/models"
)

func (p *PGPool) ListUsersByOrganization(ctx context.Context, organizationID string) ([]models.User, error) {
	rows, err := p.Pool.Query(ctx, `
		SELECT id, organization_id, email, password_hash, name, role, created_at
		FROM users
		WHERE organization_id = $1
		ORDER BY created_at DESC
	`, organizationID)
	if err != nil {
		return nil, fmt.Errorf("list users: %w", err)
	}
	defer rows.Close()

	var users []models.User
	for rows.Next() {
		user, err := scanUser(rows)
		if err != nil {
			return nil, err
		}
		users = append(users, user)
	}
	return users, rows.Err()
}
