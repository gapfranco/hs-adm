package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"hs-adm/internal/auth"
	"hs-adm/internal/store"
)

func TestLoginPostAbreSessaoAdministrativa(t *testing.T) {
	hash, err := auth.GerarHashCom("certa", 32, 1, 1)
	if err != nil {
		t.Fatal(err)
	}
	app := testApp(t, false)
	app.authn = auth.Authenticator{
		Logins: stubLogins{login: auth.Login{
			IDUsu: 10, Email: "a@b.c", SenhaHash: hash,
		}},
		Passwords: auth.Argon2idVerifier{},
	}
	app.solucao = stubSolucao(func(context.Context, string) (store.Solucao, error) {
		return store.Solucao{Nome: store.SolucaoHSADM}, nil
	})

	body, cookies := loginGet(t, app)
	rr := loginPost(t, app, cookies, tokenCSRF(t, body), "a@b.c", "certa")
	if rr.Code != http.StatusSeeOther || rr.Header().Get("Location") != "/" {
		t.Fatalf("login = %d %s", rr.Code, rr.Header().Get("Location"))
	}
	verificaSessaoAdministrativa(t, app, rr.Result().Cookies(), 10, "a@b.c")
	pagina, cookies := getAuthed(t, app, rr.Result().Cookies(), "/")
	if strings.Contains(pagina, "Local</summary>") || !strings.Contains(pagina, "Sair</button>") {
		t.Fatal("cabeçalho deve mostrar Sair sem o botão Local")
	}
	sai := logoutPost(t, app, cookies, tokenCSRF(t, pagina))
	if sai.Code != http.StatusSeeOther || sai.Header().Get("Location") != "/login" {
		t.Fatalf("logout = %d %s", sai.Code, sai.Header().Get("Location"))
	}
	ctx := carregaSessao(t, app, sai.Result().Cookies())
	if app.sessionManager.Exists(ctx, "authenticatedUserID") || app.sessionManager.Exists(ctx, "authenticatedUser") {
		t.Fatal("logout deixou a identidade na sessão")
	}
}

func verificaSessaoAdministrativa(t *testing.T, app *application, cookies []*http.Cookie, idUsuario int64, email string) context.Context {
	t.Helper()
	ctx := carregaSessao(t, app, cookies)
	if app.sessionManager.GetInt64(ctx, "authenticatedUserID") != idUsuario || app.sessionManager.GetString(ctx, "authenticatedUser") != email {
		t.Fatal("identidade da sessão")
	}
	for _, chave := range []string{"idGrupo", "codEmp", "local", "empresa", "filial"} {
		if app.sessionManager.Exists(ctx, chave) {
			t.Errorf("chave operacional na sessão: %s", chave)
		}
	}
	return ctx
}

// O HS/ADM só aceita usuário e senha. /sso não existe mais e não pode abrir sessão.
func TestSSORemovidoNaoAbreSessao(t *testing.T) {
	app := testApp(t, false)
	form := url.Values{}
	form.Set("token", "qualquer")
	req := httptest.NewRequest(http.MethodPost, "/sso", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rr := httptest.NewRecorder()
	app.routes().ServeHTTP(rr, req)
	if rr.Code == http.StatusSeeOther && rr.Header().Get("Location") == "/" {
		t.Fatalf("POST /sso não deveria autenticar: %d %s", rr.Code, rr.Header().Get("Location"))
	}

	req = httptest.NewRequest(http.MethodGet, "/sso?token=qualquer", nil)
	rr = httptest.NewRecorder()
	app.routes().ServeHTTP(rr, req)
	if rr.Code != http.StatusSeeOther || rr.Header().Get("Location") != "/login" {
		t.Fatalf("GET /sso = %d %s, esperado redirecionar para /login", rr.Code, rr.Header().Get("Location"))
	}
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
