package main

import (
	"context"
	"database/sql"
	"errors"

	"github.com/lib/pq"
)

type User struct {
	ID    int64  `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
	Role  string `json:"role"`
}

type UserInput struct {
	Name  string `json:"name"`
	Email string `json:"email"`
	Role  string `json:"role"`
}

var (
	errNotFound = errors.New("user not found")
	errConflict = errors.New("email already exists")
)

type userStore interface {
	Ping(context.Context) error
	List(context.Context) ([]User, error)
	Get(context.Context, int64) (User, error)
	Create(context.Context, UserInput) (User, error)
	Update(context.Context, int64, UserInput) (User, error)
	Delete(context.Context, int64) error
}

type postgresStore struct {
	db *sql.DB
}

func migrate(ctx context.Context, db *sql.DB) error {
	_, err := db.ExecContext(ctx, `
		CREATE TABLE IF NOT EXISTS users (
			id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
			name VARCHAR(100) NOT NULL,
			email VARCHAR(254) NOT NULL UNIQUE,
			role VARCHAR(20) NOT NULL CHECK (role IN ('user', 'admin'))
		)
	`)
	return err
}

func (s *postgresStore) Ping(ctx context.Context) error {
	return s.db.PingContext(ctx)
}

func (s *postgresStore) List(ctx context.Context) ([]User, error) {
	rows, err := s.db.QueryContext(ctx, "SELECT id, name, email, role FROM users ORDER BY id DESC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	users := make([]User, 0)
	for rows.Next() {
		var u User
		if err := rows.Scan(&u.ID, &u.Name, &u.Email, &u.Role); err != nil {
			return nil, err
		}
		users = append(users, u)
	}
	return users, rows.Err()
}

func scanUser(row *sql.Row) (User, error) {
	var u User
	err := row.Scan(&u.ID, &u.Name, &u.Email, &u.Role)
	if errors.Is(err, sql.ErrNoRows) {
		return User{}, errNotFound
	}
	var pgErr *pq.Error
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return User{}, errConflict
	}
	return u, err
}

func (s *postgresStore) Get(ctx context.Context, id int64) (User, error) {
	return scanUser(s.db.QueryRowContext(ctx, "SELECT id, name, email, role FROM users WHERE id = $1", id))
}

func (s *postgresStore) Create(ctx context.Context, in UserInput) (User, error) {
	return scanUser(s.db.QueryRowContext(ctx,
		"INSERT INTO users (name,email,role) VALUES ($1,$2,$3) RETURNING id,name,email,role",
		in.Name, in.Email, in.Role))
}

func (s *postgresStore) Update(ctx context.Context, id int64, in UserInput) (User, error) {
	return scanUser(s.db.QueryRowContext(ctx,
		"UPDATE users SET name=$1,email=$2,role=$3 WHERE id=$4 RETURNING id,name,email,role",
		in.Name, in.Email, in.Role, id))
}

func (s *postgresStore) Delete(ctx context.Context, id int64) error {
	result, err := s.db.ExecContext(ctx, "DELETE FROM users WHERE id=$1", id)
	if err != nil {
		return err
	}
	count, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if count == 0 {
		return errNotFound
	}
	return nil
}
