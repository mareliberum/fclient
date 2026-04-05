package repository

import (
	"database/sql"
	"time"
	"transport_card_api/internal/models"
)

type TerminalRepository struct {
	db *sql.DB
}

func NewTerminalRepository(db *sql.DB) *TerminalRepository {
	return &TerminalRepository{db: db}
}

func (r *TerminalRepository) Create(t *models.Terminal) error {
	now := time.Now()
	result, err := r.db.Exec(
		`INSERT INTO terminals (serial_number, address, name, description, is_active, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?)`,
		t.SerialNumber, t.Address, t.Name, t.Description, t.IsActive, now, now,
	)
	if err != nil {
		return err
	}
	t.ID, _ = result.LastInsertId()
	t.CreatedAt = now
	t.UpdatedAt = now
	return nil
}

func (r *TerminalRepository) GetByID(id int64) (*models.Terminal, error) {
	t := &models.Terminal{}
	err := r.db.QueryRow(
		`SELECT id, serial_number, address, name, description, is_active, created_at, updated_at FROM terminals WHERE id = ?`, id,
	).Scan(&t.ID, &t.SerialNumber, &t.Address, &t.Name, &t.Description, &t.IsActive, &t.CreatedAt, &t.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return t, nil
}

func (r *TerminalRepository) GetBySerial(serial string) (*models.Terminal, error) {
	t := &models.Terminal{}
	err := r.db.QueryRow(
		`SELECT id, serial_number, address, name, description, is_active, created_at, updated_at FROM terminals WHERE serial_number = ?`, serial,
	).Scan(&t.ID, &t.SerialNumber, &t.Address, &t.Name, &t.Description, &t.IsActive, &t.CreatedAt, &t.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return t, nil
}

func (r *TerminalRepository) List() ([]models.Terminal, error) {
	rows, err := r.db.Query(`SELECT id, serial_number, address, name, description, is_active, created_at, updated_at FROM terminals ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var terminals []models.Terminal
	for rows.Next() {
		var t models.Terminal
		if err := rows.Scan(&t.ID, &t.SerialNumber, &t.Address, &t.Name, &t.Description, &t.IsActive, &t.CreatedAt, &t.UpdatedAt); err != nil {
			return nil, err
		}
		terminals = append(terminals, t)
	}
	return terminals, nil
}

func (r *TerminalRepository) Update(t *models.Terminal) error {
	now := time.Now()
	_, err := r.db.Exec(
		`UPDATE terminals SET serial_number=?, address=?, name=?, description=?, is_active=?, updated_at=? WHERE id=?`,
		t.SerialNumber, t.Address, t.Name, t.Description, t.IsActive, now, t.ID,
	)
	t.UpdatedAt = now
	return err
}

func (r *TerminalRepository) Delete(id int64) error {
	_, err := r.db.Exec(`DELETE FROM terminals WHERE id=?`, id)
	return err
}
