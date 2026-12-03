package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"hs-adm/internal/store"

	"github.com/jackc/pgx/v5"
)

type stubAcessos struct {
	linhas    []store.AcessoLinha
	filtro    store.FiltroAcessos
	limite    int
	desloc    int64
	acessos   map[int64]store.Acesso
	ref       store.ReferenciasAcesso
	duplicado bool
	gravado   *store.Acesso
	excluido  int64
}

func (s *stubAcessos) ListarAcessos(_ context.Context, f store.FiltroAcessos, limite int, desloc int64) ([]store.AcessoLinha, error) {
	s.filtro, s.limite, s.desloc = f, limite, desloc
	return s.linhas, nil
}

func (s *stubAcessos) BuscarAcesso(_ context.Context, id int64) (store.Acesso, error) {
	a, ok := s.acessos[id]
	if !ok {
		return store.Acesso{}, pgx.ErrNoRows
	}
	return a, nil
}

func (s *stubAcessos) IncluirAcesso(_ context.Context, a store.Acesso) (int64, error) {
	s.gravado = &a
	return 77, nil
}

func (s *stubAcessos) AlterarAcesso(_ context.Context, a store.Acesso) error {
	s.gravado = &a
	return nil
}

func (s *stubAcessos) ExcluirAcesso(_ context.Context, id int64) error {
	s.excluido = id
	return nil
}

func (s *stubAcessos) OpcoesAcesso(context.Context) (store.OpcoesAcesso, error) {
	return store.OpcoesAcesso{
		Grupos:     []store.OpcaoGrupo{{ID: 1, Descricao: "Grupo Teste"}},
		Empresas:   []store.OpcaoEmpresa{{Grupo: 1, Codigo: 2, Descricao: "Empresa <Dois>"}},
		Filiais:    []store.OpcaoFilial{{Grupo: 1, Empresa: 2, Codigo: 3, Descricao: "Filial Três"}},
		Usuarios:   []store.OpcaoUsuario{{Grupo: 1, ID: 4, Descricao: "Ana"}},
		Solucoes:   []store.OpcaoSolucao{{ID: 6, Descricao: "ERP"}},
		Perfis:     []store.OpcaoPerfil{{ID: 5, Solucao: 6, Descricao: "Financeiro"}},
		Aplicacoes: []store.OpcaoAplicacao{{Codigo: "APP_A", Descricao: "Aplicação A", Perfil: 5}},
	}, nil
}

func (s *stubAcessos) ResolverAcesso(context.Context, store.Acesso) (store.ReferenciasAcesso, error) {
	return s.ref, nil
}

func (s *stubAcessos) ExisteAcesso(context.Context, store.Acesso) (bool, error) {
	return s.duplicado, nil
}

func referenciasOK() store.ReferenciasAcesso {
	return store.ReferenciasAcesso{
		Grupo: true, Empresa: true, Filial: true, Usuario: true, Perfil: true, Aplicacao: true,
		Solucao: 6, Nivel: 9,
	}
}

func formAcessoValido() url.Values {
	v := url.Values{}
	v.Set("grupo", "1")
	v.Set("empresa", "1:2")
	v.Set("filial", "1:2:3")
	v.Set("usuario", "1:4")
	v.Set("perfil", "5")
	v.Set("aplicacao", "APP_A")
	v.Set("consulta", "1")
	return v
}

