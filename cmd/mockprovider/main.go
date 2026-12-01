// Command mockprovider serves the fake SMS and email provider.
package main

import (
	"log/slog"
	"net/http"
	"os"

	"github.com/bercats/smart-campaign-composer/internal/mockprovider"
)

func main() {
	cfg, err := mockprovider.FromEnv(os.Getenv)
	if err != nil {
		slog.Error("mockprovider stopped", "err", err)
		os.Exit(1)
	}
	slog.Info("mockprovider listening", "addr", ":8082", "config", cfg)
	slog.Error("mockprovider stopped", "err", http.ListenAndServe(":8082", mockprovider.New(cfg)))
	os.Exit(1)
}
