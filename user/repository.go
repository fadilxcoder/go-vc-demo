package user

import (
	"database/sql"
	"errors"
	"time"
)

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) Create(name, email string) (*User, error) {
	createdAt := time.Now().Format(time.RFC3339)

	var id int64
	err := r.db.QueryRow(
		"INSERT INTO users (name, email, created_at) VALUES ($1, $2, $3) RETURNING id",
		name, email, createdAt,
	).Scan(&id)
	if err != nil {
		return nil, err
	}

	return &User{
		ID:        int(id),
		Name:      name,
		Email:     email,
		CreatedAt: createdAt,
	}, nil
}

func (r *Repository) GetByID(id int) (*User, error) {
	user := &User{}
	err := r.db.QueryRow(
		"SELECT id, name, email, created_at FROM users WHERE id = $1",
		id,
	).Scan(&user.ID, &user.Name, &user.Email, &user.CreatedAt)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("user not found")
		}
		return nil, err
	}

	return user, nil
}

func (r *Repository) GetAll() ([]User, error) {
	rows, err := r.db.Query("SELECT id, name, email, created_at FROM users")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []User
	for rows.Next() {
		user := User{}
		if err := rows.Scan(&user.ID, &user.Name, &user.Email, &user.CreatedAt); err != nil {
			return nil, err
		}
		users = append(users, user)
	}

	return users, rows.Err()
}

func (r *Repository) Update(id int, name, email string) (*User, error) {
	_, err := r.db.Exec(
		"UPDATE users SET name = $1, email = $2 WHERE id = $3",
		name, email, id,
	)
	if err != nil {
		return nil, err
	}

	return r.GetByID(id)
}

func (r *Repository) Delete(id int) error {
	result, err := r.db.Exec("DELETE FROM users WHERE id = $1", id)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return errors.New("user not found")
	}

	return nil
}
