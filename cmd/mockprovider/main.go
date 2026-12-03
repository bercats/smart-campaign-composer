// Command mockprovider serves the fake SMS and email provider.
package main

import (
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/bercats/smart-campaign-composer/internal/mockprovider"
)

func main() {
	cfg, err := mockprovider.FromEnv(os.Getenv)
	if err != nil {
		slog.Error("mockprovider stopped", "err", err)
		os.Exit(1)
	}
	provider := mockprovider.New(cfg)
	go report(provider, 2*time.Second)
	slog.Info("mockprovider listening", "addr", ":8082", "config", cfg)
	slog.Error("mockprovider stopped", "err", http.ListenAndServe(":8082", provider))
	os.Exit(1)
}

// report logs the provider's counters whenever they have changed since it last looked. One
// line every few seconds while a campaign is sent, not one per request: there are thousands.
func report(p *mockprovider.Provider, every time.Duration) {
	last := fmt.Sprint(p.Stats())
	for range time.Tick(every) {
		stats := p.Stats()
		if now := fmt.Sprint(stats); now != last { // fmt prints a map in the order of its keys
			last = now
			slog.Info("requests so far", "sms", stats["sms"], "email", stats["email"])
		}
	}
}
