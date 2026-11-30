package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoadRequiresDatabaseURL(t *testing.T) {
	t.Setenv("DATABASE_URL", "")
	t.Setenv("DATABASE_SSLMODE", "")
	t.Setenv("DATABASE_CA_CERT", "")
	t.Setenv("COOKIE_SECURE", "")
	if _, err := Load(); err == nil || !strings.Contains(err.Error(), "DATABASE_URL") {
		t.Fatalf("got %v", err)
	}
}

func TestLoadCookieSecure(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://u@localhost:5432/db?sslmode=disable")
	t.Setenv("DATABASE_SSLMODE", "")
	t.Setenv("DATABASE_CA_CERT", "")

	t.Setenv("COOKIE_SECURE", "")
	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.CookieSecure {
		t.Fatal("vazio deve ser false, para o HTTP local")
	}

	t.Setenv("COOKIE_SECURE", "true")
	cfg, err = Load()
	if err != nil {
		t.Fatal(err)
	}
	if !cfg.CookieSecure {
		t.Fatal("true deve ligar o cookie Secure")
	}

	t.Setenv("COOKIE_SECURE", "talvez")
	if _, err := Load(); err == nil {
		t.Fatal("valor inválido deveria falhar")
	}
}

func TestLoadSSLModeAndCA(t *testing.T) {
	t.Setenv("COOKIE_SECURE", "")
	t.Setenv("DATABASE_CA_CERT", "")
	t.Setenv("DATABASE_URL", "postgres://u@localhost:5432/db")
	t.Setenv("DATABASE_SSLMODE", "disable")
	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(cfg.DatabaseURL, "sslmode=disable") {
		t.Fatalf("url = %s", cfg.DatabaseURL)
	}

	t.Setenv("DATABASE_CA_CERT", "-----BEGIN CERTIFICATE-----")
	t.Setenv("DATABASE_SSLMODE", "disable")
	if _, err := Load(); err == nil || !strings.Contains(err.Error(), "verify-full") {
		t.Fatalf("got %v", err)
	}

	t.Setenv("DATABASE_SSLMODE", "verify-full")
	cfg, err = Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.DatabaseCACert == "" {
		t.Fatal("CA deveria ser lida")
	}
}

func TestLoadEnvFileDoesNotOverride(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "app.env")
	body := "DATABASE_URL=postgres://arquivo/db\nHTTP_ADDR=:9999\n"
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("ENV_FILE", path)
	t.Setenv("DATABASE_URL", "postgres://processo/db")
	t.Setenv("HTTP_ADDR", "vai-sair")
	os.Unsetenv("HTTP_ADDR")
	if err := LoadEnvFile(); err != nil {
		t.Fatal(err)
	}
	if got := os.Getenv("DATABASE_URL"); got != "postgres://processo/db" {
		t.Fatalf("arquivo sobrescreveu o processo: %s", got)
	}
	if got := os.Getenv("HTTP_ADDR"); got != ":9999" {
		t.Fatalf("HTTP_ADDR = %q", got)
	}
}

func TestLoadEnvFileMissingIsOK(t *testing.T) {
	t.Setenv("ENV_FILE", filepath.Join(t.TempDir(), "nao-existe.env"))
	if err := LoadEnvFile(); err != nil {
		t.Fatal(err)
	}
}
