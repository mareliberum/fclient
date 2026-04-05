package repository

import (
	"database/sql"
	"time"
	"transport_card_api/internal/models"
)

type CardRepository struct {
	db *sql.DB
}

func NewCardRepository(db *sql.DB) *CardRepository {
	return &CardRepository{db: db}
}

func (r *CardRepository) Create(c *models.Card) error {
	now := time.Now()
	result, err := r.db.Exec(
		`INSERT INTO cards (card_number, balance, is_blocked, owner_name, phone_number, key_id, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		c.CardNumber, c.Balance, c.IsBlocked, c.OwnerName, c.PhoneNumber, c.KeyID, now, now,
	)
	if err != nil {
		return err
	}
	c.ID, _ = result.LastInsertId()
	c.CreatedAt = now
	c.UpdatedAt = now
	return nil
}

func (r *CardRepository) GetByID(id int64) (*models.Card, error) {
	c := &models.Card{}
	err := r.db.QueryRow(
		`SELECT id, card_number, balance, is_blocked, owner_name, phone_number, key_id, created_at, updated_at FROM cards WHERE id = ?`, id,
	).Scan(&c.ID, &c.CardNumber, &c.Balance, &c.IsBlocked, &c.OwnerName, &c.PhoneNumber, &c.KeyID, &c.CreatedAt, &c.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return c, nil
}

func (r *CardRepository) GetByNumber(cardNumber string) (*models.Card, error) {
	c := &models.Card{}
	err := r.db.QueryRow(
		`SELECT id, card_number, balance, is_blocked, owner_name, phone_number, key_id, created_at, updated_at FROM cards WHERE card_number = ?`, cardNumber,
	).Scan(&c.ID, &c.CardNumber, &c.Balance, &c.IsBlocked, &c.OwnerName, &c.PhoneNumber, &c.KeyID, &c.CreatedAt, &c.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return c, nil
}

func (r *CardRepository) List() ([]models.Card, error) {
	rows, err := r.db.Query(`SELECT id, card_number, balance, is_blocked, owner_name, phone_number, key_id, created_at, updated_at FROM cards ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var cards []models.Card
	for rows.Next() {
		var c models.Card
		if err := rows.Scan(&c.ID, &c.CardNumber, &c.Balance, &c.IsBlocked, &c.OwnerName, &c.PhoneNumber, &c.KeyID, &c.CreatedAt, &c.UpdatedAt); err != nil {
			return nil, err
		}
		cards = append(cards, c)
	}
	return cards, nil
}

func (r *CardRepository) Update(c *models.Card) error {
	now := time.Now()
	_, err := r.db.Exec(
		`UPDATE cards SET card_number=?, balance=?, is_blocked=?, owner_name=?, phone_number=?, key_id=?, updated_at=? WHERE id=?`,
		c.CardNumber, c.Balance, c.IsBlocked, c.OwnerName, c.PhoneNumber, c.KeyID, now, c.ID,
	)
	c.UpdatedAt = now
	return err
}

func (r *CardRepository) UpdateBalance(id int64, balance float64) error {
	now := time.Now()
	_, err := r.db.Exec(`UPDATE cards SET balance=?, updated_at=? WHERE id=?`, balance, now, id)
	return err
}

func (r *CardRepository) Delete(id int64) error {
	_, err := r.db.Exec(`DELETE FROM cards WHERE id=?`, id)
	return err
}
