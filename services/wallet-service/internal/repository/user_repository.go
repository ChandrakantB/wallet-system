package repository

import (
	"wallet-service/internal/database"
	"wallet-service/internal/model"
)

func CreateUser(user *model.User) error {

	query := `
	INSERT INTO users (name, email, password_hash)
	VALUES ($1, $2, $3)
	RETURNING id, created_at
	`

	return database.DB.QueryRow(
		query,
		user.Name,
		user.Email,
		user.PasswordHash,
	).Scan(&user.ID, &user.CreatedAt)
}

func GetUserByEmail(email string) (*model.User, error) {

	var user model.User

	query := `
	SELECT id, name, email, password_hash, created_at
	FROM users
	WHERE email = $1
	`

	err := database.DB.Get(&user, query, email)
	if err != nil {
		return nil, err
	}

	return &user, nil
}