package domain

import "github.com/google/uuid"

type Wallet struct {
	WalletID uuid.UUID `json:"wallet_id"`
	Balance  float32   `json:"balance"`
}

func New(walletID uuid.UUID, amount float32) *Wallet {
	return &Wallet{
		WalletID: walletID,
		Balance:  amount,
	}
}
