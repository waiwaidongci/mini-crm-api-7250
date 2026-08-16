package repository

import (
	"context"
	"database/sql"
	"errors"

	"mini-crm-api/internal/model"
)

func (r *Repository) GetUserByUsername(ctx context.Context, username string) (*model.User, error) {
	const query = `
		SELECT u.id, u.username, u.password_hash, u.role_id, r.code, r.name, u.created_at
		FROM users u
		JOIN roles r ON r.id = u.role_id
		WHERE u.username = $1`

	return scanUser(r.db.QueryRowContext(ctx, query, username))
}

func (r *Repository) GetUserByID(ctx context.Context, id int64) (*model.User, error) {
	const query = `
		SELECT u.id, u.username, u.password_hash, u.role_id, r.code, r.name, u.created_at
		FROM users u
		JOIN roles r ON r.id = u.role_id
		WHERE u.id = $1`

	return scanUser(r.db.QueryRowContext(ctx, query, id))
}

func (r *Repository) ListUsers(ctx context.Context) ([]model.User, error) {
	const query = `
		SELECT u.id, u.username, u.password_hash, u.role_id, r.code, r.name, u.created_at
		FROM users u
		JOIN roles r ON r.id = u.role_id
		ORDER BY u.id`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []model.User
	for rows.Next() {
		user, err := scanUser(rows)
		if err != nil {
			return nil, err
		}
		users = append(users, *user)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return users, nil
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanUser(row rowScanner) (*model.User, error) {
	var user model.User
	err := row.Scan(&user.ID, &user.Username, &user.PasswordHash, &user.RoleID, &user.RoleCode, &user.RoleName, &user.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}
	if err != nil {
		return nil, err
	}
	return &user, nil
}
