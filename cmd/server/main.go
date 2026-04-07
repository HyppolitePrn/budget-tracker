package main

import (
	"log/slog"
	"os"

	"github.com/HyppolitePrn/budget-tracker/internal/config"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	db, err := config.ConnectDB()
	if err != nil {
		slog.Error("failed to connect to database", "error", err)
		os.Exit(1)
	}

	_ = db // on va l'utiliser juste après

	slog.Info("server starting", "port", 8080)
}
