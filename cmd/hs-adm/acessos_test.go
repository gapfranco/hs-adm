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
	filtros []store.FiltroAcesso
}

func (f *fakeAcessos) filtradas(filtro store.FiltroAcesso) []store.AcessoLinha {
	casa := func(valor int32, alvo *int32) bool { return alvo == nil || *alvo == valor }
	var linhas []store.AcessoLinha
	for _, l := range f.linhas {
		if casa(l.Grupo, filtro.Grupo) && casa(l.Empresa, filtro.Empresa) && casa(l.Filial, filtro.Filial) &&
			casa(l.Solucao, filtro.Solucao) && casa(l.Perfil, filtro.Perfil) {
			linhas = append(linhas, l)
		}
	}
	return linhas
}

func (f *fakeAcessos) ContarAcessos(_ context.Context, filtro store.FiltroAcesso) (int64, error) {
	return int64(len(f.filtradas(filtro))), nil
}

func (f *fakeAcessos) ListarAcessos(_ context.Context, filtro store.FiltroAcesso, limite int, desloc int64) ([]store.AcessoLinha, error) {
	f.filtros = append(f.filtros, filtro)
	linhas := f.filtradas(filtro)
	fim := min(int(desloc)+limite, len(linhas))
	if int(desloc) >= fim {
		return nil, nil
	}
	return linhas[desloc:fim], nil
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

func TestGridDeAcessosPagina6PorPagina(t *testing.T) {
	app, cookies := acessosApp(t, novoFakeAcessos(7))

	body, _ := getAuthed(t, app, cookies, "/acessos")
	if n := strings.Count(body, `href="/acessos/`) - 1; n != 6*2 {
		t.Fatalf("links de ação na página 1 = %d, esperado 12", n)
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
	if !strings.Contains(body, "Contas a pagar 6<") || strings.Contains(body, "Contas a pagar 7") {
		t.Error("página 1 deve terminar no 6º registro")
	}

	body, _ = getAuthed(t, app, cookies, "/acessos?pagina=2")
	if !strings.Contains(body, "Contas a pagar 7<") || strings.Contains(body, "Contas a pagar 6<") ||
		!strings.Contains(body, `href="?pagina=1"`) || strings.Contains(body, `href="?pagina=3"`) {
		t.Error("página 2 deveria ter só o 7º registro e link para a primeira")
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

func linhaAcesso(id int64, grupo, empresa, filial, solucao, perfil int32) store.AcessoLinha {
	return store.AcessoLinha{
		Acesso:        store.Acesso{ID: id, Grupo: grupo, Empresa: empresa, Filial: filial, Solucao: solucao, Perfil: perfil, Aplicacao: "FIN001", Usuario: 100},
		AplicacaoDesc: fmt.Sprintf("Registro %d", id),
	}
}

func fakeComFiltros() *fakeAcessos {
	f := novoFakeAcessos(0)
	f.opcoes.Solucoes = append(f.opcoes.Solucoes, store.OpcaoSolucao{ID: 2, Descricao: "Estoque"})
	f.opcoes.Perfis = append(f.opcoes.Perfis, store.OpcaoPerfil{ID: 6, Solucao: 2, Descricao: "Depósito"})
	f.opcoes.Filiais = append(f.opcoes.Filiais, store.OpcaoFilial{Grupo: 2, Empresa: 10, Codigo: 1, Descricao: "Filial 1"})
	f.linhas = []store.AcessoLinha{
		linhaAcesso(1, 1, 10, 0, 1, 5),
		linhaAcesso(2, 2, 10, 0, 1, 5),
		linhaAcesso(3, 2, 10, 0, 2, 6),
		linhaAcesso(4, 2, 10, 1, 2, 6),
	}
	return f
}

func registrosNoGrid(body string) []string {
	var ids []string
	for i := 1; i <= 9; i++ {
		if strings.Contains(body, fmt.Sprintf("Registro %d<", i)) {
			ids = append(ids, fmt.Sprint(i))
		}
	}
	return ids
}

func TestGridDeAcessosTemLinhaDeFiltrosAcimaDoCabecalho(t *testing.T) {
	app, cookies := acessosApp(t, fakeComFiltros())
	body, _ := getAuthed(t, app, cookies, "/acessos")

	formulario, cabecalho := strings.Index(body, `<form method="get" action="/acessos"`), strings.Index(body, "<thead>")
	if formulario < 0 || cabecalho < 0 || formulario > cabecalho {
		t.Fatalf("o formulário de filtros deve vir antes do cabeçalho do grid (%d, %d)", formulario, cabecalho)
	}
	for _, trecho := range []string{
		`data-cascata`, `id="filtro-grupo"`, `name="grupo"`, `id="filtro-empresa"`, `name="empresa" data-depende="filtro-grupo"`,
		`id="filtro-filial"`, `name="filial" data-depende="filtro-grupo filtro-empresa"`, `id="filtro-solucao"`, `name="solucao"`,
		`id="filtro-perfil"`, `name="perfil" data-depende="filtro-solucao"`, `<option value="">Todos</option>`,
		`<option value="2">2 · Grupo Dois</option>`, `<option value="2">2 · Estoque</option>`, `<option value="6" data-pai="2">6 · Depósito</option>`,
		`<option value="10" data-pai="2">10 · Outra</option>`, `<option value="0" data-pai="2:10">0 · Matriz 2</option>`,
		`>Filtrar</button>`, `href="/acessos?filtrar=1">Limpar</a>`, `<input type="hidden" name="filtrar" value="1">`, `/static/js/acessos.js`,
	} {
		if !strings.Contains(body, trecho) {
			t.Errorf("filtros sem %q", trecho)
		}
	}
	if strings.Contains(body, "csrf_token") && strings.Contains(body[formulario:cabecalho], "csrf_token") {
		t.Error("o filtro é GET e não leva token CSRF")
	}
	if strings.Contains(body[formulario:cabecalho], " selected") {
		t.Error("sem filtro nenhuma opção vem selecionada")
	}
	if ids := registrosNoGrid(body); len(ids) != 4 {
		t.Errorf("sem filtro o grid mostra todos: %v", ids)
	}
}

func TestFiltroDeAcessosIsoladoECombinado(t *testing.T) {
	casos := []struct {
		query    string
		esperado []string
		marcadas []string
	}{
		{"grupo=2", []string{"2", "3", "4"}, []string{`<option value="2" selected>`}},
		{"solucao=2", []string{"3", "4"}, []string{`<option value="2" selected>2 · Estoque`}},
		{"grupo=2&empresa=10&filial=1", []string{"4"}, []string{`<option value="10" data-pai="2" selected>`, `<option value="1" data-pai="2:10" selected>`}},
		{"grupo=2&solucao=2&perfil=6", []string{"3", "4"}, []string{`<option value="6" data-pai="2" selected>`}},
		{"grupo=1&solucao=2", nil, nil},
	}
	for _, c := range casos {
		t.Run(c.query, func(t *testing.T) {
			f := fakeComFiltros()
			app, cookies := acessosApp(t, f)
			body, _ := getAuthed(t, app, cookies, "/acessos?"+c.query)
			if ids := registrosNoGrid(body); strings.Join(ids, ",") != strings.Join(c.esperado, ",") {
				t.Errorf("registros = %v, esperado %v", ids, c.esperado)
			}
			for _, m := range c.marcadas {
				if !strings.Contains(body, m) {
					t.Errorf("seleção sem %q", m)
				}
			}
			if c.esperado == nil && !strings.Contains(body, "Nenhum acesso encontrado para o filtro.") {
				t.Error("filtro sem resultado deve avisar")
			}
		})
	}
}

func TestFiltroDeAcessosIgnoraValoresInvalidos(t *testing.T) {
	for _, query := range []string{
		"grupo=abc&empresa=-1&filial=&solucao=%20&perfil=9999999999999",
		"empresa=10&filial=0&perfil=6",
		"grupo=-3&solucao=x",
	} {
		t.Run(query, func(t *testing.T) {
			f := fakeComFiltros()
			app, cookies := acessosApp(t, f)
			body, _ := getAuthed(t, app, cookies, "/acessos?"+query)
			if len(registrosNoGrid(body)) != 4 || strings.Contains(body, "Nenhum acesso encontrado") {
				t.Errorf("valores inválidos devem ser ignorados: %v", registrosNoGrid(body))
			}
			if got := f.filtros[len(f.filtros)-1]; got != (store.FiltroAcesso{}) {
				t.Errorf("filtro enviado ao store = %+v, esperado vazio", got)
			}
			if strings.Contains(body, " selected") {
				t.Error("nada deve vir selecionado")
			}
		})
	}
}

func TestFiltroDeAcessosVemDaSessaoNaPaginacao(t *testing.T) {
	f := novoFakeAcessos(0)
	for i := int64(1); i <= 40; i++ {
		f.linhas = append(f.linhas, linhaAcesso(i, int32(1+i%2), 10, 0, 1, 5))
	}
	app, cookies := acessosApp(t, f)

	body, _ := getAuthed(t, app, cookies, "/acessos?grupo=1&empresa=10&perfil=5&solucao=1&pagina=1")
	if !strings.Contains(body, `href="?pagina=2"`) {
		t.Errorf("link da próxima página sem a página")
	}
	if n := strings.Count(body, `href="/acessos/`) - 1; n != 6*2 || !strings.Contains(body, `aria-disabled="true">Anterior<`) {
		t.Errorf("página 1 filtrada: links de ação = %d", n)
	}

	body, _ = getAuthed(t, app, cookies, "/acessos?pagina=2")
	if !strings.Contains(body, `href="?pagina=1"`) || !strings.Contains(body, `href="?pagina=3"`) || strings.Contains(body, "lixo") {
		t.Error("os links da paginação levam só a página e o filtro vem da sessão")
	}
	if n := strings.Count(body, `href="/acessos/`) - 1; n != 6*2 {
		t.Errorf("página 2 do grupo 1 (20 registros) deveria ter 6 linhas, links = %d", n)
	}
	body, _ = getAuthed(t, app, cookies, "/acessos?pagina=4")
	if n := strings.Count(body, `href="/acessos/`) - 1; n != 2*2 || strings.Contains(body, `pagina=5`) ||
		!strings.Contains(body, `aria-disabled="true">Próxima<`) {
		t.Errorf("última página do grupo 1 deveria ter 2 linhas e nenhum link para a próxima, links = %d", n)
	}
	if !strings.Contains(body, `<option value="1" selected>`) {
		t.Error("o filtro continua selecionado na página 2")
	}
}

func TestGridDeAcessosMantemAOrdemDoStoreEntrePaginasComFiltro(t *testing.T) {
	f := novoFakeAcessos(0)
	f.opcoes.Grupos = []store.OpcaoGrupo{{ID: 1, Descricao: "Grupo Um"}, {ID: 2, Descricao: "Grupo Dois"}}
	for i := int64(1); i <= 20; i++ {
		l := linhaAcesso(i, 2, 10, 0, 1, 5)
		l.Acesso.Aplicacao = fmt.Sprintf("APP%02d", 21-i)
		l.AplicacaoDesc = fmt.Sprintf("Registro %02d", 21-i)
		f.linhas = append(f.linhas, l)
	}
	f.linhas = append(f.linhas, linhaAcesso(99, 1, 10, 0, 1, 5))
	app, cookies := acessosApp(t, f)

	ordem := func(body string) []string {
		var out []string
		for _, parte := range strings.Split(body, "Registro ")[1:] {
			out = append(out, parte[:2])
		}
		return out
	}
	var todas []string
	for pagina := 1; pagina <= 4; pagina++ {
		body, _ := getAuthed(t, app, cookies, fmt.Sprintf("/acessos?grupo=2&pagina=%d", pagina))
		todas = append(todas, ordem(body)...)
	}
	if len(todas) != 20 {
		t.Fatalf("registros nas 4 páginas = %d, esperado 20", len(todas))
	}
	for i, got := range todas {
		if esperado := fmt.Sprintf("%02d", 20-i); got != esperado {
			t.Fatalf("posição %d = %s, esperado %s; cada página deve continuar a anterior: %v", i, got, esperado, todas)
		}
	}
}

func TestJanelaDePaginas(t *testing.T) {
	// Cada item: número, "[n]" para a atual, "…" para o salto.
	texto := func(itens []itemPagina) string {
		var partes []string
		for _, i := range itens {
			switch {
			case i.Numero == 0:
				partes = append(partes, "…")
			case i.Atual:
				partes = append(partes, fmt.Sprintf("[%d]", i.Numero))
			default:
				partes = append(partes, fmt.Sprint(i.Numero))
			}
		}
		return strings.Join(partes, " ")
	}
	casos := []struct {
		atual, total int
		esperado     string
	}{
		{1, 0, ""},
		{1, 1, "[1]"},
		{1, 5, "[1] 2 3 4 5"},
		{3, 5, "1 2 [3] 4 5"},
		{5, 5, "1 2 3 4 [5]"},
		{1, 7, "[1] 2 3 4 5 6 7"},
		{4, 7, "1 2 3 [4] 5 6 7"},
		{7, 7, "1 2 3 4 5 6 [7]"},
		{1, 10, "[1] 2 3 … 10"},
		{3, 10, "1 2 [3] 4 5 … 10"},
		{4, 10, "1 2 3 [4] 5 6 … 10"},
		{5, 10, "1 2 3 4 [5] 6 7 … 10"},
		{6, 10, "1 … 4 5 [6] 7 8 9 10"},
		{8, 10, "1 … 6 7 [8] 9 10"},
		{10, 10, "1 … 8 9 [10]"},
		{1, 20, "[1] 2 3 … 20"},
		{2, 20, "1 [2] 3 4 … 20"},
		{6, 20, "1 … 4 5 [6] 7 8 … 20"},
		{10, 20, "1 … 8 9 [10] 11 12 … 20"},
		{17, 20, "1 … 15 16 [17] 18 19 20"},
		{19, 20, "1 … 17 18 [19] 20"},
		{20, 20, "1 … 18 19 [20]"},
		{0, 20, "[1] 2 3 … 20"},
		{99, 20, "1 … 18 19 [20]"},
	}
	for _, c := range casos {
		if got := texto(janelaPaginas(c.atual, c.total)); got != c.esperado {
			t.Errorf("janelaPaginas(%d, %d) = %q, esperado %q", c.atual, c.total, got, c.esperado)
		}
	}
}

func TestPaginacaoDeAcessosNormalizaAPaginaEMontaOsLinks(t *testing.T) {
	filtro := url.Values{"grupo": {"2"}}
	casos := []struct {
		nome               string
		pedida, registros  int64
		pagina, paginas    int
		primeira, anterior string
		proxima, ultima    string
		visivel            bool
	}{
		{"sem registros", 1, 0, 1, 0, "", "", "", "", false},
		{"uma página", 1, 6, 1, 1, "", "", "", "", false},
		{"duas páginas", 1, 7, 1, 2, "", "", "?grupo=2&pagina=2", "?grupo=2&pagina=2", true},
		{"no meio", 3, 30, 3, 5, "?grupo=2&pagina=1", "?grupo=2&pagina=2", "?grupo=2&pagina=4", "?grupo=2&pagina=5", true},
		{"última", 5, 30, 5, 5, "?grupo=2&pagina=1", "?grupo=2&pagina=4", "", "", true},
		{"abaixo de 1", -3, 30, 1, 5, "", "", "?grupo=2&pagina=2", "?grupo=2&pagina=5", true},
		{"acima do total", 99, 30, 5, 5, "?grupo=2&pagina=1", "?grupo=2&pagina=4", "", "", true},
	}
	for _, c := range casos {
		p := montarPaginacaoAcessos(c.pedida, c.registros, filtro)
		if p.Pagina != c.pagina || p.Paginas != c.paginas || p.Registros != c.registros || p.Visivel() != c.visivel ||
			p.Primeira != c.primeira || p.Anterior != c.anterior || p.Proxima != c.proxima || p.Ultima != c.ultima {
			t.Errorf("%s: %+v", c.nome, p)
		}
	}
	if p := montarPaginacaoAcessos(1, 12, nil); p.Proxima != "?pagina=2" {
		t.Errorf("sem filtro o link deve ser só a página: %q", p.Proxima)
	}
}

func fakeComRegistros(n int) *fakeAcessos {
	f := novoFakeAcessos(0)
	for i := int64(1); i <= int64(n); i++ {
		f.linhas = append(f.linhas, linhaAcesso(i, 1, 10, 0, 1, 5))
	}
	return f
}

func TestControleDePaginacaoDeAcessos(t *testing.T) {
	app, cookies := acessosApp(t, fakeComRegistros(120))

	body, _ := getAuthed(t, app, cookies, "/acessos?pagina=10")
	for _, trecho := range []string{
		`<nav aria-label="Paginação"`, `Página 10 de 20`, `120 registros`,
		`aria-current="page">10</span>`,
		`href="?pagina=1" aria-label="Ir para a primeira página">Primeira</a>`,
		`href="?pagina=9" aria-label="Ir para a página anterior">Anterior</a>`,
		`href="?pagina=11" aria-label="Ir para a próxima página">Próxima</a>`,
		`href="?pagina=20" aria-label="Ir para a última página">Última</a>`,
		`href="?pagina=8" aria-label="Ir para a página 8">8</a>`, `href="?pagina=12" aria-label="Ir para a página 12">12</a>`,
	} {
		if !strings.Contains(body, trecho) {
			t.Errorf("controle sem %q", trecho)
		}
	}
	if strings.Count(body, "…") != 2 || strings.Contains(body, `aria-label="Ir para a página 7"`) ||
		strings.Contains(body, `aria-disabled`) || strings.Count(body, `aria-current="page"`) != 1 {
		t.Error("janela 1 … 8 9 [10] 11 12 … 20 com dois saltos, uma página atual e nenhum botão desabilitado")
	}

	body, _ = getAuthed(t, app, cookies, "/acessos")
	if strings.Count(body, `aria-disabled="true"`) != 2 || !strings.Contains(body, `aria-disabled="true">Primeira<`) ||
		!strings.Contains(body, `aria-disabled="true">Anterior<`) || !strings.Contains(body, `Página 1 de 20`) {
		t.Error("na primeira página, Primeira e Anterior ficam desabilitados")
	}
	body, _ = getAuthed(t, app, cookies, "/acessos?pagina=20")
	if !strings.Contains(body, `aria-disabled="true">Próxima<`) || !strings.Contains(body, `aria-disabled="true">Última<`) ||
		strings.Count(body, `aria-disabled="true"`) != 2 {
		t.Error("na última página, Próxima e Última ficam desabilitados")
	}
}

func TestControleDePaginacaoDeAcessosEscondeComUmaPaginaEOutrasTelasNaoMudam(t *testing.T) {
	app, cookies := acessosApp(t, fakeComRegistros(6))
	body, _ := getAuthed(t, app, cookies, "/acessos")
	if strings.Contains(body, `aria-label="Paginação"`) || strings.Contains(body, "Página 1 de") {
		t.Error("com uma página só o controle não aparece")
	}
	app, cookies = acessosApp(t, fakeComRegistros(0))
	body, _ = getAuthed(t, app, cookies, "/acessos")
	if strings.Contains(body, `aria-label="Paginação"`) || !strings.Contains(body, "Nenhum acesso cadastrado.") {
		t.Error("sem registros não há controle, só a mensagem")
	}
}

func TestPaginaForaDoIntervaloEmAcessosEhNormalizada(t *testing.T) {
	app, cookies := acessosApp(t, fakeComRegistros(20))
	for caminho, pagina := range map[string]string{
		"/acessos?pagina=0": "Página 1 de 4", "/acessos?pagina=-5": "Página 1 de 4",
		"/acessos?pagina=abc": "Página 1 de 4", "/acessos?pagina=99": "Página 4 de 4",
		"/acessos?pagina=99999999999": "Página 1 de 4",
	} {
		body, _ := getAuthed(t, app, cookies, caminho)
		if !strings.Contains(body, pagina) || !strings.Contains(body, "Registro ") {
			t.Errorf("%s deveria mostrar %q com registros", caminho, pagina)
		}
	}
}

func TestControleDePaginacaoDeAcessosContaSoOFiltrado(t *testing.T) {
	f := novoFakeAcessos(0)
	for i := int64(1); i <= 60; i++ {
		f.linhas = append(f.linhas, linhaAcesso(i, int32(1+i%3), 10, 0, 1, 5))
	}
	app, cookies := acessosApp(t, f)
	body, _ := getAuthed(t, app, cookies, "/acessos?grupo=1&empresa=10&pagina=2")
	for _, trecho := range []string{
		`Página 2 de 4`, `20 registros`,
		`href="?pagina=1" aria-label="Ir para a primeira página"`,
		`href="?pagina=4" aria-label="Ir para a última página"`,
		`href="?pagina=3" aria-label="Ir para a página 3"`,
	} {
		if !strings.Contains(body, trecho) {
			t.Errorf("filtro e contagem sem %q", trecho)
		}
	}
}

func TestControleDePaginacaoEhResponsivo(t *testing.T) {
	app, cookies := acessosApp(t, fakeComRegistros(120))
	body, _ := getAuthed(t, app, cookies, "/acessos?pagina=10")
	// Só Anterior e Próxima aparecem no mobile; Primeira, Última, os 7 números
	// e os 2 saltos ficam escondidos abaixo de sm.
	if n := strings.Count(body, `<li class="hidden sm:block">`); n != 9 || strings.Count(body, `<li class="hidden px-1`) != 2 {
		t.Errorf("itens ocultos no mobile = %d, esperado 9 mais 2 saltos", n)
	}
}

func fakeParaSessao() *fakeAcessos {
	f := novoFakeAcessos(0)
	for i := int64(1); i <= 40; i++ {
		f.linhas = append(f.linhas, linhaAcesso(i, int32(1+i%2), 10, 0, 1, 5))
	}
	return f
}

func filtroEnviadoAoStore(f *fakeAcessos) store.FiltroAcesso { return f.filtros[len(f.filtros)-1] }

func TestFiltroDeAcessosPersisteNaSessaoEntrePaginasEVisitas(t *testing.T) {
	f := fakeParaSessao()
	app, cookies := acessosApp(t, f)

	body, _ := getAuthed(t, app, cookies, "/acessos?filtrar=1&grupo=1&empresa=10&filial=&solucao=1&perfil=5")
	if !strings.Contains(body, "20 registros") || !strings.Contains(body, `<option value="1" selected>`) {
		t.Fatal("o envio do formulário filtra e preenche os selects")
	}
	for _, caminho := range []string{"/acessos", "/acessos?pagina=2", "/acessos?pagina=99", "/acessos?pagina=abc"} {
		body, _ = getAuthed(t, app, cookies, caminho)
		g := filtroEnviadoAoStore(f)
		if g.Grupo == nil || *g.Grupo != 1 || g.Empresa == nil || *g.Empresa != 10 || g.Solucao == nil || g.Perfil == nil || g.Filial != nil {
			t.Errorf("%s: filtro enviado ao store = %+v", caminho, g)
		}
		if !strings.Contains(body, "20 registros") || !strings.Contains(body, `<option value="10" data-pai="1" selected>`) ||
			!strings.Contains(body, `<option value="5" data-pai="1" selected>`) {
			t.Errorf("%s: o filtro da sessão deve filtrar e preencher o formulário", caminho)
		}
	}
	body, _ = getAuthed(t, app, cookies, "/acessos?pagina=99")
	if !strings.Contains(body, "Página 4 de 4") {
		t.Error("página fora do intervalo é normalizada depois de aplicar o filtro da sessão")
	}
	body, _ = getAuthed(t, app, cookies, "/acessos/novo")
	if strings.Contains(body, "20 registros") {
		t.Error("o formulário de inclusão não usa o filtro")
	}
	if body, _ = getAuthed(t, app, cookies, "/acessos"); !strings.Contains(body, "20 registros") {
		t.Error("o filtro continua na sessão depois de visitar outras telas")
	}
}

func TestFiltroDeAcessosNaSessaoEhSubstituidoEPorUsuario(t *testing.T) {
	f := fakeParaSessao()
	app, cookies := acessosApp(t, f)
	getAuthed(t, app, cookies, "/acessos?filtrar=1&grupo=1")

	body, _ := getAuthed(t, app, cookies, "/acessos?filtrar=1&grupo=2")
	if g := filtroEnviadoAoStore(f); g.Grupo == nil || *g.Grupo != 2 || !strings.Contains(body, "20 registros") {
		t.Errorf("um novo envio substitui o filtro: %+v", g)
	}
	getAuthed(t, app, cookies, "/acessos")
	if g := filtroEnviadoAoStore(f); g.Grupo == nil || *g.Grupo != 2 {
		t.Errorf("o filtro novo é o que fica: %+v", g)
	}
	getAuthed(t, app, cookies, "/acessos?filtrar=1&solucao=1&perfil=5")
	if g := filtroEnviadoAoStore(f); g.Grupo != nil || g.Solucao == nil {
		t.Errorf("o novo filtro não herda campos do anterior: %+v", g)
	}
	getAuthed(t, app, cookies, "/acessos?grupo=1&pagina=2")
	if g := filtroEnviadoAoStore(f); g.Grupo == nil || *g.Grupo != 1 || g.Solucao != nil {
		t.Errorf("parâmetros de filtro na query (links antigos) também substituem: %+v", g)
	}

	outra := sessaoAuth(t, app, 8)
	if body, _ = getAuthed(t, app, outra, "/acessos"); !strings.Contains(body, "40 registros") {
		t.Error("o filtro é de cada sessão: outro usuário vê tudo")
	}
}

func TestFiltroDeAcessosEhLimpoPeloFormularioVazioEPeloBotao(t *testing.T) {
	for nome, limpar := range map[string]string{
		"formulário com tudo em Todos": "/acessos?filtrar=1&grupo=&empresa=&filial=&solucao=&perfil=",
		"botão Limpar":                 "/acessos?filtrar=1",
		"valores inválidos":            "/acessos?filtrar=1&grupo=abc&solucao=-1",
	} {
		t.Run(nome, func(t *testing.T) {
			f := fakeParaSessao()
			app, cookies := acessosApp(t, f)
			getAuthed(t, app, cookies, "/acessos?filtrar=1&grupo=1")
			body, _ := getAuthed(t, app, cookies, limpar)
			if !strings.Contains(body, "40 registros") || strings.Contains(body, " selected") {
				t.Error("o envio vazio mostra tudo e sem seleção")
			}
			body, _ = getAuthed(t, app, cookies, "/acessos?pagina=2")
			if g := filtroEnviadoAoStore(f); g != (store.FiltroAcesso{}) || !strings.Contains(body, "40 registros") {
				t.Errorf("o filtro foi apagado da sessão, mas o store recebeu %+v", g)
			}
		})
	}
}

func TestFiltroDeAcessosSobreviveASalvarEExcluir(t *testing.T) {
	f := fakeParaSessao()
	app, cookies := acessosApp(t, f)
	getAuthed(t, app, cookies, "/acessos?filtrar=1&grupo=1")

	rr := postAcesso(t, app, cookies, "/acessos/novo", formularioValido())
	if rr.Code != http.StatusSeeOther || rr.Header().Get("Location") != "/acessos" {
		t.Fatalf("salvar = %d %s", rr.Code, rr.Header().Get("Location"))
	}
	body, _ := getAuthed(t, app, cookies, "/acessos")
	if g := filtroEnviadoAoStore(f); g.Grupo == nil || *g.Grupo != 1 || !strings.Contains(body, `<option value="1" selected>`) {
		t.Errorf("depois de salvar o filtro continua: %+v", g)
	}
	rr = postAcesso(t, app, cookies, "/acessos/1/excluir", url.Values{})
	if rr.Code != http.StatusSeeOther || rr.Header().Get("Location") != "/acessos" {
		t.Fatalf("excluir = %d %s", rr.Code, rr.Header().Get("Location"))
	}
	getAuthed(t, app, cookies, "/acessos")
	if g := filtroEnviadoAoStore(f); g.Grupo == nil || *g.Grupo != 1 {
		t.Errorf("depois de excluir o filtro continua: %+v", g)
	}
}

func TestFiltroDeAcessosNaSessaoIgnoraNivelSemPai(t *testing.T) {
	f := fakeParaSessao()
	app, cookies := acessosApp(t, f)
	getAuthed(t, app, cookies, "/acessos?filtrar=1&empresa=10&filial=0&perfil=5")
	getAuthed(t, app, cookies, "/acessos")
	if g := filtroEnviadoAoStore(f); g != (store.FiltroAcesso{}) {
		t.Errorf("filho sem pai é ignorado também na sessão: %+v", g)
	}
}
