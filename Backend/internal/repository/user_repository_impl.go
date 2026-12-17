package repository

import (
	"context"

	"github.com/Bushendra/hyderabad-home-tuitions/internal/models"
)

func (r *userRepository) Create(ctx context.Context, user *models.User) error {

	query := `
	INSERT INTO users(name,email,password_hash,phone,role)
	VALUES($1,$2,$3,$4,$5)
	RETURNING id,created_at,updated_at
	`

	return r.db.QueryRow(
		ctx,
		query,
		user.Name,
		user.Email,
		user.PasswordHash,
		user.Phone,
		user.Role,
	).Scan(
		&user.ID,
		&user.CreatedAt,
		&user.UpdatedAt,
	)
}

func (r *userRepository) GetByEmail(ctx context.Context, email string) (*models.User, error) {

	user := &models.User{}

	query := `
	SELECT id,name,email,password_hash,phone,role,created_at,updated_at
	FROM users
	WHERE email=$1
	`

	err := r.db.QueryRow(ctx, query, email).Scan(
		&user.ID,
		&user.Name,
		&user.Email,
		&user.PasswordHash,
		&user.Phone,
		&user.Role,
		&user.CreatedAt,
		&user.UpdatedAt,
	)

	if err != nil {
		return nil, err
	}

	return user, nil
}

func (r *userRepository) GetByID(ctx context.Context, id int64) (*models.User, error) {

	user := &models.User{}

	query := `
	SELECT id,name,email,password_hash,phone,role,created_at,updated_at
	FROM users
	WHERE id=$1
	`

	err := r.db.QueryRow(ctx, query, id).Scan(
		&user.ID,
		&user.Name,
		&user.Email,
		&user.PasswordHash,
		&user.Phone,
		&user.Role,
		&user.CreatedAt,
		&user.UpdatedAt,
	)

	if err != nil {
		return nil, err
	}

	return user, nil
}