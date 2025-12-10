package psql_test

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"webServer/internal/domain"
	"webServer/internal/storage/psql"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestStorage_Deposit(t *testing.T) {
	tests := []struct {
		name        string
		walletID    uuid.UUID
		deposit     float32
		mock        func(sqlmock.Sqlmock)
		wantWallet  *domain.Wallet
		wantErr     bool
		errContains string
	}{
		{
			name:     "successful deposit",
			walletID: uuid.MustParse("550e8400-e29b-41d4-a716-446655440000"),
			deposit:  100.5,
			mock: func(mock sqlmock.Sqlmock) {
				mock.ExpectPrepare("UPDATE wallets SET balance = balance \\+ \\$1 WHERE id = \\$2 RETURNING id, balance").
					ExpectQuery().
					WithArgs(float32(100.5), "550e8400-e29b-41d4-a716-446655440000").
					WillReturnRows(
						sqlmock.NewRows([]string{"id", "balance"}).
							AddRow("550e8400-e29b-41d4-a716-446655440000", 150.5),
					)
			},
			wantWallet: &domain.Wallet{
				WalletID: uuid.MustParse("550e8400-e29b-41d4-a716-446655440000"),
				Balance:  150.5,
			},
		},
		{
			name:        "negative deposit amount",
			walletID:    uuid.New(),
			deposit:     -10.0,
			mock:        func(mock sqlmock.Sqlmock) {},
			wantErr:     true,
			errContains: "invalid deposit",
		},
		{
			name:     "zero deposit amount",
			walletID: uuid.New(),
			deposit:  0,
			mock: func(mock sqlmock.Sqlmock) {
				mock.ExpectPrepare("UPDATE wallets SET balance = balance \\+ \\$1 WHERE id = \\$2 RETURNING id, balance").
					ExpectQuery().
					WithArgs(float32(0), sqlmock.AnyArg()).
					WillReturnRows(
						sqlmock.NewRows([]string{"id", "balance"}).
							AddRow(uuid.New().String(), 100.0),
					)
			},
			wantWallet: &domain.Wallet{
				Balance: 100.0,
			},
		},
		{
			name:     "wallet not found",
			walletID: uuid.New(),
			deposit:  100.0,
			mock: func(mock sqlmock.Sqlmock) {
				mock.ExpectPrepare("UPDATE wallets SET balance = balance \\+ \\$1 WHERE id = \\$2 RETURNING id, balance").
					ExpectQuery().
					WithArgs(float32(100.0), sqlmock.AnyArg()).
					WillReturnError(sql.ErrNoRows)
			},
			wantErr:     true,
			errContains: "failed to execute query",
		},
		{
			name:     "prepare statement error",
			walletID: uuid.New(),
			deposit:  100.0,
			mock: func(mock sqlmock.Sqlmock) {
				mock.ExpectPrepare("UPDATE wallets SET balance = balance \\+ \\$1 WHERE id = \\$2 RETURNING id, balance").
					WillReturnError(errors.New("prepare error"))
			},
			wantErr:     true,
			errContains: "failed to prepare statement",
		},
		{
			name:     "database connection error",
			walletID: uuid.New(),
			deposit:  100.0,
			mock: func(mock sqlmock.Sqlmock) {
				mock.ExpectPrepare("UPDATE wallets SET balance = balance \\+ \\$1 WHERE id = \\$2 RETURNING id, balance").
					ExpectQuery().
					WillReturnError(errors.New("connection lost"))
			},
			wantErr:     true,
			errContains: "failed to execute query",
		},
	}

	for _, tt := range tests {
		t.Run(
			tt.name, func(t *testing.T) {
				db, mock, err := sqlmock.New()
				require.NoError(t, err)
				defer db.Close()

				tt.mock(mock)

				storage := &psql.Storage{Db: db}
				ctx := context.Background()

				got, err := storage.Deposit(ctx, tt.walletID, tt.deposit)

				if tt.wantErr {
					assert.Error(t, err)
					if tt.errContains != "" {
						assert.Contains(t, err.Error(), tt.errContains)
					}
					return
				}

				assert.NoError(t, err)
				assert.Equal(t, tt.wantWallet.WalletID, got.WalletID)
				assert.Equal(t, tt.wantWallet.Balance, got.Balance)

				assert.NoError(t, mock.ExpectationsWereMet())
			},
		)
	}
}

