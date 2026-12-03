package main

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"

	"hs-adm/internal/store"
)

type fakeAcessos struct {
	linhas  []store.AcessoLinha
	opcoes  store.OpcoesAcesso
	refs    store.ReferenciasAcesso
	duplica bool
	salvos  []store.Acesso
	apagado int64
}

func (f *fakeAcessos) ListarAcessos(_ context.Context, limite int, desloc int64) ([]store.AcessoLinha, error) {
	fim := min(int(desloc)+limite, len(f.linhas))
	if int(desloc) >= fim {
		return nil, nil
	}
	return f.linhas[desloc:fim], nil
}

func (f *fakeAcessos) BuscarAcesso(_ context.Context, id int64) (store.Acesso, error) {
	for _, l := range f.linhas {
		if l.ID == id {
			return l.Acesso, nil
		}
	}
	return store.Acesso{}, pgx.ErrNoRows
}

func (f *fakeAcessos) OpcoesAcesso(context.Context) (store.OpcoesAcesso, error) { return f.opcoes, nil }

func (f *fakeAcessos) ValidarAcesso(context.Context, store.Acesso) (store.ReferenciasAcesso, error) {
	return f.refs, nil
}

func (f *fakeAcessos) ExisteAcesso(context.Context, store.Acesso) (bool, error) {
	return f.duplica, nil
}

func (f *fakeAcessos) IncluirAcesso(_ context.Context, a store.Acesso) (int64, error) {
	f.salvos = append(f.salvos, a)
	return 99, nil
}

func (f *fakeAcessos) AlterarAcesso(_ context.Context, a store.Acesso) error {
	f.salvos = append(f.salvos, a)
	return nil
}

func (f *fakeAcessos) ExcluirAcesso(_ context.Context, id int64) error {
	f.apagado = id
	return nil
}

func novoFakeAcessos(n int) *fakeAcessos {
	f := &fakeAcessos{
		refs: store.ReferenciasAcesso{Grupo: true, Empresa: true, Filial: true, Solucao: true, Perfil: true, Aplicacao: true, Usuario: true},
		opcoes: store.OpcoesAcesso{
			Grupos:     []store.OpcaoGrupo{{ID: 1, Descricao: "Grupo Um"}, {ID: 2, Descricao: "Grupo Dois"}},
			Empresas:   []store.OpcaoEmpresa{{Grupo: 1, Codigo: 10, Descricao: "Empresa 10"}, {Grupo: 2, Codigo: 10, Descricao: "Outra"}},
			Filiais:    []store.OpcaoFilial{{Grupo: 1, Empresa: 10, Codigo: 0, Descricao: "Matriz"}, {Grupo: 2, Empresa: 10, Codigo: 0, Descricao: "Matriz 2"}},
			Solucoes:   []store.OpcaoSolucao{{ID: 1, Descricao: "Financeiro"}},
			Perfis:     []store.OpcaoPerfil{{ID: 5, Solucao: 1, Descricao: "Contas"}},
			Aplicacoes: []store.OpcaoAplicacao{{Codigo: "FIN001", Perfil: 5, Descricao: "Contas a pagar"}},
			Usuarios:   []store.OpcaoUsuario{{Grupo: 1, ID: 100, Descricao: "ANA"}, {Grupo: 2, ID: 100, Descricao: "BETO"}},
		},
	}
	for i := 1; i <= n; i++ {
		f.linhas = append(f.linhas, store.AcessoLinha{
			Acesso:    store.Acesso{ID: int64(i), Grupo: 1, Empresa: 10, Filial: 0, Solucao: 1, Perfil: 5, Aplicacao: "FIN001", Usuario: 100, Consulta: true},
			GrupoDesc: "Grupo Um", EmpresaDesc: "Empresa 10", FilialDesc: "Matriz", SolucaoDesc: "Financeiro",
			PerfilDesc: "Contas", AplicacaoDesc: fmt.Sprintf("Contas a pagar %d", i), UsuarioDesc: "ANA",
		})
	}
	return f
}

func acessosApp(t *testing.T, f *fakeAcessos) (*application, []*http.Cookie) {
	t.Helper()
	app := testApp(t, false)
	app.acessos = f
	return app, sessaoAuth(t, app, 7)
}

