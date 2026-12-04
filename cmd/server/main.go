package main

import (
	"OOP/itemStorage/internal/config"
	"OOP/itemStorage/internal/handler"
	"OOP/itemStorage/internal/repository"
	"OOP/itemStorage/internal/service"
	"log/slog"
	"net/http"
	"os"
)

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))

	cfg := config.Load()

	repo := repository.NewInMemoryItemRepo()
	svc := service.NewItemService(repo)
	h := handler.NewItemHandler(svc)

	mux := http.NewServeMux()
	h.RegisterRoutes(mux)

	slog.Info("сервер запущен", "port", cfg.Port)
	if err := http.ListenAndServe(cfg.Port, mux); err != nil {
		slog.Error("сервер остановлен", "error", err)
		os.Exit(1)
	}
}
