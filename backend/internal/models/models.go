package models

import "time"

// Key represents an encryption key for MIFARE cards
// @Description Encryption key used to decrypt card data
type Key struct {
	ID        int64     `json:"id" db:"id"`
	Name      string    `json:"name" db:"name"`
	Value     string    `json:"value" db:"value"`
	KeyType   string    `json:"key_type" db:"key_type"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
	UpdatedAt time.Time `json:"updated_at" db:"updated_at"`
}

// Terminal represents a payment terminal
// @Description Payment terminal device
type Terminal struct {
	ID           int64     `json:"id" db:"id"`
	SerialNumber string    `json:"serial_number" db:"serial_number"`
	Address      string    `json:"address" db:"address"`
	Name         string    `json:"name" db:"name"`
	Description  string    `json:"description" db:"description"`
	IsActive     bool      `json:"is_active" db:"is_active"`
	CreatedAt    time.Time `json:"created_at" db:"created_at"`
	UpdatedAt    time.Time `json:"updated_at" db:"updated_at"`
}

// Card represents a MIFARE transport card
// @Description MIFARE transport card
type Card struct {
	ID          int64     `json:"id" db:"id"`
	CardNumber  string    `json:"card_number" db:"card_number"`
	Balance     float64   `json:"balance" db:"balance"`
	IsBlocked   bool      `json:"is_blocked" db:"is_blocked"`
	OwnerName   string    `json:"owner_name" db:"owner_name"`
	PhoneNumber string    `json:"phone_number" db:"phone_number"`
	KeyID       int64     `json:"key_id" db:"key_id"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time `json:"updated_at" db:"updated_at"`
}

// Transaction represents a payment transaction
// @Description Payment transaction record
type Transaction struct {
	ID           int64     `json:"id" db:"id"`
	Amount       float64   `json:"amount" db:"amount"`
	CardID       int64     `json:"card_id" db:"card_id"`
	TerminalID   int64     `json:"terminal_id" db:"terminal_id"`
	Status       string    `json:"status" db:"status"`
	ErrorMessage string    `json:"error_message,omitempty" db:"error_message"`
	CreatedAt    time.Time `json:"created_at" db:"created_at"`

	CardNumber   string `json:"card_number,omitempty" db:"card_number"`
	TerminalName string `json:"terminal_name,omitempty" db:"terminal_name"`
}

// User represents a system user
// @Description System user account
type User struct {
	ID        int64     `json:"id" db:"id"`
	Login     string    `json:"login" db:"login"`
	Password  string    `json:"-" db:"password"`
	Name      string    `json:"name" db:"name"`
	IsAdmin   bool      `json:"is_admin" db:"is_admin"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
	UpdatedAt time.Time `json:"updated_at" db:"updated_at"`
}