func postAcesso(t *testing.T, app *application, cookies []*http.Cookie, path string, valores url.Values) *httptest.ResponseRecorder {
	t.Helper()
	pagina, cookies := getAuthed(t, app, cookies, path)
	valores.Set("csrf_token", tokenCSRF(t, pagina))
	req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(valores.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Sec-Fetch-Site", "same-origin")
	for _, c := range cookies {
		req.AddCookie(c)
	}
	rr := httptest.NewRecorder()
	app.routes().ServeHTTP(rr, req)
	return rr
}

func formularioValido() url.Values {
	return url.Values{
		"grupo": {"1"}, "empresa": {"10"}, "filial": {"0"}, "solucao": {"1"},
		"perfil": {"5"}, "aplicacao": {"FIN001"}, "usuario": {"100"},
		"inclusao": {"1"}, "consulta": {"1"},
	}
}

func TestAcessosExigeLogin(t *testing.T) {
	app := testApp(t, false)
	app.acessos = novoFakeAcessos(1)
	for _, caminho := range []string{"/acessos", "/acessos/novo", "/acessos/1/alterar", "/acessos/1/excluir"} {
		rr := httptest.NewRecorder()
		app.routes().ServeHTTP(rr, httptest.NewRequest(http.MethodGet, caminho, nil))
		if rr.Code != http.StatusSeeOther || rr.Header().Get("Location") != "/login" {
			t.Errorf("%s sem sessão = %d %s", caminho, rr.Code, rr.Header().Get("Location"))
		}
	}
}

func TestGridDeAcessosPagina15PorPagina(t *testing.T) {
	app, cookies := acessosApp(t, novoFakeAcessos(16))

	body, _ := getAuthed(t, app, cookies, "/acessos")
	if n := strings.Count(body, `href="/acessos/`) - 1; n != 15*2 {
		t.Fatalf("links de ação na página 1 = %d, esperado 30", n)
	}
	for _, trecho := range []string{
		`>Grupo</th>`, `>Empresa</th>`, `>Filial</th>`, `>Solução</th>`, `>Perfil</th>`, `>Aplicação</th>`, `>Usuário</th>`,
		`1 · Grupo Um`, `10 · Empresa 10`, `0 · Matriz`, `5 · Contas`, `FIN001 · Contas a pagar 1<`, `100 · ANA`,
		`href="/acessos/novo"`, `Novo registro`, `href="?pagina=2"`, `href="/acessos/1/alterar"`, `href="/acessos/1/excluir"`,
	} {
		if !strings.Contains(body, trecho) {
			t.Errorf("página 1 sem %q", trecho)
		}
	}
	if strings.Contains(body, "Contas a pagar 16") || strings.Contains(body, "<select") {
		t.Error("página 1 mostra o 16º registro ou tem filtros")
	}

	body, _ = getAuthed(t, app, cookies, "/acessos?pagina=2")
	if !strings.Contains(body, "Contas a pagar 16") || strings.Contains(body, "Contas a pagar 15<") ||
		!strings.Contains(body, `href="?pagina=1"`) || strings.Contains(body, `href="?pagina=3"`) {
		t.Error("página 2 deveria ter só o 16º registro e link para a primeira")
	}
}

func TestFormularioNovoAcessoTemTresSecoesESemMarcas(t *testing.T) {
	app, cookies := acessosApp(t, novoFakeAcessos(0))
	body, _ := getAuthed(t, app, cookies, "/acessos/novo")
	for _, trecho := range []string{
		`Grupo, empresa e filial`, `Solução, perfil e aplicação`, `Usuário e permissões`,
		`name="grupo"`, `name="empresa"`, `data-depende="acesso-grupo acesso-empresa"`,
		`name="solucao"`, `name="perfil"`, `name="aplicacao"`, `data-depende="acesso-perfil"`,
		`name="usuario"`, `data-pai="1:10"`, `/static/js/acessos.js`,
		`name="super"`, `name="inclusao"`, `name="alteracao"`, `name="consulta"`, `name="exclusao"`,
	} {
		if !strings.Contains(body, trecho) {
			t.Errorf("formulário sem %q", trecho)
		}
	}
	if strings.Contains(body, " selected") || strings.Contains(body, " checked") {
		t.Error("registro novo deve começar sem seleção e com todas as permissões desmarcadas")
	}
}

func TestIncluirAcessoGravaBooleans(t *testing.T) {
	f := novoFakeAcessos(0)
	app, cookies := acessosApp(t, f)

	rr := postAcesso(t, app, cookies, "/acessos/novo", formularioValido())
	if rr.Code != http.StatusSeeOther || rr.Header().Get("Location") != "/acessos" {
		t.Fatalf("inclusão = %d %s", rr.Code, rr.Body.String())
	}
	if len(f.salvos) != 1 {
		t.Fatalf("gravações = %d", len(f.salvos))
	}
	esperado := store.Acesso{Grupo: 1, Empresa: 10, Filial: 0, Solucao: 1, Perfil: 5, Aplicacao: "FIN001", Usuario: 100,
		Inclusao: true, Consulta: true}
	if f.salvos[0] != esperado {
		t.Fatalf("acesso gravado = %+v, esperado %+v", f.salvos[0], esperado)
	}
}

func TestIncluirAcessoRecusaAntesDeGravar(t *testing.T) {
	casos := []struct {
		nome     string
		ajusta   func(*fakeAcessos, url.Values)
		status   int
		mensagem string
	}{
		{"sem filial", func(_ *fakeAcessos, v url.Values) { v.Del("filial") }, 422, "Selecione a filial."},
		{"sem aplicação", func(_ *fakeAcessos, v url.Values) { v.Set("aplicacao", " ") }, 422, "Selecione a aplicação."},
		{"número inválido", func(_ *fakeAcessos, v url.Values) { v.Set("usuario", "x") }, 422, "Selecione o usuário."},
		{"empresa fora do grupo", func(f *fakeAcessos, _ url.Values) { f.refs.Empresa = false }, 422, "A empresa selecionada não pertence ao grupo."},
		{"filial fora da empresa", func(f *fakeAcessos, _ url.Values) { f.refs.Filial = false }, 422, "A filial selecionada não pertence à empresa."},
		{"perfil fora da solução", func(f *fakeAcessos, _ url.Values) { f.refs.Perfil = false }, 422, "O perfil selecionado não pertence à solução."},
		{"aplicação fora do perfil", func(f *fakeAcessos, _ url.Values) { f.refs.Aplicacao = false }, 422, "A aplicação selecionada não pertence ao perfil."},
		{"usuário fora do grupo", func(f *fakeAcessos, _ url.Values) { f.refs.Usuario = false }, 422, "O usuário selecionado não pertence ao grupo."},
		{"duplicado", func(f *fakeAcessos, _ url.Values) { f.duplica = true }, 409, "Já existe um acesso"},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			f := novoFakeAcessos(0)
			app, cookies := acessosApp(t, f)
			valores := formularioValido()
			c.ajusta(f, valores)
			rr := postAcesso(t, app, cookies, "/acessos/novo", valores)
			body := rr.Body.String()
			if rr.Code != c.status || !strings.Contains(body, c.mensagem) || len(f.salvos) != 0 {
				t.Fatalf("status = %d, gravações = %d, corpo sem %q", rr.Code, len(f.salvos), c.mensagem)
			}
			if c.nome == "duplicado" && (!strings.Contains(body, `<option value="10" data-pai="1" selected>`) ||
				!strings.Contains(body, `<option value="FIN001" data-pai="5" selected>`) ||
				!strings.Contains(body, `<option value="100" data-pai="1" selected>`)) {
				t.Error("o erro deve reabrir o formulário com as seleções preservadas")
			}
			if c.nome == "duplicado" && (!strings.Contains(body, `value="1" checked`) || strings.Count(body, " checked") != 2) {
				t.Error("o erro deve preservar as permissões marcadas")
			}
		})
	}
}

