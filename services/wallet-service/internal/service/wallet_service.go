package service

import "wallet-service/internal/repository"

func GetBalance(userID string) (float64, error) {

	_, balance, err := repository.GetWalletByUserID(userID)

	return balance, err
}

func DepositMoney(userID string, amount float64) error {

	walletID, _, err := repository.GetWalletByUserID(userID)
	if err != nil {
		return err
	}

	return repository.Deposit(walletID, amount)
}