package repository

import (
	"wallet-service/internal/database"
)

func CreateWallet(userID string) error {

	query := `
	INSERT INTO wallets (user_id)
	VALUES ($1)
	`

	_, err := database.DB.Exec(query, userID)

	return err
}

func GetWalletByUserID(userID string) (string, float64, error) {

	var walletID string
	var balance float64

	query := `
	SELECT id, balance
	FROM wallets
	WHERE user_id = $1
	`

	err := database.DB.QueryRow(
		query,
		userID,
	).Scan(&walletID, &balance)

	return walletID, balance, err
}

func Deposit(walletID string, amount float64) error {

	query := `
	UPDATE wallets
	SET balance = balance + $1
	WHERE id = $2
	`

	_, err := database.DB.Exec(query, amount, walletID)

	return err
}