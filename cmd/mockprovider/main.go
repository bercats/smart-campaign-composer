// Command mockprovider serves the fake SMS and email provider.
package main

import (
	"log/slog"
	"net/http"
	"os"

	"github.com/bercats/smart-campaign-composer/internal/mockprovider"
)

func main() {
	slog.Info("mockprovider listening", "addr", ":8082")
	slog.Error("mockprovider stopped", "err", http.ListenAndServe(":8082", mockprovider.Handler()))
	os.Exit(1)
}
