package wallet

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"webServer/internal/domain"
	"webServer/internal/service/walletService"

	"github.com/google/uuid"
)

type Wallet struct {
	wallet *walletService.Wallet
}

const (
	OperationDeposit  = "Deposit"
	OperationWithdraw = "Withdraw"
)

var operationRequest struct {
	WalletID  uuid.UUID `json:"wallet_id"`
	Operation string    `json:"operation"`
	Amount    float32   `json:"amount"`
}

var createRequest struct {
	WalletID uuid.UUID `json:"wallet_id"`
}

func New(wallet *walletService.Wallet) *Wallet {
	return &Wallet{
		wallet: wallet,
	}
}

func (w *Wallet) WalletOperation(rw http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	if err := json.NewDecoder(r.Body).Decode(&operationRequest); err != nil {
		rw.WriteHeader(http.StatusBadRequest)
		err := json.NewEncoder(rw).Encode(map[string]string{"error": err.Error()})
		if err != nil {
			log.Println(err)
		}
		return
	}

	if operationRequest.Operation == OperationDeposit {
		wallet, err := w.walletDeposit(ctx, operationRequest.WalletID, operationRequest.Amount)
		if err != nil {
			rw.WriteHeader(http.StatusBadRequest)
			err := json.NewEncoder(rw).Encode(map[string]string{"error": err.Error()})
			if err != nil {
				log.Println(err)
			}
			return
		}

		rw.Header().Add("Content-Type", "application/json")
		rw.WriteHeader(http.StatusOK)
		json.NewEncoder(rw).Encode(wallet)

		return
	} else if operationRequest.Operation == OperationWithdraw {
		wallet, err := w.walletWithdraw(ctx, operationRequest.WalletID, operationRequest.Amount)
		if err != nil {
			rw.WriteHeader(http.StatusBadRequest)
			err := json.NewEncoder(rw).Encode(map[string]string{"error": err.Error()})
			if err != nil {
				log.Println(err)
			}
			return
		}

		rw.Header().Add("Content-Type", "application/json")
		rw.WriteHeader(http.StatusOK)
		json.NewEncoder(rw).Encode(wallet)

		return
	}

	rw.WriteHeader(http.StatusBadRequest)
	err := json.NewEncoder(rw).Encode(map[string]string{"error": "operation must Deposit or Withdraw"})
	if err != nil {
		log.Println(err)
	}
	return
}

func (w *Wallet) WalletBalance(rw http.ResponseWriter, r *http.Request) {
	id := r.PathValue("wallet_id")
	ctx := r.Context()

	walletID, err := uuid.Parse(id)
	if err != nil {
		log.Println("wallet balance error: ", err)
	}

	wallet, err := w.wallet.GetBalance(ctx, walletID)
	if err != nil {
		log.Println(err)
		rw.Header().Set("Content-Type", "application/json")
		rw.WriteHeader(http.StatusInternalServerError)
		err := json.NewEncoder(rw).Encode(map[string]string{"error": err.Error()})
		if err != nil {
			log.Println(err)
		}
		return
	}

	rw.Header().Set("Content-Type", "application/json")
	rw.WriteHeader(http.StatusOK)
	err = json.NewEncoder(rw).Encode(map[string]float32{"balance": wallet.Balance})
	if err != nil {
		log.Println(err)
	}

	return
}

func (w *Wallet) CreateWallet(rw http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	if err := json.NewDecoder(r.Body).Decode(&createRequest); err != nil {
		rw.WriteHeader(http.StatusBadRequest)
		err := json.NewEncoder(rw).Encode(map[string]string{"error": err.Error()})
		if err != nil {
			log.Println(err)
		}
		return
	}

	wallet, err := w.createWallet(ctx, createRequest.WalletID)
	if err != nil {
		rw.WriteHeader(http.StatusBadRequest)
		err := json.NewEncoder(rw).Encode(map[string]string{"error": err.Error()})
		if err != nil {
			log.Println(err)
			return
		}
	}

	rw.Header().Set("Content-Type", "application/json")
	rw.WriteHeader(http.StatusOK)
	err = json.NewEncoder(rw).Encode(wallet)
	if err != nil {
		log.Println(err)
		return
	}
	return
}

func (w *Wallet) walletDeposit(ctx context.Context, walletID uuid.UUID, amount float32) (*domain.Wallet, error) {
	wallet, err := w.wallet.Deposit(ctx, walletID, amount)
	if err != nil {
		log.Println(err)
		return nil, err
	}

	return wallet, nil
}

func (w *Wallet) walletWithdraw(ctx context.Context, walletID uuid.UUID, amount float32) (*domain.Wallet, error) {
	wallet, err := w.wallet.Withdraw(ctx, walletID, amount)
	if err != nil {
		log.Println(err)
		return nil, fmt.Errorf("%w", err)
	}

	return wallet, nil
}

func (w *Wallet) createWallet(ctx context.Context, walletID uuid.UUID) (*domain.Wallet, error) {
	wallet, err := w.wallet.CreateWallet(ctx, walletID)
	if err != nil {
		return nil, fmt.Errorf("%w", err)
	}
	return wallet, nil
}
