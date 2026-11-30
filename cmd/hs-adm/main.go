package main

import (
	"context"
	"html/template"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"hs-adm/config"
	"hs-adm/internal/auth"
	"hs-adm/internal/db"
	"hs-adm/internal/store"

	"github.com/alexedwards/scs/v2"
	"github.com/go-playground/form/v4"
)

type entradaSSO interface {
	BuscarSessaoSSO(ctx context.Context, token string) (store.SessaoSSO, error)
	RegistrarSaidaSSO(ctx context.Context, sg07id int64, agora time.Time) error
}

type buscadorSolucao interface {
	BuscarSolucao(ctx context.Context, nome string) (store.Solucao, error)
}

type application struct {
	logger         *slog.Logger
	templateCache  map[string]*template.Template
	sessionManager *scs.SessionManager
	formDecoder    *form.Decoder
	authn          auth.Authenticator
	tentativas     *auth.Tentativas
	ssoEntrada     entradaSSO
	menu           repositorioMenu
	solucao        buscadorSolucao
	solucoes       repositorioSolucoes
	aplicacoes     repositorioAplicacoes
	relogio        func() time.Time
	config         config.Config
}

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	if err := config.LoadEnvFile(); err != nil {
		logger.Error("falha ao ler o ambiente", "error", err)
		os.Exit(1)
	}
	cfg, err := config.Load()
	if err != nil {
		logger.Error("falha ao carregar a configuração", "error", err)
		os.Exit(1)
	}

	ctx := context.Background()
	pool, err := db.Connect(ctx, cfg.DatabaseURL, cfg.DatabaseCACert)
	if err != nil {
		logger.Error("falha ao conectar no postgres", "error", err)
		os.Exit(1)
	}
	defer pool.Close()

	pg := store.New(pool)
	if err := pg.RequireTables(ctx); err != nil {
		logger.Error("schema incompleto", "error", err)
		os.Exit(1)
	}

	templateCache, err := newTemplateCache()
	if err != nil {
		logger.Error("falha ao carregar os templates", "error", err)
		os.Exit(1)
	}

	sessionManager := scs.New()
	sessionManager.Lifetime = 24 * time.Hour
	sessionManager.Cookie.Name = "hsadm_session"
	sessionManager.Cookie.Secure = cfg.CookieSecure
	sessionManager.Cookie.HttpOnly = true
	sessionManager.Cookie.Persist = true
	sessionManager.Cookie.SameSite = http.SameSiteLaxMode
	sessionManager.Cookie.Path = "/"

	app := &application{
		logger:         logger,
		templateCache:  templateCache,
		sessionManager: sessionManager,
		formDecoder:    form.NewDecoder(),
		authn: auth.Authenticator{
			Logins:    pg,
			Passwords: auth.Argon2idVerifier{},
		},
		tentativas: auth.NovoLimiteTentativas(),
		ssoEntrada: pg,
		menu:       pg,
		solucao:    pg,
		solucoes:   pg,
		aplicacoes: pg,
		config:     cfg,
	}

	srv := &http.Server{
		Addr:         cfg.HTTPAddr,
		Handler:      app.routes(),
		ErrorLog:     log.New(os.Stderr, "", 0),
		IdleTimeout:  time.Minute,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		logger.Info("servidor no ar", "addr", cfg.HTTPAddr, "cookie_secure", cfg.CookieSecure)
		errCh <- srv.ListenAndServe()
	}()

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	select {
	case err := <-errCh:
		if err != nil && err != http.ErrServerClosed {
			logger.Error(err.Error())
			os.Exit(1)
		}
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
		defer cancel()
		logger.Info("desligando")
		if err := srv.Shutdown(shutdownCtx); err != nil {
			logger.Error("desligar", "error", err)
			os.Exit(1)
		}
	}
}
