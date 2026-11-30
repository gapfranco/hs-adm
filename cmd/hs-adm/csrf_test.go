package main

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/alexedwards/scs/v2"
	"github.com/go-playground/form/v4"

	"hs-adm/config"
	"hs-adm/internal/store"
)

func TestCSRFCookieFollowsConfig(t *testing.T) {
	for _, secure := range []bool{false, true} {
		app := testApp(t, secure)
		req := httptest.NewRequest(http.MethodGet, "/login", nil)
		rr := httptest.NewRecorder()
		app.routes().ServeHTTP(rr, req)
		res := rr.Result()
		defer res.Body.Close()
		_, _ = io.Copy(io.Discard, res.Body)
		if res.StatusCode != http.StatusOK {
			t.Fatalf("secure=%v status=%d", secure, res.StatusCode)
		}
		var csrf *http.Cookie
		for _, c := range res.Cookies() {
			if c.Name == "hsadm_csrf" {
				csrf = c
			}
		}
		if csrf == nil {
			t.Fatalf("secure=%v sem cookie csrf", secure)
		}
		if csrf.Secure != secure {
			t.Fatalf("secure=%v cookie.Secure=%v", secure, csrf.Secure)
		}
		if csrf.SameSite != http.SameSiteLaxMode {
			t.Fatalf("SameSite = %v", csrf.SameSite)
		}
	}
}

func testApp(t *testing.T, secure bool) *application {
	t.Helper()
	cache, err := newTemplateCache()
	if err != nil {
		t.Fatal(err)
	}
	sm := scs.New()
	sm.Lifetime = time.Hour
	sm.Cookie.Name = "hsadm_session"
	sm.Cookie.Secure = secure
	sm.Cookie.SameSite = http.SameSiteLaxMode
	return &application{
		logger:         slog.New(slog.NewTextHandler(io.Discard, nil)),
		templateCache:  cache,
		sessionManager: sm,
		formDecoder:    form.NewDecoder(),
		menu:           stubMenu{},
		solucao: stubSolucao(func(context.Context, string) (store.Solucao, error) {
			return store.Solucao{Nome: store.SolucaoHSADM}, nil
		}),
		config: config.Config{CookieSecure: secure, NomeEmpresa: "Teste"},
	}
}
