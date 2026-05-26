package model

type TransferRequest struct {
	ReceiverWalletID string  `json:"receiver_wallet_id"`
	Amount           float64 `json:"amount"`
}
