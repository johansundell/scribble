package replica

import (
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"os"
	"strings"

	"github.com/johansundell/scribble/fmsodata"
	"github.com/johansundell/scribble/types"
)

// NewFileMakerClient returns an OData client for the FMS_* connection
// settings. cfg.CAFile adds trusted CAs and cfg.InsecureSkipVerify disables
// certificate checks.
func NewFileMakerClient(cfg types.FileMakerSettings) (*fmsodata.Client, error) {
	tlsConfig, err := fileMakerTLSConfig(cfg)
	if err != nil {
		return nil, err
	}
	return fmsodata.NewClient(fmsodata.ClientConfig{
		Host:      strings.TrimSuffix(cfg.Host, "/"),
		Database:  cfg.Database,
		Username:  cfg.Username,
		Password:  cfg.Password,
		Timeout:   cfg.Timeout,
		TLSConfig: tlsConfig,
	}), nil
}

func fileMakerTLSConfig(cfg types.FileMakerSettings) (*tls.Config, error) {
	tlsConfig := &tls.Config{MinVersion: tls.VersionTLS12, InsecureSkipVerify: cfg.InsecureSkipVerify}
	if cfg.CAFile == "" {
		return tlsConfig, nil
	}
	pem, err := os.ReadFile(cfg.CAFile)
	if err != nil {
		return nil, fmt.Errorf("read FMS_CA_FILE: %w", err)
	}
	pool, err := x509.SystemCertPool()
	if err != nil {
		pool = x509.NewCertPool()
	}
	if !pool.AppendCertsFromPEM(pem) {
		return nil, fmt.Errorf("FMS_CA_FILE %q contains no PEM certificates", cfg.CAFile)
	}
	tlsConfig.RootCAs = pool
	return tlsConfig, nil
}
