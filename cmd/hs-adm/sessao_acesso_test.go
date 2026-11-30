package main

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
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

func TestSSOFalhaAoConsultarAutorizacaoNaoAutentica(t *testing.T) {
	app := testApp(t, false)
	app.tentativas = auth.NovoLimiteTentativas()
	app.ssoEntrada = &stubSSO{err: errors.New("autorização indisponível")}

	entrada := postSSO(t, app, nil, "token")
	if entrada.Code != http.StatusInternalServerError {
		t.Fatalf("SSO = %d, esperado 500", entrada.Code)
	}

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	for _, cookie := range entrada.Result().Cookies() {
		req.AddCookie(cookie)
	}
	home := httptest.NewRecorder()
	app.routes().ServeHTTP(home, req)
	if home.Code != http.StatusSeeOther || home.Header().Get("Location") != "/login" {
		t.Fatalf("sessão após erro de autorização: %d %q", home.Code, home.Header().Get("Location"))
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
