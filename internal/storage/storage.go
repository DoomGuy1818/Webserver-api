package storage

import (
	"context"
	"errors"
	"webServer/internal/domain"

	"github.com/google/uuid"
)

var (
	ErrWalletNotFound = errors.New("wallet not found")
)

type Storage interface {
	Deposit(ctx context.Context, walletID uuid.UUID, deposit float32) (*domain.Wallet, error)
	Withdraw(ctx context.Context, walletID uuid.UUID, withdraw float32) (*domain.Wallet, error)
	GetBalance(ctx context.Context, walletID uuid.UUID) (*domain.Wallet, error)
	CreateWallet(ctx context.Context, walletID uuid.UUID) (*domain.Wallet, error)
}
