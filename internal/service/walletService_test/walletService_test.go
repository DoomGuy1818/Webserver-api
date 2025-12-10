package walletService_test

import (
	"context"
	"errors"
	"testing"
	"webServer/internal/domain"
	"webServer/internal/service/walletService"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

func TestDeposit_Success(t *testing.T) {
	mockStr := new(MockStorage)
	service := walletService.New(mockStr)

	wID := uuid.New()
	expectedWallet := &domain.Wallet{WalletID: wID, Balance: 100}

	mockStr.
		On("Deposit", context.Background(), wID, float32(100)).
		Return(expectedWallet, nil)

	wallet, err := service.Deposit(context.Background(), wID, 100)

	assert.NoError(t, err)
	assert.Equal(t, expectedWallet, wallet)
	mockStr.AssertExpectations(t)
}

func TestDeposit_Error(t *testing.T) {
	mockStr := new(MockStorage)
	service := walletService.New(mockStr)

	wID := uuid.New()
	mockErr := errors.New("db error")

	mockStr.
		On("Deposit", context.Background(), wID, float32(50)).
		Return(&domain.Wallet{}, mockErr)

	wallet, err := service.Deposit(context.Background(), wID, 50)

	assert.Nil(t, wallet)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "deposit wallet")
	mockStr.AssertExpectations(t)
}

func TestWithdraw_Success(t *testing.T) {
	mockStr := new(MockStorage)
	service := walletService.New(mockStr)

	wID := uuid.New()
	expectedWallet := &domain.Wallet{WalletID: wID, Balance: 50}

	mockStr.
		On("Withdraw", context.Background(), wID, float32(10)).
		Return(expectedWallet, nil)

	wallet, err := service.Withdraw(context.Background(), wID, 10)

	assert.NoError(t, err)
	assert.Equal(t, expectedWallet, wallet)
	mockStr.AssertExpectations(t)
}

func TestWithdraw_Error(t *testing.T) {
	mockStr := new(MockStorage)
	service := walletService.New(mockStr)

	wID := uuid.New()
	mockErr := errors.New("insufficient funds")

	mockStr.
		On("Withdraw", context.Background(), wID, float32(10)).
		Return(&domain.Wallet{}, mockErr)

	wallet, err := service.Withdraw(context.Background(), wID, 10)

	assert.Nil(t, wallet)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "failed to withdraw wallet")
	mockStr.AssertExpectations(t)
}

func TestGetBalance_Success(t *testing.T) {
	mockStr := new(MockStorage)
	service := walletService.New(mockStr)

	wID := uuid.New()
	expectedWallet := &domain.Wallet{WalletID: wID, Balance: 200}

	mockStr.
		On("GetBalance", context.Background(), wID).
		Return(expectedWallet, nil)

	wallet, err := service.GetBalance(context.Background(), wID)

	assert.NoError(t, err)
	assert.Equal(t, expectedWallet, wallet)
	mockStr.AssertExpectations(t)
}

func TestGetBalance_Error(t *testing.T) {
	mockStr := new(MockStorage)
	service := walletService.New(mockStr)

	wID := uuid.New()
	mockErr := errors.New("not found")

	mockStr.
		On("GetBalance", context.Background(), wID).
		Return(&domain.Wallet{}, mockErr)

	wallet, err := service.GetBalance(context.Background(), wID)

	assert.Nil(t, wallet)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "get wallet balance")
	mockStr.AssertExpectations(t)
}

func TestCreateWallet_Success(t *testing.T) {
	mockStr := new(MockStorage)
	service := walletService.New(mockStr)

	wID := uuid.New()
	expectedWallet := &domain.Wallet{WalletID: wID, Balance: 0}

	mockStr.
		On("CreateWallet", context.Background(), wID).
		Return(expectedWallet, nil)

	wallet, err := service.CreateWallet(context.Background(), wID)

	assert.NoError(t, err)
	assert.Equal(t, expectedWallet, wallet)
	mockStr.AssertExpectations(t)
}

func TestCreateWallet_Error(t *testing.T) {
	mockStr := new(MockStorage)
	service := walletService.New(mockStr)

	wID := uuid.New()
	mockErr := errors.New("storage error")

	mockStr.
		On("CreateWallet", context.Background(), wID).
		Return(&domain.Wallet{}, mockErr)

	wallet, err := service.CreateWallet(context.Background(), wID)

	assert.Nil(t, wallet)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "create wallet")
	mockStr.AssertExpectations(t)
}
