package psql

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"webServer/internal/domain"

	_ "github.com/lib/pq"

	"github.com/google/uuid"
)

type Storage struct {
	Db *sql.DB
}

func New(dsn string) (*Storage, error) {
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}

	return &Storage{Db: db}, nil
}

func (s *Storage) CreateWallet(ctx context.Context, walletID uuid.UUID) (*domain.Wallet, error) {
	stmt, err := s.Db.PrepareContext(ctx, `INSERT INTO wallets (id, balance) VALUES ($1, 0) RETURNING id, balance`)
	if err != nil {
		return nil, fmt.Errorf("prepare statement: %w", err)
	}
	defer stmt.Close()

	var wallet domain.Wallet

	err = stmt.QueryRowContext(ctx, walletID).Scan(&wallet.WalletID, &wallet.Balance)
	if err != nil {
		return nil, fmt.Errorf("query row: %w", err)
	}

	return &wallet, nil
}

func (s *Storage) Deposit(ctx context.Context, walletID uuid.UUID, deposit float32) (*domain.Wallet, error) {
	if deposit < 0 {
		return nil, fmt.Errorf("invalid deposit")
	}

	stmt, err := s.Db.Prepare("UPDATE wallets SET balance = balance + $1 WHERE id = $2 RETURNING id, balance")

	if err != nil {
		return nil, fmt.Errorf("failed to prepare statement: %w", err)
	}

	defer stmt.Close()

	var wallet domain.Wallet

	err = stmt.QueryRowContext(ctx, deposit, walletID).Scan(&wallet.WalletID, &wallet.Balance)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("insufficient balance")
		}

		return nil, fmt.Errorf("failed to execute query: %w", err)
	}
	return &wallet, nil
}

func (s *Storage) Withdraw(ctx context.Context, walletID uuid.UUID, withdraw float32) (*domain.Wallet, error) {
	if withdraw < 0 {
		return nil, fmt.Errorf("invalid withdraw")
	}

	stmt, err := s.Db.PrepareContext(
		ctx,
		"UPDATE wallets SET balance = balance - $1 WHERE id = $2 AND balance >= $1 RETURNING id, balance",
	)

	if err != nil {
		return nil, fmt.Errorf("failed to prepare statement: %w", err)
	}

	defer stmt.Close()

	var wallet domain.Wallet

	err = stmt.QueryRowContext(ctx, withdraw, walletID).Scan(&wallet.WalletID, &wallet.Balance)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("insufficient balance")
		}

		return nil, fmt.Errorf("failed to execute query: %w", err)
	}

	return &wallet, nil
}

func (s *Storage) GetBalance(ctx context.Context, walletID uuid.UUID) (*domain.Wallet, error) {
	stmt, err := s.Db.Prepare("SELECT id, balance FROM wallets WHERE id = $1")
	if err != nil {
		return nil, fmt.Errorf("failed to prepare statement: %w", err)
	}

	defer stmt.Close()

	var wallet domain.Wallet

	err = stmt.QueryRowContext(ctx, walletID).Scan(
		&wallet.WalletID,
		&wallet.Balance,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to execute query: %w", err)
	}

	return &wallet, nil
}
