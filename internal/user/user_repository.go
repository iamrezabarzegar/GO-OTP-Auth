package user

import (
	"context"
	"database/sql"
	"time"
)

// User struct remains the same...
type User struct {
	ID          string    `json:"id"`
	PhoneNumber string    `json:"phone_number"`
	CreatedAt   time.Time `json:"created_at"`
}

// Repository struct remains the same...
type Repository struct {
	db *sql.DB
}

// NewRepository remains the same...
func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

// Create, FindByPhone, FindByID remain the same...
func (r *Repository) Create(ctx context.Context, phone string) (*User, error) {
	query := `INSERT INTO users (phone_number) VALUES ($1) RETURNING id, phone_number, created_at`
	var user User
	err := r.db.QueryRowContext(ctx, query, phone).Scan(&user.ID, &user.PhoneNumber, &user.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *Repository) FindByPhone(ctx context.Context, phone string) (*User, error) {
	query := `SELECT id, phone_number, created_at FROM users WHERE phone_number = $1`
	var user User
	err := r.db.QueryRowContext(ctx, query, phone).Scan(&user.ID, &user.PhoneNumber, &user.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *Repository) FindByID(ctx context.Context, id string) (*User, error) {
	query := `SELECT id, phone_number, created_at FROM users WHERE id = $1`
	var user User
	err := r.db.QueryRowContext(ctx, query, id).Scan(&user.ID, &user.PhoneNumber, &user.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// --- MODIFIED List METHOD ---
// It now accepts a search query string.
// in internal/user/user_repository.go

func (r *Repository) List(ctx context.Context, limit, offset int, search string) ([]User, int, error) {
	var users []User
	// If search is empty, just fetch all
	var rows *sql.Rows
	var err error
	if search == "" {
		rows, err = r.db.QueryContext(ctx, `
            SELECT id, phone_number, created_at
            FROM users
            ORDER BY created_at DESC
            LIMIT $1 OFFSET $2`, limit, offset)
	} else {
		searchParam := "%" + search + "%"
		rows, err = r.db.QueryContext(ctx, `
            SELECT id, phone_number, created_at
            FROM users
            WHERE phone_number ILIKE $1
            ORDER BY created_at DESC
            LIMIT $2 OFFSET $3`, searchParam, limit, offset)
	}
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	for rows.Next() {
		var u User
		if err := rows.Scan(&u.ID, &u.PhoneNumber, &u.CreatedAt); err != nil {
			return nil, 0, err
		}
		users = append(users, u)
	}

	var total int
	if search == "" {
		if err := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM users`).Scan(&total); err != nil {
			return nil, 0, err
		}
	} else {
		searchParam := "%" + search + "%"
		if err := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM users WHERE phone_number ILIKE $1`, searchParam).Scan(&total); err != nil {
			return nil, 0, err
		}
	}

	return users, total, nil
}
