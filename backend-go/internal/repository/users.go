package repository

import (
	"context"
	"errors"
	"fmt"

	"controle-facil/backend-go/internal/model"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrUserNotFound = errors.New("user not found")

type UserStore interface {
	ByEmail(context.Context, string) (model.User, error)
	ByID(context.Context, string) (model.User, error)
	List(context.Context) ([]model.User, error)
	Create(context.Context, CreateUserParams) (model.User, error)
	Update(context.Context, UpdateUserParams) (model.User, error)
}

type CreateUserParams struct {
	Name         string
	Email        string
	PasswordHash string
}

type UpdateUserParams struct {
	ID           string
	Name         *string
	Role         *string
	Active       *bool
	PasswordHash *string
}

type UserRepository struct {
	pool *pgxpool.Pool
}

func NewUserRepository(pool *pgxpool.Pool) *UserRepository {
	return &UserRepository{pool: pool}
}

func (r *UserRepository) ByEmail(ctx context.Context, email string) (model.User, error) {
	var user model.User
	err := r.pool.QueryRow(ctx, `
		SELECT id, name, email, password_hash, role, active, created_at, updated_at, session_version
		FROM users
		WHERE email = $1
	`, email).Scan(
		&user.ID, &user.Name, &user.Email, &user.Password,
		&user.Role, &user.Active, &user.CreatedAt, &user.UpdatedAt, &user.SessionVersion,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return model.User{}, ErrUserNotFound
	}
	if err != nil {
		return model.User{}, fmt.Errorf("load user by email: %w", err)
	}
	return user, nil
}

func (r *UserRepository) ByID(ctx context.Context, id string) (model.User, error) {
	var user model.User
	err := r.pool.QueryRow(ctx, `
		SELECT id, name, email, password_hash, role, active, created_at, updated_at, session_version
		FROM users
		WHERE id = $1
	`, id).Scan(
		&user.ID, &user.Name, &user.Email, &user.Password,
		&user.Role, &user.Active, &user.CreatedAt, &user.UpdatedAt, &user.SessionVersion,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return model.User{}, ErrUserNotFound
	}
	if err != nil {
		return model.User{}, fmt.Errorf("load user by ID: %w", err)
	}
	return user, nil
}

func (r *UserRepository) List(ctx context.Context) ([]model.User, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id, name, email, role, active, created_at, updated_at
		FROM users
		ORDER BY name ASC
	`)
	if err != nil {
		return nil, fmt.Errorf("list users: %w", err)
	}
	defer rows.Close()

	users := make([]model.User, 0)
	for rows.Next() {
		var user model.User
		if err := rows.Scan(
			&user.ID, &user.Name, &user.Email, &user.Role,
			&user.Active, &user.CreatedAt, &user.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan user: %w", err)
		}
		users = append(users, user)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate users: %w", err)
	}
	return users, nil
}

func (r *UserRepository) Create(ctx context.Context, params CreateUserParams) (model.User, error) {
	var user model.User
	err := r.pool.QueryRow(ctx, `
		INSERT INTO users (id, name, email, password_hash, updated_at)
		VALUES ($1, $2, $3, $4, now())
		RETURNING id, name, email, role, active, created_at, updated_at, session_version
	`, uuid.NewString(), params.Name, params.Email, params.PasswordHash).Scan(
		&user.ID, &user.Name, &user.Email, &user.Role,
		&user.Active, &user.CreatedAt, &user.UpdatedAt, &user.SessionVersion,
	)
	if err != nil {
		return model.User{}, fmt.Errorf("create user: %w", err)
	}
	return user, nil
}

func (r *UserRepository) Update(ctx context.Context, params UpdateUserParams) (model.User, error) {
	var user model.User
	err := r.pool.QueryRow(ctx, `
		UPDATE users
		SET name = COALESCE($2::text, name),
			role = COALESCE($3::"Role", role),
			active = COALESCE($4::boolean, active),
			password_hash = COALESCE($5::text, password_hash),
			updated_at = GREATEST(now(), updated_at + interval '1 millisecond')
		WHERE id = $1
		RETURNING id, name, email, role, active, created_at, updated_at, session_version
	`, params.ID, params.Name, params.Role, params.Active, params.PasswordHash).Scan(
		&user.ID, &user.Name, &user.Email, &user.Role,
		&user.Active, &user.CreatedAt, &user.UpdatedAt, &user.SessionVersion,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return model.User{}, ErrUserNotFound
	}
	if err != nil {
		var pgError *pgconn.PgError
		if errors.As(err, &pgError) {
			return model.User{}, fmt.Errorf("update user: PostgreSQL %s: %w", pgError.Code, err)
		}
		return model.User{}, fmt.Errorf("update user: %w", err)
	}
	return user, nil
}
