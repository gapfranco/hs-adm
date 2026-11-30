package main

import (
	"context"
	"html"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"hs-adm/internal/auth"
)

type stubLogins struct {
	login auth.Login
}

func (s stubLogins) FindByEmail(context.Context, string) (auth.Login, error) {
	return s.login, nil
}

func TestLoginMensagemGenerica(t *testing.T) {
	hash, err := auth.GerarHashCom("certa", 32, 1, 1)
	if err != nil {
		t.Fatal(err)
	}
	app := testApp(t, false)
	app.authn = auth.Authenticator{
		Logins: stubLogins{login: auth.Login{
			IDUsu: 10, Email: "Ana@Example.com", SenhaHash: hash,
		}},
		Passwords: auth.Argon2idVerifier{},
	}
	app.tentativas = auth.NovoLimiteTentativas()
	app.tentativas.Max = 1

	body, cookies := loginGet(t, app)
	if strings.Contains(body, "Credenciais inválidas") {
		t.Fatal("a tela inicial não deve mostrar o erro")
	}

	recusa := loginPost(t, app, cookies, tokenCSRF(t, body), " Ana@Example.com ", "errada")
	if recusa.Code != http.StatusUnprocessableEntity || !strings.Contains(recusa.Body.String(), "Credenciais inválidas") {
		t.Fatalf("recusa = %d %s", recusa.Code, recusa.Body.String())
	}

	recusa2 := loginPost(t, app, cookies, tokenCSRF(t, recusa.Body.String()), "Ana@Example.com", "certa")
	if recusa2.Code != http.StatusUnprocessableEntity || !strings.Contains(recusa2.Body.String(), "Credenciais inválidas") {
		t.Fatalf("limite = %d %s", recusa2.Code, recusa2.Body.String())
	}
}

func loginGet(t *testing.T, app *application) (string, []*http.Cookie) {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, "/login", nil)
	rr := httptest.NewRecorder()
	app.routes().ServeHTTP(rr, req)
	res := rr.Result()
	defer res.Body.Close()
	body, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatal(err)
	}
	if res.StatusCode != http.StatusOK {
		t.Fatalf("get = %d", res.StatusCode)
	}
	return string(body), res.Cookies()
}

func loginPost(t *testing.T, app *application, cookies []*http.Cookie, token, usuario, senha string) *httptest.ResponseRecorder {
	t.Helper()
	form := url.Values{}
	form.Set("csrf_token", token)
	form.Set("usuario", usuario)
	form.Set("senha", senha)
	req := httptest.NewRequest(http.MethodPost, "/login", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Sec-Fetch-Site", "same-origin")
	for _, c := range cookies {
		req.AddCookie(c)
	}
	rr := httptest.NewRecorder()
	app.routes().ServeHTTP(rr, req)
	return rr
}

func tokenCSRF(t *testing.T, body string) string {
	t.Helper()
	const marcador = `name="csrf_token" value="`
	i := strings.Index(body, marcador)
	if i < 0 {
		t.Fatal("sem csrf")
	}
	resto := body[i+len(marcador):]
	j := strings.Index(resto, `"`)
	if j < 0 {
		t.Fatal("csrf truncado")
	}
	return html.UnescapeString(resto[:j])
}