func postAcesso(t *testing.T, app *application, cookies []*http.Cookie, path string, v url.Values) *httptest.ResponseRecorder {
	t.Helper()
	body, cookies := getAuthed(t, app, cookies, path)
	v.Set("csrf_token", tokenCSRF(t, body))
	req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(v.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Sec-Fetch-Site", "same-origin")
	for _, c := range cookies {
		req.AddCookie(c)
	}
	rr := httptest.NewRecorder()
	app.routes().ServeHTTP(rr, req)
	return rr
}

func appAcessos(t *testing.T) (*application, *stubAcessos) {
	t.Helper()
	app := testApp(t, false)
	stub := &stubAcessos{
		acessos: map[int64]store.Acesso{
			9: {ID: 9, Grupo: 1, Empresa: 2, Filial: 3, Usuario: 4, Perfil: 5, Aplicacao: "APP_A", Solucao: 6, Nivel: 9, Consulta: true},
		},
		ref: referenciasOK(),
	}
	app.acessos = stub
	return app, stub
}

func TestAcessosExigeLoginEMostraGrid(t *testing.T) {
	app, stub := appAcessos(t)
	stub.linhas = []store.AcessoLinha{{
		Acesso:    store.Acesso{ID: 3, Grupo: 1, Empresa: 2, Filial: 3, Usuario: 4, Perfil: 5, Aplicacao: "APP_A", Solucao: 6, Consulta: true, Super: true},
		GrupoDesc: "Grupo Teste", EmpresaDesc: "Empresa <Dois>", UsuarioDesc: "Ana", PerfilDesc: "Financeiro",
		SolucaoDesc: "ERP", AplicacaoDesc: "Aplicação A",
	}}

	rr := httptest.NewRecorder()
	app.routes().ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/acessos", nil))
	if rr.Code != http.StatusSeeOther || rr.Header().Get("Location") != "/login" {
		t.Fatalf("sem sessão: %d %q", rr.Code, rr.Header().Get("Location"))
	}

	body, _ := getAuthed(t, app, sessaoAuth(t, app, 1), "/acessos")
	for _, trecho := range []string{
		"1 · Grupo Teste", "2 · Empresa &lt;Dois&gt;", "3</td>", "4 · Ana", "5 · Financeiro",
		"APP_A · Aplicação A", "6 · ERP", `href="/acessos/3/alterar"`, `href="/acessos/3/excluir"`,
		`href="/acessos/novo"`, `name="grupo"`, `name="empresa"`, `name="filial"`, `name="usuario"`,
		`name="perfil"`, `name="solucao"`, "Solução / Aplicação", "Excl.",
	} {
		if !strings.Contains(body, trecho) {
			t.Errorf("grid sem %q", trecho)
		}
	}
	if stub.limite != 16 || stub.desloc != 0 {
		t.Errorf("consulta com limite %d, deslocamento %d", stub.limite, stub.desloc)
	}
	if strings.Contains(body, "Limpar filtros") {
		t.Error("botão de limpar sem filtro")
	}
}

func TestAcessosFiltraEPaginaMantendoFiltros(t *testing.T) {
	app, stub := appAcessos(t)
	for range 16 {
		stub.linhas = append(stub.linhas, store.AcessoLinha{Acesso: store.Acesso{ID: int64(len(stub.linhas) + 1)}})
	}

	alvo := "/acessos?grupo=1&empresa=1:2&filial=1:2:3&usuario=1:4&perfil=5&solucao=6&pagina=2"
	body, _ := getAuthed(t, app, sessaoAuth(t, app, 1), alvo)
	f := stub.filtro
	if f.Grupo == nil || *f.Grupo != 1 || f.Empresa == nil || *f.Empresa != (store.ChaveEmpresa{Grupo: 1, Empresa: 2}) ||
		f.Filial == nil || *f.Filial != (store.ChaveFilial{Grupo: 1, Empresa: 2, Filial: 3}) ||
		f.Usuario == nil || *f.Usuario != (store.ChaveUsuario{Grupo: 1, Usuario: 4}) ||
		f.Perfil == nil || *f.Perfil != 5 || f.Solucao == nil || *f.Solucao != 6 {
		t.Fatalf("filtro = %+v", f)
	}
	if stub.limite != 16 || stub.desloc != 15 {
		t.Errorf("limite %d, deslocamento %d", stub.limite, stub.desloc)
	}
	if n := strings.Count(body, "<tr>"); n != 16 {
		t.Errorf("linhas exibidas = %d (cabeçalho + 15)", n)
	}
	for _, trecho := range []string{
		"Limpar filtros", "pagina=3", "pagina=1", "perfil=5", "solucao=6", "empresa=1%3a2",
	} {
		if !strings.Contains(strings.ToLower(body), strings.ToLower(trecho)) {
			t.Errorf("paginação sem %q", trecho)
		}
	}
	if !strings.Contains(body, `<option value="1:2" data-pai="1" selected>`) {
		t.Error("filtro de empresa não voltou selecionado")
	}

	getAuthed(t, app, sessaoAuth(t, app, 1), "/acessos?grupo=abc&empresa=1&perfil=-3")
	f = stub.filtro
	if f.Grupo != nil || f.Empresa != nil || f.Perfil != nil {
		t.Errorf("filtros inválidos aceitos: %+v", f)
	}
}

func TestAcessoFormMostraCampos(t *testing.T) {
	app, _ := appAcessos(t)
	body, _ := getAuthed(t, app, sessaoAuth(t, app, 1), "/acessos/9/alterar")
	for _, trecho := range []string{
		"Alterar acesso", `value="9"`, "Identificação", "Quem acessa", "O que acessa", "Privilégios de acesso",
		"Super_Usuário", "Inclusão", "Alteração", "Consulta", "Exclusão",
		`<option value="1:2:3" data-pai="1:2" data-avo="1" selected>`, `<option value="APP_A" data-pai="5" selected>`,
		`name="consulta" value="1" checked`, `href="/acessos/9/excluir"`, "Novo", "Salvar",
	} {
		if !strings.Contains(body, trecho) {
			t.Errorf("formulário sem %q", trecho)
		}
	}
	if strings.Contains(body, `name="super" value="1" checked`) || strings.Contains(body, `name="exclusao" value="1" checked`) {
		t.Error("privilégio marcado sem estar gravado")
	}

	novo, _ := getAuthed(t, app, sessaoAuth(t, app, 1), "/acessos/novo")
	if !strings.Contains(novo, "Automático") || strings.Contains(novo, "checked") || strings.Contains(novo, "/excluir") {
		t.Error("formulário novo com valores ou exclusão")
	}

	rr := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/acessos/999/alterar", nil)
	req.AddCookie(sessaoAuth(t, app, 1)[0])
	app.routes().ServeHTTP(rr, req)
	if rr.Code != http.StatusNotFound {
		t.Errorf("acesso inexistente = %d", rr.Code)
	}
}

func TestAcessoSalvaDerivandoSolucaoENivel(t *testing.T) {
	app, stub := appAcessos(t)
	cookies := sessaoAuth(t, app, 1)

	rr := postAcesso(t, app, cookies, "/acessos/novo", formAcessoValido())
	if rr.Code != http.StatusSeeOther || rr.Header().Get("Location") != "/acessos/77/alterar" {
		t.Fatalf("inclusão = %d %q %s", rr.Code, rr.Header().Get("Location"), rr.Body.String())
	}
	want := store.Acesso{
		Grupo: 1, Empresa: 2, Filial: 3, Usuario: 4, Perfil: 5, Aplicacao: "APP_A",
		Solucao: 6, Nivel: 9, Consulta: true,
	}
	if stub.gravado == nil || *stub.gravado != want {
		t.Fatalf("gravado = %+v", stub.gravado)
	}

	v := formAcessoValido()
	v.Set("super", "1")
	v.Set("exclusao", "1")
	rr = postAcesso(t, app, cookies, "/acessos/9/alterar", v)
	if rr.Code != http.StatusSeeOther || rr.Header().Get("Location") != "/acessos/9/alterar" {
		t.Fatalf("alteração = %d", rr.Code)
	}
	if stub.gravado.ID != 9 || !stub.gravado.Super || !stub.gravado.Exclusao || !stub.gravado.Consulta {
		t.Fatalf("alterado = %+v", stub.gravado)
	}
}

func TestAcessoRecusaDadosInvalidos(t *testing.T) {
	casos := []struct {
		nome     string
		ajustar  func(*stubAcessos, url.Values)
		status   int
		mensagem string
	}{
		{"campo vazio", func(_ *stubAcessos, v url.Values) { v.Del("usuario") }, 422, "Informe grupo, empresa, filial, usuário, perfil e aplicação."},
		{"empresa de outro grupo", func(_ *stubAcessos, v url.Values) { v.Set("empresa", "2:2") }, 422, "Informe grupo"},
		{"filial de outra empresa", func(_ *stubAcessos, v url.Values) { v.Set("filial", "1:9:3") }, 422, "Informe grupo"},
		{"chave malformada", func(_ *stubAcessos, v url.Values) { v.Set("perfil", "abc") }, 422, "Informe grupo"},
		{"empresa inexistente", func(s *stubAcessos, _ url.Values) { s.ref.Empresa = false }, 422, "A empresa informada não existe neste grupo."},
		{"usuário inexistente", func(s *stubAcessos, _ url.Values) { s.ref.Usuario = false }, 422, "O usuário informado não existe neste grupo."},
		{"aplicação de outro perfil", func(s *stubAcessos, _ url.Values) { s.ref.Aplicacao = false }, 422, "não pertence ao perfil escolhido"},
		{"duplicado", func(s *stubAcessos, _ url.Values) { s.duplicado = true }, 409, "Já existe um acesso"},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			app, stub := appAcessos(t)
			v := formAcessoValido()
			c.ajustar(stub, v)
			rr := postAcesso(t, app, sessaoAuth(t, app, 1), "/acessos/novo", v)
			if rr.Code != c.status || !strings.Contains(rr.Body.String(), c.mensagem) {
				t.Fatalf("status %d, corpo sem %q", rr.Code, c.mensagem)
			}
			if stub.gravado != nil {
				t.Fatalf("gravou com dado inválido: %+v", stub.gravado)
			}
			if !strings.Contains(rr.Body.String(), `name="consulta" value="1" checked`) {
				t.Error("formulário perdeu os privilégios marcados")
			}
		})
	}
}

