// Package config lê .env e o ambiente, no mesmo desenho do hs-link.
// Variável já definida no processo não é sobrescrita pelo arquivo.
package config

import (
	"fmt"
	"net/url"
	"os"
	"strings"

	"github.com/joho/godotenv"
)

// Config é a configuração do serviço web. Não há segredo com valor padrão.
type Config struct {
	DatabaseURL    string
	DatabaseCACert string
	HTTPAddr       string
	CookieSecure   bool
	NomeEmpresa    string
}

// LoadEnvFile lê o dotenv. Arquivo ausente é ignorado.
// ENV_FILE escolhe outro caminho. O padrão é ".env".
func LoadEnvFile() error {
	path := strings.TrimSpace(os.Getenv("ENV_FILE"))
	if path == "" {
		path = ".env"
	}
	info, err := os.Stat(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return fmt.Errorf("env file: %w", err)
	}
	if info.IsDir() {
		return fmt.Errorf("env file: %s é um diretório", path)
	}
	if err := godotenv.Load(path); err != nil {
		return fmt.Errorf("env file: %w", err)
	}
	return nil
}

// Load monta a configuração. DATABASE_URL é obrigatória.
func Load() (Config, error) {
	cfg := Config{
		DatabaseURL:    strings.TrimSpace(os.Getenv("DATABASE_URL")),
		DatabaseCACert: strings.TrimSpace(os.Getenv("DATABASE_CA_CERT")),
		HTTPAddr:       envOr("HTTP_ADDR", ":4003"),
		NomeEmpresa:    strings.TrimSpace(os.Getenv("NOME_EMPRESA")),
	}
	if cfg.DatabaseURL == "" {
		return Config{}, fmt.Errorf("DATABASE_URL é obrigatória")
	}

	var err error
	cfg.DatabaseURL, err = applySSLMode(cfg.DatabaseURL, strings.TrimSpace(os.Getenv("DATABASE_SSLMODE")))
	if err != nil {
		return Config{}, err
	}
	if cfg.DatabaseCACert != "" {
		mode := sslModeOf(cfg.DatabaseURL)
		if mode != "verify-ca" && mode != "verify-full" {
			return Config{}, fmt.Errorf("DATABASE_CA_CERT exige sslmode verify-ca ou verify-full (veio %q)", mode)
		}
	}

	cfg.CookieSecure, err = parseBool("COOKIE_SECURE")
	if err != nil {
		return Config{}, err
	}
	return cfg, nil
}

func parseBool(key string) (bool, error) {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return false, nil
	}
	switch strings.ToLower(v) {
	case "1", "true", "yes", "on":
		return true, nil
	case "0", "false", "no", "off":
		return false, nil
	default:
		return false, fmt.Errorf("%s: valor inválido %q", key, v)
	}
}

func applySSLMode(dsn, mode string) (string, error) {
	if mode == "" {
		return dsn, nil
	}
	if !validSSLMode(mode) {
		return "", fmt.Errorf("DATABASE_SSLMODE: valor inválido %q", mode)
	}
	if strings.Contains(dsn, "://") {
		u, err := url.Parse(dsn)
		if err != nil {
			return "", fmt.Errorf("DATABASE_URL: %w", err)
		}
		if u.Scheme != "postgres" && u.Scheme != "postgresql" {
			return "", fmt.Errorf("DATABASE_URL: esquema não suportado %q", u.Scheme)
		}
		q := u.Query()
		q.Set("sslmode", mode)
		u.RawQuery = q.Encode()
		return u.String(), nil
	}
	return setKeyword(dsn, "sslmode", mode), nil
}

func sslModeOf(dsn string) string {
	if strings.Contains(dsn, "://") {
		u, err := url.Parse(dsn)
		if err != nil {
			return ""
		}
		if mode := u.Query().Get("sslmode"); mode != "" {
			return mode
		}
		return "prefer"
	}
	for _, field := range strings.Fields(dsn) {
		if strings.HasPrefix(strings.ToLower(field), "sslmode=") {
			return field[len("sslmode="):]
		}
	}
	return "prefer"
}

func setKeyword(dsn, key, value string) string {
	prefix := key + "="
	fields := strings.Fields(dsn)
	found := false
	for i, field := range fields {
		if strings.HasPrefix(strings.ToLower(field), prefix) {
			fields[i] = prefix + value
			found = true
		}
	}
	if !found {
		fields = append(fields, prefix+value)
	}
	return strings.Join(fields, " ")
}

func validSSLMode(mode string) bool {
	switch mode {
	case "disable", "allow", "prefer", "require", "verify-ca", "verify-full":
		return true
	default:
		return false
	}
}

func envOr(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}
