package main

import (
	"bytes"
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"

	"hs-adm/internal/auth"
	"hs-adm/internal/store"
)

type stubSSO struct {
	mu     sync.Mutex
	acesso store.SessaoSSO
	err    error
	tokens []string
	saidas []int64
}

func (s *stubSSO) BuscarSessaoSSO(_ context.Context, token string) (store.SessaoSSO, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.tokens = append(s.tokens, token)
	if s.err != nil {
		return store.SessaoSSO{}, s.err
	}
	return s.acesso, nil
}

func (s *stubSSO) RegistrarSaidaSSO(_ context.Context, id int64, _ time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.saidas = append(s.saidas, id)
	return nil
}

func TestSSOPostPrefereCampoTokenEGravaSessaoAdministrativa(t *testing.T) {
	var log bytes.Buffer
	app := testApp(t, false)
	app.logger = slog.New(slog.NewTextHandler(&log, nil))
	app.tentativas = auth.NovoLimiteTentativas()
	sso := &stubSSO{acesso: store.SessaoSSO{
		ID: 42, IDUsu: 10, Email: "Ana@Example.com",
	}}
	app.ssoEntrada = sso

	segredo := "token-super-secreto-xyz"
	form := url.Values{}
	form.Set("token", segredo)
	req := httptest.NewRequest(http.MethodPost, "/sso?token=nao-usar", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rr := httptest.NewRecorder()
	app.routes().ServeHTTP(rr, req)
	if rr.Code != http.StatusSeeOther || rr.Header().Get("Location") != "/" {
		t.Fatalf("post = %d %s", rr.Code, rr.Header().Get("Location"))
	}
	if strings.Contains(rr.Header().Get("Location"), segredo) || strings.Contains(log.String(), segredo) {
		t.Fatal("o token apareceu na resposta ou no log")
	}
	if len(sso.tokens) != 1 || sso.tokens[0] != segredo {
		t.Fatalf("tokens = %v", sso.tokens)
	}

	ctx := verificaSessaoAdministrativa(t, app, rr.Result().Cookies(), 10, "Ana@Example.com")
	if app.sessionManager.GetInt64(ctx, "sg07id") != 42 {
		t.Fatal("sg07id")
	}

	body, cookies := loginComSessao(t, app, rr.Result().Cookies())
	sai := logoutPost(t, app, cookies, tokenCSRF(t, body))
	if sai.Code != http.StatusSeeOther || sai.Header().Get("Location") != "/desconectado" {
		t.Fatalf("logout = %d %s", sai.Code, sai.Header().Get("Location"))
	}
	tela := httptest.NewRecorder()
	pedido := httptest.NewRequest(http.MethodGet, "/desconectado", nil)
	app.routes().ServeHTTP(tela, pedido)
	if tela.Code != http.StatusOK || !strings.Contains(tela.Body.String(), "Usuário desconectado, pode fechar o navegador") {
		t.Fatalf("desconectado = %d %s", tela.Code, tela.Body.String())
	}
	if len(sso.saidas) != 1 || sso.saidas[0] != 42 {
		t.Fatalf("saídas = %v", sso.saidas)
	}
}

func TestSSOGetRedirecionaSemTokenNaURL(t *testing.T) {
	var log bytes.Buffer
	app := testApp(t, false)
	app.logger = slog.New(slog.NewTextHandler(&log, nil))
	app.tentativas = auth.NovoLimiteTentativas()
	segredo := "token-da-query-abc"
	app.ssoEntrada = &stubSSO{acesso: store.SessaoSSO{ID: 3, IDUsu: 10, Email: "a@b.c"}}

	req := httptest.NewRequest(http.MethodGet, "/sso?token="+url.QueryEscape(segredo), nil)
	rr := httptest.NewRecorder()
	app.routes().ServeHTTP(rr, req)
	if rr.Code != http.StatusSeeOther || rr.Header().Get("Location") != "/" {
		t.Fatalf("get = %d %s", rr.Code, rr.Header().Get("Location"))
	}
	if strings.Contains(log.String(), segredo) || !strings.Contains(log.String(), "redigido") {
		t.Fatalf("log = %s", log.String())
	}
}

func TestSSORecusaGenericaELimitePorIP(t *testing.T) {
	var log bytes.Buffer
	app := testApp(t, false)
	app.logger = slog.New(slog.NewTextHandler(&log, nil))
	app.tentativas = auth.NovoLimiteTentativas()
	app.tentativas.Max = 1
	sso := &stubSSO{err: store.ErrSSONaoEncontrado}
	app.ssoEntrada = sso

	rr := postSSO(t, app, nil, "token-recusado")
	if rr.Code != http.StatusSeeOther || rr.Header().Get("Location") != "/login" {
		t.Fatalf("recusa = %d %s", rr.Code, rr.Header().Get("Location"))
	}
	if strings.Contains(log.String(), "token-recusado") || !strings.Contains(log.String(), "não encontrado") {
		t.Fatalf("log = %s", log.String())
	}
	body, cookies := loginComSessao(t, app, rr.Result().Cookies())
	if !strings.Contains(body, "Credenciais inválidas") {
		t.Fatalf("tela = %s", body)
	}

	sso.err = nil
	sso.acesso = store.SessaoSSO{ID: 1, IDUsu: 10, Email: "a@b.c"}
	rr = postSSO(t, app, cookies, "token-que-nao-deve-entrar")
	if rr.Header().Get("Location") != "/login" {
		t.Fatalf("limite = %s", rr.Header().Get("Location"))
	}
	if len(sso.tokens) != 1 {
		t.Fatalf("o limite deveria impedir a segunda consulta: %v", sso.tokens)
	}
	if !strings.Contains(log.String(), "limite") {
		t.Fatalf("log = %s", log.String())
	}
}

func postSSO(t *testing.T, app *application, cookies []*http.Cookie, token string) *httptest.ResponseRecorder {
	t.Helper()
	form := url.Values{}
	form.Set("token", token)
	req := httptest.NewRequest(http.MethodPost, "/sso", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	for _, c := range cookies {
		req.AddCookie(c)
	}
	rr := httptest.NewRecorder()
	app.routes().ServeHTTP(rr, req)
	return rr
}

func carregaSessao(t *testing.T, app *application, cookies []*http.Cookie) context.Context {
	t.Helper()
	for _, c := range cookies {
		if c.Name != "hsadm_session" {
			continue
		}
		ctx, err := app.sessionManager.Load(context.Background(), c.Value)
		if err != nil {
			t.Fatal(err)
		}
		return ctx
	}
	t.Fatal("sem cookie de sessão")
	return nil
}

func loginComSessao(t *testing.T, app *application, cookies []*http.Cookie) (string, []*http.Cookie) {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, "/login", nil)
	for _, c := range cookies {
		req.AddCookie(c)
	}
	rr := httptest.NewRecorder()
	app.routes().ServeHTTP(rr, req)
	res := rr.Result()
	defer res.Body.Close()
	body, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatal(err)
	}
	junto := append([]*http.Cookie{}, cookies...)
	junto = append(junto, res.Cookies()...)
	return string(body), junto
}

func logoutPost(t *testing.T, app *application, cookies []*http.Cookie, token string) *httptest.ResponseRecorder {
	t.Helper()
	form := url.Values{}
	form.Set("csrf_token", token)
	req := httptest.NewRequest(http.MethodPost, "/logout", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Sec-Fetch-Site", "same-origin")
	for _, c := range cookies {
		req.AddCookie(c)
	}
	rr := httptest.NewRecorder()
	app.routes().ServeHTTP(rr, req)
	return rr
}
