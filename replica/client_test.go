package replica

import (
	"context"
	"encoding/pem"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/johansundell/scribble/types"
)

// startTLSFileMaker serves an empty OData answer over TLS and returns a
// config that trusts it through CAFile.
func startTLSFileMaker(t *testing.T) types.FileMakerSettings {
	t.Helper()
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"value":[]}`))
	}))
	t.Cleanup(srv.Close)

	caFile := filepath.Join(t.TempDir(), "ca.pem")
	certPEM := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: srv.Certificate().Raw})
	if err := os.WriteFile(caFile, certPEM, 0o600); err != nil {
		t.Fatalf("write CA file: %v", err)
	}
	return types.FileMakerSettings{
		Host: srv.URL, Database: "Notes", Username: "admin", Password: "secret",
		Timeout: 5 * time.Second, CAFile: caFile,
	}
}

func pingWith(cfg types.FileMakerSettings) error {
	c, err := NewFileMakerClient(cfg)
	if err != nil {
		return err
	}
	defer c.CloseIdleConnections()
	return c.Ping(context.Background())
}

func TestNewFileMakerClient_TLS(t *testing.T) {
	cfg := startTLSFileMaker(t)

	t.Run("trusted CA file connects", func(t *testing.T) {
		if err := pingWith(cfg); err != nil {
			t.Fatalf("expected the CA file to be trusted, got %v", err)
		}
	})
	t.Run("untrusted certificate fails", func(t *testing.T) {
		c := cfg
		c.CAFile = ""
		if err := pingWith(c); err == nil || !strings.Contains(err.Error(), "certificate") {
			t.Fatalf("expected a certificate error without the CA file, got %v", err)
		}
	})
	t.Run("insecure skip verify", func(t *testing.T) {
		c := cfg
		c.CAFile = ""
		c.InsecureSkipVerify = true
		if err := pingWith(c); err != nil {
			t.Fatalf("expected InsecureSkipVerify to connect, got %v", err)
		}
	})
	t.Run("CA file without certificates", func(t *testing.T) {
		c := cfg
		c.CAFile = filepath.Join(t.TempDir(), "empty.pem")
		os.WriteFile(c.CAFile, []byte("not a certificate"), 0o600)
		if _, err := NewFileMakerClient(c); err == nil || !strings.Contains(err.Error(), "no PEM certificates") {
			t.Fatalf("expected a PEM error, got %v", err)
		}
	})
}
