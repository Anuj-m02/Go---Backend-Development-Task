package repository

import (
	"database/sql"
	"time"

	"github.com/aiynx-solutions/user-api/internal/models"
)

type UserRepository interface {
	Create(name string, dob time.Time) (*models.User, error)
	GetByID(id int32) (*models.User, error)
	List(limit, offset int) ([]models.User, error)
	Update(id int32, name string, dob time.Time) (*models.User, error)
	Delete(id int32) error
	Count() (int64, error)
}

type userRepository struct {
	db *sql.DB
	// SQLC generated queries will be added here
}

func NewUserRepository(db *sql.DB) UserRepository {
	return &userRepository{db: db}
}

func (r *userRepository) Create(name string, dob time.Time) (*models.User, error) {
	query := `INSERT INTO users (name, dob) VALUES ($1, $2) RETURNING id, name, dob, created_at, updated_at`
	
	var user models.User
	err := r.db.QueryRow(query, name, dob).Scan(
		&user.ID,
		&user.Name,
		&user.DOB,
		&user.CreatedAt,
		&user.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	return &user, nil
}

func (r *userRepository) GetByID(id int32) (*models.User, error) {
	query := `SELECT id, name, dob, created_at, updated_at FROM users WHERE id = $1 LIMIT 1`
	
	var user models.User
	err := r.db.QueryRow(query, id).Scan(
		&user.ID,
		&user.Name,
		&user.DOB,
		&user.CreatedAt,
		&user.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	return &user, nil
}

func (r *userRepository) List(limit, offset int) ([]models.User, error) {
	query := `SELECT id, name, dob, created_at, updated_at FROM users ORDER BY id LIMIT $1 OFFSET $2`
	
	rows, err := r.db.Query(query, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []models.User
	for rows.Next() {
		var user models.User
		err := rows.Scan(
			&user.ID,
			&user.Name,
			&user.DOB,
			&user.CreatedAt,
			&user.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		users = append(users, user)
	}

	return users, rows.Err()
}

func (r *userRepository) Update(id int32, name string, dob time.Time) (*models.User, error) {
	query := `UPDATE users SET name = $2, dob = $3, updated_at = CURRENT_TIMESTAMP WHERE id = $1 RETURNING id, name, dob, created_at, updated_at`
	
	var user models.User
	err := r.db.QueryRow(query, id, name, dob).Scan(
		&user.ID,
		&user.Name,
		&user.DOB,
		&user.CreatedAt,
		&user.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	return &user, nil
}

func (r *userRepository) Delete(id int32) error {
	query := `DELETE FROM users WHERE id = $1`
	
	result, err := r.db.Exec(query, id)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return sql.ErrNoRows
	}

	return nil
}

func (r *userRepository) Count() (int64, error) {
	query := `SELECT COUNT(*) FROM users`
	
	var count int64
	err := r.db.QueryRow(query).Scan(&count)
	if err != nil {
		return 0, err
	}

	return count, nil
}

