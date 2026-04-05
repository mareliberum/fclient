package repository

import (
	"database/sql"
	"time"
	"transport_card_api/internal/models"
)

type KeyRepository struct {
	db *sql.DB
}

func NewKeyRepository(db *sql.DB) *KeyRepository {
	return &KeyRepository{db: db}
}

func (r *KeyRepository) Create(key *models.Key) error {
	now := time.Now()
	result, err := r.db.Exec(
		`INSERT INTO keys (name, value, key_type, created_at, updated_at) VALUES (?, ?, ?, ?, ?)`,
		key.Name, key.Value, key.KeyType, now, now,
	)
	if err != nil {
		return err
	}
	key.ID, _ = result.LastInsertId()
	key.CreatedAt = now
	key.UpdatedAt = now
	return nil
}

func (r *KeyRepository) GetByID(id int64) (*models.Key, error) {
	key := &models.Key{}
	err := r.db.QueryRow(
		`SELECT id, name, value, key_type, created_at, updated_at FROM keys WHERE id = ?`, id,
	).Scan(&key.ID, &key.Name, &key.Value, &key.KeyType, &key.CreatedAt, &key.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return key, nil
}

func (r *KeyRepository) List() ([]models.Key, error) {
	rows, err := r.db.Query(`SELECT id, name, value, key_type, created_at, updated_at FROM keys ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var keys []models.Key
	for rows.Next() {
		var k models.Key
		if err := rows.Scan(&k.ID, &k.Name, &k.Value, &k.KeyType, &k.CreatedAt, &k.UpdatedAt); err != nil {
			return nil, err
		}
		keys = append(keys, k)
	}
	return keys, nil
}

func (r *KeyRepository) Update(key *models.Key) error {
	now := time.Now()
	_, err := r.db.Exec(
		`UPDATE keys SET name=?, value=?, key_type=?, updated_at=? WHERE id=?`,
		key.Name, key.Value, key.KeyType, now, key.ID,
	)
	key.UpdatedAt = now
	return err
}

func (r *KeyRepository) Delete(id int64) error {
	_, err := r.db.Exec(`DELETE FROM keys WHERE id=?`, id)
	return err
}
