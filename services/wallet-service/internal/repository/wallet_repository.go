package repository

import "wallet-service/internal/database"

func CreateWallet(userID string) error {

	query := `
	INSERT INTO wallets (user_id)
	VALUES ($1)
	`

	_, err := database.DB.Exec(query, userID)

	return err
}