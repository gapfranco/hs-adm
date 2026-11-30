// Package db abre o pool pgx no mesmo desenho do hs-link.
package db

import (
	"context"
	"crypto/x509"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Connect abre o pool. caCertPEM é o PEM opcional de DATABASE_CA_CERT.
// Quando vem preenchido, passa a ser a única raiz que verifica o servidor.
func Connect(ctx context.Context, databaseURL, caCertPEM string) (*pgxpool.Pool, error) {
	cfg, err := pgxpool.ParseConfig(databaseURL)
	if err != nil {
		return nil, fmt.Errorf("analisar database url: %w", err)
	}
	if err := applyCACert(cfg, caCertPEM); err != nil {
		return nil, err
	}
	cfg.MaxConns = 8
	cfg.MinConns = 1
	cfg.MaxConnLifetime = 30 * time.Minute

	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, fmt.Errorf("conectar: %w", err)
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("ping: %w", err)
	}
	return pool, nil
}

func applyCACert(cfg *pgxpool.Config, pemData string) error {
	pemData = strings.TrimSpace(pemData)
	if pemData == "" {
		return nil
	}
	tlsCfg := cfg.ConnConfig.TLSConfig
	if tlsCfg == nil || (tlsCfg.InsecureSkipVerify && tlsCfg.VerifyPeerCertificate == nil) {
		return fmt.Errorf("DATABASE_CA_CERT exige sslmode verify-ca ou verify-full")
	}
	pool := x509.NewCertPool()
	if !pool.AppendCertsFromPEM([]byte(pemData)) {
		return fmt.Errorf("DATABASE_CA_CERT: PEM inválido")
	}
	cfg.ConnConfig.TLSConfig.RootCAs = pool
	return nil
}