func TestAcessoPostExigeCSRF(t *testing.T) {
	app, stub := appAcessos(t)
	cookies := sessaoAuth(t, app, 1)
	req := httptest.NewRequest(http.MethodPost, "/acessos/novo", strings.NewReader(formAcessoValido().Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.AddCookie(cookies[0])
	rr := httptest.NewRecorder()
	app.routes().ServeHTTP(rr, req)
	if rr.Code == http.StatusSeeOther || stub.gravado != nil {
		t.Fatalf("POST sem token = %d, gravado %+v", rr.Code, stub.gravado)
	}
}

func TestAcessoExclusaoPedeConfirmacao(t *testing.T) {
	app, stub := appAcessos(t)
	cookies := sessaoAuth(t, app, 1)

	body, _ := getAuthed(t, app, cookies, "/acessos/9/excluir")
	if !strings.Contains(body, "Confirma a exclusão de") || !strings.Contains(body, `action="/acessos/9/excluir"`) {
		t.Error("sem confirmação de exclusão")
	}
	if stub.excluido != 0 {
		t.Fatal("GET excluiu o registro")
	}

	rr := postAcesso(t, app, cookies, "/acessos/9/excluir", url.Values{})
	if rr.Code != http.StatusSeeOther || rr.Header().Get("Location") != "/acessos" || stub.excluido != 9 {
		t.Fatalf("exclusão = %d %q, excluído %d", rr.Code, rr.Header().Get("Location"), stub.excluido)
	}
}
