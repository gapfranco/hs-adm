package db

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"math/big"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func TestApplyCACert(t *testing.T) {
	cfg := mustPoolConfig(t, "postgres://u:secret@db.example:5432/hs?sslmode=verify-full")
	if err := applyCACert(cfg, testCAPEM(t)); err != nil {
		t.Fatal(err)
	}
	if cfg.ConnConfig.TLSConfig == nil || cfg.ConnConfig.TLSConfig.RootCAs == nil {
		t.Fatal("raiz não instalada")
	}
	if cfg.ConnConfig.TLSConfig.InsecureSkipVerify {
		t.Fatal("verify-full precisa verificar o certificado")
	}
}

func TestApplyCACertRejectsDisable(t *testing.T) {
	cfg := mustPoolConfig(t, "postgres://u:secret@db.example:5432/hs?sslmode=disable")
	err := applyCACert(cfg, testCAPEM(t))
	if err == nil || !strings.Contains(err.Error(), "DATABASE_CA_CERT") {
		t.Fatalf("got %v", err)
	}
}

func TestApplyCACertRejectsInvalidPEM(t *testing.T) {
	cfg := mustPoolConfig(t, "postgres://u:secret@db.example:5432/hs?sslmode=verify-full")
	err := applyCACert(cfg, "não é certificado")
	if err == nil || !strings.Contains(err.Error(), "PEM") {
		t.Fatalf("got %v", err)
	}
}

func TestApplyCACertEmptyIsNoop(t *testing.T) {
	cfg := mustPoolConfig(t, "postgres://u:secret@db.example:5432/hs?sslmode=verify-full")
	if err := applyCACert(cfg, "  \n"); err != nil {
		t.Fatal(err)
	}
	if cfg.ConnConfig.TLSConfig.RootCAs != nil {
		t.Fatal("PEM vazio deveria manter a confiança padrão")
	}
}

func mustPoolConfig(t *testing.T, dsn string) *pgxpool.Config {
	t.Helper()
	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		t.Fatal(err)
	}
	return cfg
}

func testCAPEM(t *testing.T) string {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	tpl := &x509.Certificate{
		SerialNumber:          big.NewInt(1),
		Subject:               pkix.Name{CommonName: "teste"},
		NotBefore:             time.Now().Add(-time.Hour),
		NotAfter:              time.Now().Add(time.Hour),
		IsCA:                  true,
		BasicConstraintsValid: true,
		KeyUsage:              x509.KeyUsageCertSign,
	}
	der, err := x509.CreateCertificate(rand.Reader, tpl, tpl, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	return string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}))
}
