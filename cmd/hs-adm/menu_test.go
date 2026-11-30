package main

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"hs-adm/internal/store"
)

type stubMenu struct {
	listar func(string) ([]store.PerfilMenu, error)
	buscar func(string, int64) (string, error)
}

func (s stubMenu) BuscarAplicacaoSemRota(_ context.Context, solucao string, id int64) (string, error) {
	return s.buscar(solucao, id)
}

func TestTodoMostraAplicacaoSemRota(t *testing.T) {
	app := testApp(t, false)
	app.menu = stubMenu{
		listar: func(string) ([]store.PerfilMenu, error) {
			return []store.PerfilMenu{
				{Nome: "Gestão", Aplicacoes: []store.AplicacaoMenu{{ID: 3, Nome: "Histórico"}}},
				{Nome: "Consultas", Aplicacoes: []store.AplicacaoMenu{{ID: 7, Nome: "Relatórios & consultas"}}},
			}, nil
		},
		buscar: func(solucao string, id int64) (string, error) {
			if solucao != store.SolucaoHSADM {
				t.Fatalf("solução consultada = %q", solucao)
			}
			if id != 7 {
				return "", store.ErrAplicacaoNaoEncontrada
			}
			return "Relatórios & consultas", nil
		},
	}

	const alvo = "/todo?id_aplicacao=7"
	rr := httptest.NewRecorder()
	app.routes().ServeHTTP(rr, httptest.NewRequest(http.MethodGet, alvo, nil))
	if rr.Code != http.StatusSeeOther || rr.Header().Get("Location") != "/login" {
		t.Fatalf("sem sessão: status=%d redirect=%q", rr.Code, rr.Header().Get("Location"))
	}

	cookies := sessaoAuth(t, app, 7)
	menu, _ := getAuthed(t, app, cookies, "/")
	if n := strings.Count(menu, `href="`+alvo+`"`); n != 2 {
		t.Errorf("link da aplicação aparece %d vez(es), esperado desktop e mobile", n)
	}
	info, _ := getAuthed(t, app, cookies, alvo)
	for _, trecho := range []string{
		`<h1 class="page-header-title">Relatórios &amp; consultas</h1>`,
		"Função não implementada - aguardando desenvolvimento",
	} {
		if !strings.Contains(info, trecho) {
			t.Errorf("página sem %q", trecho)
		}
	}
	if n := strings.Count(info, `aria-current="page">Relatórios &amp; consultas</a>`); n != 2 {
		t.Errorf("aplicação atual aparece %d vez(es), esperado desktop e mobile", n)
	}
	for _, url := range []string{"/todo", "/todo?id_aplicacao=inválido", "/todo?id_aplicacao=99"} {
		req := httptest.NewRequest(http.MethodGet, url, nil)
		for _, cookie := range cookies {
			req.AddCookie(cookie)
		}
		rr := httptest.NewRecorder()
		app.routes().ServeHTTP(rr, req)
		if rr.Code != http.StatusNotFound {
			t.Errorf("%s retornou %d, esperado 404", url, rr.Code)
		}
	}
}

func (s stubMenu) ListarMenu(_ context.Context, solucao string) ([]store.PerfilMenu, error) {
	if s.listar == nil {
		return nil, nil
	}
	return s.listar(solucao)
}

func TestMenuNasPaginasAutenticadas(t *testing.T) {
	app := testApp(t, false)
	consultas := 0
	app.menu = stubMenu{listar: func(solucao string) ([]store.PerfilMenu, error) {
		consultas++
		if solucao != store.SolucaoHSADM {
			t.Fatalf("solução consultada = %q", solucao)
		}
		return []store.PerfilMenu{
			{Nome: "Gestão & Controle", Aplicacoes: []store.AplicacaoMenu{
				{Nome: "Visão & resumo", Rota: "/"},
				{Nome: "Consultar relatórios", Rota: "/relatorios"},
			}},
			{Nome: "Serviços", Aplicacoes: []store.AplicacaoMenu{{Nome: "Ajuda", Rota: "/ajuda"}}},
		}, nil
	}}

	cookies := sessaoAuth(t, app, 7)
	login := httptest.NewRequest(http.MethodGet, "/login", nil)
	for _, cookie := range cookies {
		login.AddCookie(cookie)
	}
	app.routes().ServeHTTP(httptest.NewRecorder(), login)
	if consultas != 0 {
		t.Fatalf("login consultou o menu %d vez(es)", consultas)
	}

	body, _ := getAuthed(t, app, cookies, "/")
	for _, trecho := range []string{"Gestão &amp; Controle", "Visão &amp; resumo", "Serviços", "Consultar relatórios", `href="/relatorios"`, `aria-current="page"`} {
		if n := strings.Count(body, trecho); n != 2 {
			t.Errorf("%q apareceu %d vez(es), esperado desktop e mobile", trecho, n)
		}
	}
	for _, trecho := range []string{"nav-link-active", "nav-mobile-section-active", "Sair</button>"} {
		if !strings.Contains(body, trecho) {
			t.Errorf("cabeçalho sem %q", trecho)
		}
	}

	if consultas != 1 {
		t.Errorf("consultas ao menu = %d, esperado uma por página completa", consultas)
	}
}

func TestPaginaPermaneceAcessivelSemMenu(t *testing.T) {
	app := testApp(t, false)
	cookies := sessaoAuth(t, app, 7)
	for _, err := range []error{nil, errors.New("menu indisponível")} {
		app.menu = stubMenu{listar: func(string) ([]store.PerfilMenu, error) { return nil, err }}
		body, _ := getAuthed(t, app, cookies, "/")
		if strings.Contains(body, `id="mobile-menu-btn"`) || !strings.Contains(body, "Sair</button>") {
			t.Errorf("cabeçalho inesperado com erro %v", err)
		}
	}
}

func sessaoAuth(t *testing.T, app *application, idUsuario int64) []*http.Cookie {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, "/login", nil)
	ctx, err := app.sessionManager.Load(req.Context(), "")
	if err != nil {
		t.Fatal(err)
	}
	if err := app.gravarAcessoSessao(req.WithContext(ctx), idUsuario, "a@b.c", 0); err != nil {
		t.Fatal(err)
	}
	token, _, err := app.sessionManager.Commit(ctx)
	if err != nil {
		t.Fatal(err)
	}
	return []*http.Cookie{{Name: "hsadm_session", Value: token}}
}

func getAuthed(t *testing.T, app *application, cookies []*http.Cookie, path string) (string, []*http.Cookie) {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, path, nil)
	for _, c := range cookies {
		req.AddCookie(c)
	}
	rr := httptest.NewRecorder()
	app.routes().ServeHTTP(rr, req)
	res := rr.Result()
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("%s = %d %s", path, res.StatusCode, rr.Body.String())
	}
	out := append([]*http.Cookie{}, cookies...)
	for _, c := range res.Cookies() {
		out = append(out, c)
	}
	return rr.Body.String(), out
}
