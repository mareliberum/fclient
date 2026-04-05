package repository

import (
	"database/sql"
	"time"
	"transport_card_api/internal/models"
)

type TransactionRepository struct {
	db *sql.DB
}

func NewTransactionRepository(db *sql.DB) *TransactionRepository {
	return &TransactionRepository{db: db}
}

func (r *TransactionRepository) Create(tx *models.Transaction) error {
	now := time.Now()
	result, err := r.db.Exec(
		`INSERT INTO transactions (amount, card_id, terminal_id, status, error_message, created_at) VALUES (?, ?, ?, ?, ?, ?)`,
		tx.Amount, tx.CardID, tx.TerminalID, tx.Status, tx.ErrorMessage, now,
	)
	if err != nil {
		return err
	}
	tx.ID, _ = result.LastInsertId()
	tx.CreatedAt = now
	return nil
}

func (r *TransactionRepository) GetByID(id int64) (*models.Transaction, error) {
	tx := &models.Transaction{}
	err := r.db.QueryRow(`
		SELECT t.id, t.amount, t.card_id, t.terminal_id, t.status, t.error_message, t.created_at,
		       c.card_number, tr.name
		FROM transactions t
		JOIN cards c ON t.card_id = c.id
		JOIN terminals tr ON t.terminal_id = tr.id
		WHERE t.id = ?`, id,
	).Scan(&tx.ID, &tx.Amount, &tx.CardID, &tx.TerminalID, &tx.Status, &tx.ErrorMessage, &tx.CreatedAt,
		&tx.CardNumber, &tx.TerminalName)
	if err != nil {
		return nil, err
	}
	return tx, nil
}

func (r *TransactionRepository) List(limit, offset int) ([]models.Transaction, error) {
	rows, err := r.db.Query(`
		SELECT t.id, t.amount, t.card_id, t.terminal_id, t.status, t.error_message, t.created_at,
		       c.card_number, tr.name
		FROM transactions t
		JOIN cards c ON t.card_id = c.id
		JOIN terminals tr ON t.terminal_id = tr.id
		ORDER BY t.created_at DESC
		LIMIT ? OFFSET ?`, limit, offset,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var txs []models.Transaction
	for rows.Next() {
		var tx models.Transaction
		if err := rows.Scan(&tx.ID, &tx.Amount, &tx.CardID, &tx.TerminalID, &tx.Status, &tx.ErrorMessage, &tx.CreatedAt,
			&tx.CardNumber, &tx.TerminalName); err != nil {
			return nil, err
		}
		txs = append(txs, tx)
	}
	return txs, nil
}

func (r *TransactionRepository) ListByCard(cardID int64) ([]models.Transaction, error) {
	rows, err := r.db.Query(`
		SELECT t.id, t.amount, t.card_id, t.terminal_id, t.status, t.error_message, t.created_at,
		       c.card_number, tr.name
		FROM transactions t
		JOIN cards c ON t.card_id = c.id
		JOIN terminals tr ON t.terminal_id = tr.id
		WHERE t.card_id = ?
		ORDER BY t.created_at DESC`, cardID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var txs []models.Transaction
	for rows.Next() {
		var tx models.Transaction
		if err := rows.Scan(&tx.ID, &tx.Amount, &tx.CardID, &tx.TerminalID, &tx.Status, &tx.ErrorMessage, &tx.CreatedAt,
			&tx.CardNumber, &tx.TerminalName); err != nil {
			return nil, err
		}
		txs = append(txs, tx)
	}
	return txs, nil
}

func (r *TransactionRepository) Count() (int64, error) {
	var count int64
	err := r.db.QueryRow(`SELECT COUNT(*) FROM transactions`).Scan(&count)
	return count, err
}

type SQLTx struct {
	tx *sql.Tx
}

func (r *TransactionRepository) BeginTx() (*sql.Tx, error) {
	return r.db.Begin()
}

func (r *TransactionRepository) CreateWithTx(sqlTx *sql.Tx, txRecord *models.Transaction) error {
	now := time.Now()
	result, err := sqlTx.Exec(
		`INSERT INTO transactions (amount, card_id, terminal_id, status, error_message, created_at) VALUES (?, ?, ?, ?, ?, ?)`,
		txRecord.Amount, txRecord.CardID, txRecord.TerminalID, txRecord.Status, txRecord.ErrorMessage, now,
	)
	if err != nil {
		return err
	}
	txRecord.ID, _ = result.LastInsertId()
	txRecord.CreatedAt = now
	return nil
}

func (r *TransactionRepository) UpdateBalanceWithTx(sqlTx *sql.Tx, cardID int64, newBalance float64) error {
	now := time.Now()
	_, err := sqlTx.Exec(`UPDATE cards SET balance=?, updated_at=? WHERE id=?`, newBalance, now, cardID)
	return err
}
