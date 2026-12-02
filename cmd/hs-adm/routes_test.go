package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"hs-adm/internal/store"
)

type stubSolucao func(context.Context, string) (store.Solucao, error)

func (s stubSolucao) BuscarSolucao(ctx context.Context, nome string) (store.Solucao, error) {
	return s(ctx, nome)
}

func TestHomeMostraSolucao(t *testing.T) {
	app := testApp(t, false)
	consultas := 0
	app.solucao = stubSolucao(func(_ context.Context, nome string) (store.Solucao, error) {
		consultas++
		if nome != store.SolucaoHSADM {
			t.Fatalf("solução consultada = %q", nome)
		}
		return store.Solucao{Nome: "HS/ADM", Descricao: "Administração\n<Grupo & filial>"}, nil
	})

	rr := httptest.NewRecorder()
	app.routes().ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/", nil))
	if rr.Code != http.StatusSeeOther || rr.Header().Get("Location") != "/login" || consultas != 0 {
		t.Fatalf("sem sessão: status=%d redirect=%q consultas=%d", rr.Code, rr.Header().Get("Location"), consultas)
	}

	cookies := sessaoAuth(t, app, 7)
	for _, alvo := range []string{"/", "http://example.test"} {
		body, _ := getAuthed(t, app, cookies, alvo)
		titulo := strings.Index(body, `<h1 class="page-header-title">HS/ADM</h1>`)
		descricao := strings.Index(body, "Administração\n&lt;Grupo &amp; filial&gt;")
		if titulo < 0 || descricao <= titulo {
			t.Errorf("%s sem título seguido da descrição escapada", alvo)
		}
		if !strings.Contains(body, "Bem-vindo, ") || strings.Contains(body, "Estrutura do menu") {
			t.Errorf("%s sem boas-vindas ou ainda com os cards removidos", alvo)
		}
	}
}
