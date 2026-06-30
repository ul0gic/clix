package api_test

import (
	"context"
	"net/http"
	"os"
	"testing"
	"time"

	"github.com/ul0gic/clix/internal/api"
	"github.com/ul0gic/clix/internal/config"
	"github.com/ul0gic/clix/internal/oauth"
)

func TestMeLiveIntegration(t *testing.T) {
	if os.Getenv("CLIX_INTEGRATION") == "" {
		t.Skip("set CLIX_INTEGRATION to run live API test")
	}

	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("loading credentials: %v", err)
	}

	signer := oauth.NewSigner(cfg.APIKey, cfg.APISecret, cfg.AccessToken, cfg.AccessSecret)
	hc := &http.Client{Timeout: 15 * time.Second}
	c := api.New(hc, signer, api.Options{})

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	user, _, err := c.Me(ctx)
	if err != nil {
		t.Fatalf("Me: %v", err)
	}
	if user == nil {
		t.Fatal("Me returned nil user")
	}
	if user.ID == "" {
		t.Error("Me returned empty user ID")
	}
	if user.Username == "" {
		t.Error("Me returned empty username")
	}
}
