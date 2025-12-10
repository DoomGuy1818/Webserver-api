package walletService

import (
	"context"
	"fmt"
	"sync"
	"webServer/internal/domain"
	"webServer/internal/storage"

	"github.com/google/uuid"
)

type Wallet struct {
	walletStr storage.Storage
	mu        sync.RWMutex
}

func New(walletStr storage.Storage) *Wallet {
	return &Wallet{
		walletStr: walletStr,
	}
}

func (w *Wallet) Deposit(ctx context.Context, walletID uuid.UUID, amount float32) (*domain.Wallet, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	wallet, err := w.walletStr.Deposit(ctx, walletID, amount)
	if err != nil {
		return nil, fmt.Errorf("deposit wallet: %w", err)
	}

	return wallet, nil
}

func (w *Wallet) Withdraw(ctx context.Context, walletID uuid.UUID, amount float32) (*domain.Wallet, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	wallet, err := w.walletStr.Withdraw(ctx, walletID, amount)
	if err != nil {
		return nil, fmt.Errorf("failed to withdraw wallet: %w", err)
	}

	return wallet, nil
}

func (w *Wallet) GetBalance(ctx context.Context, walletID uuid.UUID) (*domain.Wallet, error) {
	w.mu.RLock()
	defer w.mu.RUnlock()
	wallet, err := w.walletStr.GetBalance(ctx, walletID)
	if err != nil {
		return nil, fmt.Errorf("get wallet balance: %w", err)
	}

	return wallet, nil
}

func (w *Wallet) CreateWallet(ctx context.Context, walletID uuid.UUID) (*domain.Wallet, error) {
	wallet, err := w.walletStr.CreateWallet(ctx, walletID)
	if err != nil {
		return nil, fmt.Errorf("create wallet: %w", err)
	}
	return wallet, nil
}
