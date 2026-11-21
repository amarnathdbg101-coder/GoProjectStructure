package server_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/amarnathdbg101-coder/GoProjectStructure/pkg/server"
)

func TestServer_Initialization(t *testing.T) {
	mux := http.NewServeMux()
	srv := server.New(mux, server.Config{
		Port:         "9090",
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 5 * time.Second,
	})

	if srv.Addr() != ":9090" {
		t.Errorf("expected address :9090, got %s", srv.Addr())
	}
}