func TestStorage_Withdraw(t *testing.T) {
	tests := []struct {
		name        string
		walletID    uuid.UUID
		withdraw    float32
		mock        func(sqlmock.Sqlmock)
		wantWallet  *domain.Wallet
		wantErr     bool
		errContains string
	}{
		{
			name:     "successful withdraw",
			walletID: uuid.MustParse("550e8400-e29b-41d4-a716-446655440000"),
			withdraw: 50.0,
			mock: func(mock sqlmock.Sqlmock) {
				mock.ExpectPrepare("UPDATE wallets SET balance = balance - \\$1 WHERE id = \\$2 AND balance >= \\$1 RETURNING id, balance").
					ExpectQuery().
					WithArgs(float32(50.0), "550e8400-e29b-41d4-a716-446655440000").
					WillReturnRows(
						sqlmock.NewRows([]string{"id", "balance"}).
							AddRow("550e8400-e29b-41d4-a716-446655440000", 50.0),
					)
			},
			wantWallet: &domain.Wallet{
				WalletID: uuid.MustParse("550e8400-e29b-41d4-a716-446655440000"),
				Balance:  50.0,
			},
		},
		{
			name:     "insufficient funds",
			walletID: uuid.New(),
			withdraw: 200.0,
			mock: func(mock sqlmock.Sqlmock) {
				mock.ExpectPrepare("UPDATE wallets SET balance = balance - \\$1 WHERE id = \\$2 AND balance >= \\$1 RETURNING id, balance").
					ExpectQuery().
					WithArgs(float32(200.0), sqlmock.AnyArg()).
					WillReturnError(sql.ErrNoRows)
			},
			wantErr:     true,
			errContains: "failed to execute query",
		},
		{
			name:        "negative withdraw amount",
			walletID:    uuid.New(),
			withdraw:    -10.0,
			mock:        func(mock sqlmock.Sqlmock) {},
			wantErr:     true,
			errContains: "invalid withdraw",
		},
		{
			name:     "withdraw with zero amount",
			walletID: uuid.New(),
			withdraw: 0,
			mock: func(mock sqlmock.Sqlmock) {
				mock.ExpectPrepare("UPDATE wallets SET balance = balance - \\$1 WHERE id = \\$2 AND balance >= \\$1 RETURNING id, balance").
					ExpectQuery().
					WithArgs(float32(0), sqlmock.AnyArg()).
					WillReturnRows(
						sqlmock.NewRows([]string{"id", "balance"}).
							AddRow(uuid.New().String(), 100.0),
					)
			},
			wantWallet: &domain.Wallet{
				Balance: 100.0,
			},
		},
	}

	for _, tt := range tests {
		t.Run(
			tt.name, func(t *testing.T) {
				db, mock, err := sqlmock.New()
				require.NoError(t, err)
				defer db.Close()

				tt.mock(mock)

				storage := &psql.Storage{Db: db}
				ctx := context.Background()

				got, err := storage.Withdraw(ctx, tt.walletID, tt.withdraw)

				if tt.wantErr {
					assert.Error(t, err)
					if tt.errContains != "" {
						assert.Contains(t, err.Error(), tt.errContains)
					}
					return
				}

				assert.NoError(t, err)
				assert.Equal(t, tt.wantWallet.WalletID, got.WalletID)
				assert.Equal(t, tt.wantWallet.Balance, got.Balance)

				assert.NoError(t, mock.ExpectationsWereMet())
			},
		)
	}
}

func TestStorage_GetBalance(t *testing.T) {
	tests := []struct {
		name        string
		walletID    uuid.UUID
		mock        func(sqlmock.Sqlmock)
		wantWallet  *domain.Wallet
		wantErr     bool
		errContains string
	}{
		{
			name:     "successful get balance",
			walletID: uuid.MustParse("550e8400-e29b-41d4-a716-446655440000"),
			mock: func(mock sqlmock.Sqlmock) {
				mock.ExpectPrepare("SELECT id, balance FROM wallets WHERE id = \\$1").
					ExpectQuery().
					WithArgs("550e8400-e29b-41d4-a716-446655440000").
					WillReturnRows(
						sqlmock.NewRows([]string{"id", "balance"}).
							AddRow("550e8400-e29b-41d4-a716-446655440000", 150.75),
					)
			},
			wantWallet: &domain.Wallet{
				WalletID: uuid.MustParse("550e8400-e29b-41d4-a716-446655440000"),
				Balance:  150.75,
			},
		},
		{
			name:     "wallet not found",
			walletID: uuid.New(),
			mock: func(mock sqlmock.Sqlmock) {
				mock.ExpectPrepare("SELECT id, balance FROM wallets WHERE id = \\$1").
					ExpectQuery().
					WithArgs(sqlmock.AnyArg()).
					WillReturnError(sql.ErrNoRows)
			},
			wantErr:     true,
			errContains: "failed to execute query",
		},
		{
			name:     "prepare statement error",
			walletID: uuid.New(),
			mock: func(mock sqlmock.Sqlmock) {
				mock.ExpectPrepare("SELECT id, balance FROM wallets WHERE id = \\$1").
					WillReturnError(errors.New("prepare error"))
			},
			wantErr:     true,
			errContains: "failed to prepare statement",
		},
		{
			name:     "scan error - wrong column type",
			walletID: uuid.New(),
			mock: func(mock sqlmock.Sqlmock) {
				mock.ExpectPrepare("SELECT id, balance FROM wallets WHERE id = \\$1").
					ExpectQuery().
					WithArgs(sqlmock.AnyArg()).
					WillReturnRows(
						sqlmock.NewRows([]string{"id", "balance"}).
							AddRow("invalid-uuid", "not-a-number"),
					)
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(
			tt.name, func(t *testing.T) {
				db, mock, err := sqlmock.New()
				require.NoError(t, err)
				defer db.Close()

				tt.mock(mock)

				storage := &psql.Storage{Db: db}
				ctx := context.Background()

				got, err := storage.GetBalance(ctx, tt.walletID)

				if tt.wantErr {
					assert.Error(t, err)
					if tt.errContains != "" {
						assert.Contains(t, err.Error(), tt.errContains)
					}
					return
				}

				assert.NoError(t, err)
				assert.Equal(t, tt.wantWallet.WalletID, got.WalletID)
				assert.Equal(t, tt.wantWallet.Balance, got.Balance)

				assert.NoError(t, mock.ExpectationsWereMet())
			},
		)
	}
}
