package httpserver

import (
	"testing"

	"github.com/mafeko/ladegast/internal/config"
	"github.com/mafeko/ladegast/internal/store"
)

func TestEnsureAdminBootstrap_OptionalWithIngress(t *testing.T) {
	st, err := store.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	if err := EnsureAdminBootstrap(st, config.Config{}); err == nil {
		t.Error("without ingress and credentials: want error")
	}
	if err := EnsureAdminBootstrap(st, config.Config{IngressAddr: ":8099"}); err != nil {
		t.Errorf("with ingress: %v", err)
	}
}
