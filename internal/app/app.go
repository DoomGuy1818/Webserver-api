package app

import (
	"net/http"
	"strconv"
	"webServer/internal/http/wallet"
	"webServer/internal/service/walletService"
	"webServer/internal/storage/psql"
)

type App struct {
	Port    int
	Storage string
}

func New(port int, str string) *App {
	return &App{
		Port:    port,
		Storage: str,
	}
}

func (a *App) Run() error {
	r := http.NewServeMux()
	storage, err := psql.New(a.Storage)
	if err != nil {
		return err
	}
	service := walletService.New(storage)
	walletRoutes := wallet.New(service)

	r.HandleFunc("GET /api/v1/wallet/{wallet_id}", walletRoutes.WalletBalance)
	r.HandleFunc("POST /api/v1/wallet", walletRoutes.WalletOperation)
	r.HandleFunc("PUT /api/v1/wallet", walletRoutes.CreateWallet)

	if err := http.ListenAndServe(":"+strconv.Itoa(a.Port), r); err != nil {
		return err
	}

	return nil
}
