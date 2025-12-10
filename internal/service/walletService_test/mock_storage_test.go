package walletService_test

import (
	"context"
	"webServer/internal/domain"

	"github.com/google/uuid"
	"github.com/stretchr/testify/mock"
)

type MockStorage struct {
	mock.Mock
}

func (m *MockStorage) Deposit(ctx context.Context, walletID uuid.UUID, amount float32) (*domain.Wallet, error) {
	args := m.Called(ctx, walletID, amount)
	return args.Get(0).(*domain.Wallet), args.Error(1)
}

func (m *MockStorage) Withdraw(ctx context.Context, walletID uuid.UUID, amount float32) (*domain.Wallet, error) {
	args := m.Called(ctx, walletID, amount)
	return args.Get(0).(*domain.Wallet), args.Error(1)
}

func (m *MockStorage) GetBalance(ctx context.Context, walletID uuid.UUID) (*domain.Wallet, error) {
	args := m.Called(ctx, walletID)
	return args.Get(0).(*domain.Wallet), args.Error(1)
}

func (m *MockStorage) CreateWallet(ctx context.Context, walletID uuid.UUID) (*domain.Wallet, error) {
	args := m.Called(ctx, walletID)
	return args.Get(0).(*domain.Wallet), args.Error(1)
}
