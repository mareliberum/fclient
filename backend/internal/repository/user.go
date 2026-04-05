package repository

import (
	"database/sql"
	"time"
	"transport_card_api/internal/models"
)

type UserRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) Create(user *models.User) error {
	now := time.Now()
	result, err := r.db.Exec(
		`INSERT INTO users (login, password, name, is_admin, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?)`,
		user.Login, user.Password, user.Name, user.IsAdmin, now, now,
	)
	if err != nil {
		return err
	}
	user.ID, _ = result.LastInsertId()
	user.CreatedAt = now
	user.UpdatedAt = now
	return nil
}

func (r *UserRepository) GetByID(id int64) (*models.User, error) {
	user := &models.User{}
	err := r.db.QueryRow(
		`SELECT id, login, password, name, is_admin, created_at, updated_at FROM users WHERE id = ?`, id,
	).Scan(&user.ID, &user.Login, &user.Password, &user.Name, &user.IsAdmin, &user.CreatedAt, &user.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return user, nil
}

func (r *UserRepository) GetByLogin(login string) (*models.User, error) {
	user := &models.User{}
	err := r.db.QueryRow(
		`SELECT id, login, password, name, is_admin, created_at, updated_at FROM users WHERE login = ?`, login,
	).Scan(&user.ID, &user.Login, &user.Password, &user.Name, &user.IsAdmin, &user.CreatedAt, &user.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return user, nil
}

func (r *UserRepository) List() ([]models.User, error) {
	rows, err := r.db.Query(`SELECT id, login, password, name, is_admin, created_at, updated_at FROM users ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []models.User
	for rows.Next() {
		var u models.User
		if err := rows.Scan(&u.ID, &u.Login, &u.Password, &u.Name, &u.IsAdmin, &u.CreatedAt, &u.UpdatedAt); err != nil {
			return nil, err
		}
		users = append(users, u)
	}
	return users, nil
}

func (r *UserRepository) Update(user *models.User) error {
	now := time.Now()
	_, err := r.db.Exec(
		`UPDATE users SET login=?, name=?, is_admin=?, updated_at=? WHERE id=?`,
		user.Login, user.Name, user.IsAdmin, now, user.ID,
	)
	user.UpdatedAt = now
	return err
}

func (r *UserRepository) UpdatePassword(id int64, hashedPassword string) error {
	now := time.Now()
	_, err := r.db.Exec(
		`UPDATE users SET password=?, updated_at=? WHERE id=?`,
		hashedPassword, now, id,
	)
	return err
}

func (r *UserRepository) Delete(id int64) error {
	_, err := r.db.Exec(`DELETE FROM users WHERE id=?`, id)
	return err
}
