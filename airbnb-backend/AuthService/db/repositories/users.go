package db

import (
	"AuthService/models"
	"database/sql"
	"fmt"
)

// UserRepository defines operations related to users
type UserRepository interface {
	GetByID(id int64) (*models.User, error)
	Create(username string, email string, hashedPassword string) (*models.User, error)
	GetByEmail(email string) (*models.User, error)
	GetAll() ([]*models.User, error)
	DeleteByID(id int64) error
}

// Implementation
type UserRepositoryImpl struct {
	db *sql.DB
}

// Constructor
func NewUserRepository(_db *sql.DB) UserRepository {
	return &UserRepositoryImpl{db: _db}
}

// Create inserts a new user into the DB
func (u *UserRepositoryImpl) Create(username string, email string, hashedPassword string) (*models.User, error) {
	query := `
		INSERT INTO users (username, email, password, created_at, updated_at)
		VALUES ($1, $2, $3, NOW(), NOW())
		RETURNING id, username, email, created_at, updated_at;
	`

	user := &models.User{}
	err := u.db.QueryRow(query, username, email, hashedPassword).
		Scan(&user.Id, &user.Username, &user.Email, &user.CreatedAt, &user.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	return user, nil
}

// GetByID retrieves a user by numeric ID
func (u *UserRepositoryImpl) GetByID(id int64) (*models.User, error) {
	query := `
		SELECT id, username, email, password, created_at, updated_at
		FROM users WHERE id = $1;
	`

	user := &models.User{}
	err := u.db.QueryRow(query, id).
		Scan(&user.Id, &user.Username, &user.Email, &user.Password, &user.CreatedAt, &user.UpdatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("user not found")
		}
		return nil, fmt.Errorf("failed to fetch user: %w", err)
	}

	return user, nil
}

// GetByEmail retrieves a user by their email
func (u *UserRepositoryImpl) GetByEmail(email string) (*models.User, error) {
	query := `
		SELECT id, username, email, password, created_at, updated_at
		FROM users WHERE email = $1;
	`

	user := &models.User{}
	err := u.db.QueryRow(query, email).
		Scan(&user.Id, &user.Username, &user.Email, &user.Password, &user.CreatedAt, &user.UpdatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("user not found")
		}
		return nil, fmt.Errorf("failed to fetch user by email: %w", err)
	}

	return user, nil
}

// GetAll fetches all users from the DB
func (u *UserRepositoryImpl) GetAll() ([]*models.User, error) {
	query := `
		SELECT id, username, email, password, created_at, updated_at
		FROM users;
	`

	rows, err := u.db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch all users: %w", err)
	}
	defer rows.Close()

	var users []*models.User
	for rows.Next() {
		user := &models.User{}
		if err := rows.Scan(&user.Id, &user.Username, &user.Email, &user.Password, &user.CreatedAt, &user.UpdatedAt); err != nil {
			return nil, fmt.Errorf("failed to scan user row: %w", err)
		}
		users = append(users, user)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("row iteration error: %w", err)
	}

	return users, nil
}

// DeleteByID deletes a user by ID
func (u *UserRepositoryImpl) DeleteByID(id int64) error {
	query := `DELETE FROM users WHERE id = $1;`
	result, err := u.db.Exec(query, id)
	if err != nil {
		return fmt.Errorf("failed to delete user: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}
	if rowsAffected == 0 {
		return fmt.Errorf("no user found with ID %d", id)
	}
	return nil
}