func TestAlterarAcessoCarregaSelecaoEPermissoes(t *testing.T) {
	f := novoFakeAcessos(1)
	f.linhas[0].Super, f.linhas[0].Exclusao, f.linhas[0].Consulta = true, true, false
	app, cookies := acessosApp(t, f)

	body, _ := getAuthed(t, app, cookies, "/acessos/1/alterar")
	for _, trecho := range []string{
		`<option value="1" selected>`, `<option value="10" data-pai="1" selected>`, `<option value="0" data-pai="1:10" selected>`,
		`<option value="5" data-pai="1" selected>`, `<option value="FIN001" data-pai="5" selected>`, `<option value="100" data-pai="1" selected>`,
		`name="super" value="1" checked`, `name="exclusao" value="1" checked`,
	} {
		if !strings.Contains(body, trecho) {
			t.Errorf("alteração sem %q", trecho)
		}
	}
	if strings.Count(body, " checked") != 2 {
		t.Errorf("permissões marcadas = %d, esperado 2", strings.Count(body, " checked"))
	}

	valores := formularioValido()
	rr := postAcesso(t, app, cookies, "/acessos/1/alterar", valores)
	if rr.Code != http.StatusSeeOther || len(f.salvos) != 1 || f.salvos[0].ID != 1 || f.salvos[0].Super || f.salvos[0].Exclusao {
		t.Fatalf("alteração = %d, gravado %+v", rr.Code, f.salvos)
	}

	rr = httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/acessos/77/alterar", nil)
	for _, c := range cookies {
		req.AddCookie(c)
	}
	app.routes().ServeHTTP(rr, req)
	if rr.Code != http.StatusNotFound {
		t.Fatalf("acesso inexistente = %d", rr.Code)
	}
}

func TestExcluirAcessoPedeConfirmacaoEUsaPost(t *testing.T) {
	f := novoFakeAcessos(1)
	app, cookies := acessosApp(t, f)

	body, _ := getAuthed(t, app, cookies, "/acessos/1/excluir")
	if !strings.Contains(body, `action="/acessos/1/excluir"`) || !strings.Contains(body, `name="csrf_token"`) || f.apagado != 0 {
		t.Fatal("a tela de confirmação deve usar POST com CSRF e não excluir no GET")
	}

	rr := postAcesso(t, app, cookies, "/acessos/1/excluir", url.Values{})
	if rr.Code != http.StatusSeeOther || rr.Header().Get("Location") != "/acessos" || f.apagado != 1 {
		t.Fatalf("exclusão = %d, apagado = %d", rr.Code, f.apagado)
	}

	req := httptest.NewRequest(http.MethodPost, "/acessos/1/excluir", strings.NewReader(""))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	for _, c := range cookies {
		req.AddCookie(c)
	}
	f.apagado = 0
	rr = httptest.NewRecorder()
	app.routes().ServeHTTP(rr, req)
	if rr.Code == http.StatusSeeOther || f.apagado != 0 {
		t.Fatalf("POST sem CSRF excluiu: %d", rr.Code)
	}
}
