package offer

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

func (r *Repository) Create(title, description string, price float64, userID int) (*Offer, error) {
	createdAt := time.Now().Format(time.RFC3339)

	var id int64
	err := r.db.QueryRow(
		"INSERT INTO offers (title, description, price, user_id, created_at) VALUES ($1, $2, $3, $4, $5) RETURNING id",
		title, description, price, userID, createdAt,
	).Scan(&id)
	if err != nil {
		return nil, err
	}

	return &Offer{
		ID:          int(id),
		Title:       title,
		Description: description,
		Price:       price,
		UserID:      userID,
		CreatedAt:   createdAt,
	}, nil
}

func (r *Repository) GetByID(id int) (*Offer, error) {
	offer := &Offer{}
	err := r.db.QueryRow(
		"SELECT id, title, description, price, user_id, created_at FROM offers WHERE id = $1",
		id,
	).Scan(&offer.ID, &offer.Title, &offer.Description, &offer.Price, &offer.UserID, &offer.CreatedAt)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("offer not found")
		}
		return nil, err
	}

	return offer, nil
}

func (r *Repository) GetAll() ([]Offer, error) {
	rows, err := r.db.Query("SELECT id, title, description, price, user_id, created_at FROM offers")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var offers []Offer
	for rows.Next() {
		offer := Offer{}
		if err := rows.Scan(&offer.ID, &offer.Title, &offer.Description, &offer.Price, &offer.UserID, &offer.CreatedAt); err != nil {
			return nil, err
		}
		offers = append(offers, offer)
	}

	return offers, rows.Err()
}

func (r *Repository) GetByUserID(userID int) ([]Offer, error) {
	rows, err := r.db.Query(
		"SELECT id, title, description, price, user_id, created_at FROM offers WHERE user_id = $1",
		userID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var offers []Offer
	for rows.Next() {
		offer := Offer{}
		if err := rows.Scan(&offer.ID, &offer.Title, &offer.Description, &offer.Price, &offer.UserID, &offer.CreatedAt); err != nil {
			return nil, err
		}
		offers = append(offers, offer)
	}

	return offers, rows.Err()
}

func (r *Repository) Update(id int, title, description string, price float64) (*Offer, error) {
	_, err := r.db.Exec(
		"UPDATE offers SET title = $1, description = $2, price = $3 WHERE id = $4",
		title, description, price, id,
	)
	if err != nil {
		return nil, err
	}

	return r.GetByID(id)
}

func (r *Repository) Delete(id int) error {
	result, err := r.db.Exec("DELETE FROM offers WHERE id = $1", id)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return errors.New("offer not found")
	}

	return nil
}
