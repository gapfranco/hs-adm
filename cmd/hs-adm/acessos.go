package main

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"unicode/utf8"

	"hs-adm/internal/store"

	"github.com/jackc/pgx/v5"
)

const acessosPorPagina = 6

type repositorioAcessos interface {
	ListarAcessos(context.Context, store.FiltroAcesso, int, int64) ([]store.AcessoLinha, error)
	ContarAcessos(context.Context, store.FiltroAcesso) (int64, error)
	BuscarAcesso(context.Context, int64) (store.Acesso, error)
	OpcoesAcesso(context.Context) (store.OpcoesAcesso, error)
	ValidarAcesso(context.Context, store.Acesso) (store.ReferenciasAcesso, error)
	ExisteAcesso(context.Context, store.Acesso) (bool, error)
	IncluirAcesso(context.Context, store.Acesso) (int64, error)
	AlterarAcesso(context.Context, store.Acesso) error
	ExcluirAcesso(context.Context, int64) error
}

// opcaoAcesso é uma entrada de listbox. Pai guarda as chaves do nível anterior
// da cascata separadas por ":"; o acessos.js usa esse valor para filtrar.
type opcaoAcesso struct {
	Valor   string
	Rotulo  string
	Pai     string
	Marcada bool
}

type campoAcesso struct {
	ID      string
	Nome    string
	Rotulo  string
	Depende string
	Opcoes  []opcaoAcesso
}

type acessoFormView struct {
	Acesso  store.Acesso
	Grupo   campoAcesso
	Empresa campoAcesso
	Filial  campoAcesso
	Solucao campoAcesso
	Perfil  campoAcesso
	Aplic   campoAcesso
	Usuario campoAcesso
	Voltar  string
}

// filtroAcessosView são os cinco listboxes da linha de filtros do grid.
type filtroAcessosView struct {
	Grupo   campoAcesso
	Empresa campoAcesso
	Filial  campoAcesso
	Solucao campoAcesso
	Perfil  campoAcesso
	Ativo   bool
}

func (app *application) listarAcessos(w http.ResponseWriter, r *http.Request) {
	filtro, escolha, consulta := app.filtroDeAcessos(r)
	opcoes, err := app.acessos.OpcoesAcesso(r.Context())
	if err != nil {
		app.serverError(w, r, err)
		return
	}
	total, err := app.acessos.ContarAcessos(r.Context(), filtro)
	if err != nil {
		app.serverError(w, r, err)
		return
	}
	paginacao := montarPaginacaoAcessos(paginaCadastro(r, "pagina"), total, nil)
	acessos, err := app.acessos.ListarAcessos(r.Context(), filtro, acessosPorPagina, int64(paginacao.Pagina-1)*acessosPorPagina)
	if err != nil {
		app.serverError(w, r, err)
		return
	}
	data := app.newTemplateData(r)
	data.Data = struct {
		Acessos   []store.AcessoLinha
		Paginacao paginacaoAcessos
		Filtro    filtroAcessosView
	}{acessos, paginacao, montarFiltroAcessos(escolha, opcoes, len(consulta) > 0)}
	app.render(w, r, http.StatusOK, "acessos.html", data)
}

const chaveSessaoFiltroAcessos = "acessos_filtro"

var parametrosFiltroAcessos = []string{"grupo", "empresa", "filial", "solucao", "perfil"}

// filtroDeAcessos decide de onde vem o filtro do grid. Uma query com o campo
// "filtrar" (enviado pelo formulário, mesmo com tudo em "Todos", e pelo botão
// Limpar) ou com algum dos cinco parâmetros substitui o filtro guardado na
// sessão; qualquer outra (paginação, menu, retorno depois de salvar ou
// excluir) usa o que a sessão guarda. O filtro vai para a sessão já
// normalizado, e um filtro vazio apaga a chave.
func (app *application) filtroDeAcessos(r *http.Request) (store.FiltroAcesso, escolhaAcesso, url.Values) {
	query := r.URL.Query()
	substitui := query.Has("filtrar")
	for _, nome := range parametrosFiltroAcessos {
		substitui = substitui || query.Has(nome)
	}
	if !substitui {
		query, _ = url.ParseQuery(app.sessionManager.GetString(r.Context(), chaveSessaoFiltroAcessos))
		return filtroDaQuery(query)
	}
	f, e, consulta := filtroDaQuery(query)
	if len(consulta) == 0 {
		app.sessionManager.Remove(r.Context(), chaveSessaoFiltroAcessos)
	} else {
		app.sessionManager.Put(r.Context(), chaveSessaoFiltroAcessos, consulta.Encode())
	}
	return f, e, consulta
}

// filtroDaQuery lê grupo, empresa, filial, solucao e perfil da query. Valor
// ausente, não numérico ou negativo é ignorado, e um nível sem o nível de que
// depende (empresa sem grupo, filial sem grupo e empresa, perfil sem solução)
// também: a seleção mostrada na tela é sempre a que filtra. Devolve o filtro
// normalizado como query, que é o que fica na sessão.
func filtroDaQuery(query url.Values) (store.FiltroAcesso, escolhaAcesso, url.Values) {
	consulta := url.Values{}
	leitura := func(nome string) *int32 {
		v, err := strconv.ParseInt(strings.TrimSpace(query.Get(nome)), 10, 32)
		if err != nil || v < 0 {
			return nil
		}
		n := int32(v)
		consulta.Set(nome, strconv.FormatInt(v, 10))
		return &n
	}
	var f store.FiltroAcesso
	f.Grupo = leitura("grupo")
	if f.Grupo != nil {
		f.Empresa = leitura("empresa")
	}
	if f.Empresa != nil {
		f.Filial = leitura("filial")
	}
	f.Solucao = leitura("solucao")
	if f.Solucao != nil {
		f.Perfil = leitura("perfil")
	}
	e := escolhaAcesso{Grupo: consulta.Get("grupo"), Empresa: consulta.Get("empresa"), Filial: consulta.Get("filial"),
		Solucao: consulta.Get("solucao"), Perfil: consulta.Get("perfil")}
	return f, e, consulta
}

// itemPagina é um botão numerado do controle, ou um salto ("…") quando Numero é 0.
type itemPagina struct {
	Numero int
	Atual  bool
	Link   string
}

// paginacaoAcessos alimenta o controle completo de /acessos. Os links vazios
// são botões desabilitados.
type paginacaoAcessos struct {
	Pagina    int
	Paginas   int
	Registros int64
	Itens     []itemPagina
	Primeira  string
	Anterior  string
	Proxima   string
	Ultima    string
}

// Visivel é falso com uma página só (ou nenhuma): não há para onde navegar.
func (p paginacaoAcessos) Visivel() bool { return p.Paginas > 1 }

// janelaPaginas devolve os números a mostrar: a primeira e a última página e
// duas de cada lado da atual. Um salto de uma única página mostra essa página
// em vez de "…"; saltos maiores viram um item com Numero 0. Até 7 páginas,
// mostra todas. Fora do intervalo, a atual é ajustada para 1..total.
func janelaPaginas(atual, total int) []itemPagina {
	if total < 1 {
		return nil
	}
	atual = min(max(atual, 1), total)
	var itens []itemPagina
	anterior := 0
	for n := 1; n <= total; n++ {
		if total > 7 && n != 1 && n != total && (n < atual-2 || n > atual+2) {
			continue
		}
		switch n - anterior {
		case 1:
		case 2:
			itens = append(itens, itemPagina{Numero: n - 1, Atual: n-1 == atual})
		default:
			itens = append(itens, itemPagina{})
		}
		itens = append(itens, itemPagina{Numero: n, Atual: n == atual})
		anterior = n
	}
	return itens
}

// montarPaginacaoAcessos normaliza a página pedida para 1..total de páginas e
// monta os links, que levam o filtro e a página.
func montarPaginacaoAcessos(pedida int64, registros int64, filtro url.Values) paginacaoAcessos {
	paginas := int((registros + acessosPorPagina - 1) / acessosPorPagina)
	pagina := int(min(max(pedida, 1), int64(max(paginas, 1))))
	p := paginacaoAcessos{Pagina: pagina, Paginas: paginas, Registros: registros}
	link := func(n int) string {
		if len(filtro) == 0 {
			return "?pagina=" + strconv.Itoa(n)
		}
		return "?" + filtro.Encode() + "&pagina=" + strconv.Itoa(n)
	}
	p.Itens = janelaPaginas(pagina, paginas)
	for i := range p.Itens {
		if n := p.Itens[i].Numero; n > 0 && n != pagina {
			p.Itens[i].Link = link(n)
		}
	}
	if pagina > 1 {
		p.Primeira, p.Anterior = link(1), link(pagina-1)
	}
	if pagina < paginas {
		p.Proxima, p.Ultima = link(pagina+1), link(paginas)
	}
	return p
}

// montarFiltroAcessos reaproveita as opções do formulário com ids próprios e
// sem os níveis que o filtro não usa.
func montarFiltroAcessos(e escolhaAcesso, o store.OpcoesAcesso, ativo bool) filtroAcessosView {
	f := montarFormAcesso(store.Acesso{}, e, o)
	campo := func(c campoAcesso, rotulo string, depende ...string) campoAcesso {
		c.ID, c.Rotulo, c.Depende = "filtro-"+c.Nome, rotulo, ""
		for _, d := range depende {
			if c.Depende != "" {
				c.Depende += " "
			}
			c.Depende += "filtro-" + d
		}
		return c
	}
	return filtroAcessosView{
		Grupo:   campo(f.Grupo, "Grupo"),
		Empresa: campo(f.Empresa, "Empresa", "grupo"),
		Filial:  campo(f.Filial, "Filial", "grupo", "empresa"),
		Solucao: campo(f.Solucao, "Solução"),
		Perfil:  campo(f.Perfil, "Perfil", "solucao"),
		Ativo:   ativo,
	}
}

func (app *application) formAcesso(w http.ResponseWriter, r *http.Request) {
	var acesso store.Acesso
	if r.PathValue("acesso") != "" {
		var err error
		if acesso, err = app.acessoDaRota(r); err != nil {
			app.erroCadastro(w, r, err)
			return
		}
	}
	status, mensagem := http.StatusOK, ""
	escolha := escolhaDoAcesso(acesso)
	if r.Method == http.MethodPost {
		if err := r.ParseForm(); err != nil {
			app.clientError(w, http.StatusBadRequest)
			return
		}
		var problema string
		acesso, problema = acessoDoFormulario(r, acesso.ID)
		escolha = escolhaDoPost(r)
		if problema == "" {
			status, mensagem = app.salvarAcesso(w, r, acesso)
			if status == 0 {
				return
			}
		} else {
			status, mensagem = http.StatusUnprocessableEntity, problema
		}
	}

	opcoes, err := app.acessos.OpcoesAcesso(r.Context())
	if err != nil {
		app.serverError(w, r, err)
		return
	}
	data := app.newTemplateData(r)
	data.FlashError, data.Data = mensagem, montarFormAcesso(acesso, escolha, opcoes)
	app.render(w, r, status, "acesso_form.html", data)
}

// salvarAcesso valida e grava. Devolve status 0 quando já respondeu com o
// redirecionamento ou com erro interno.
func (app *application) salvarAcesso(w http.ResponseWriter, r *http.Request, acesso store.Acesso) (int, string) {
	ref, err := app.acessos.ValidarAcesso(r.Context(), acesso)
	if err != nil {
		app.serverError(w, r, err)
		return 0, ""
	}
	if mensagem := mensagemReferenciasAcesso(ref); mensagem != "" {
		return http.StatusUnprocessableEntity, mensagem
	}
	duplicado, err := app.acessos.ExisteAcesso(r.Context(), acesso)
	if err != nil {
		app.serverError(w, r, err)
		return 0, ""
	}
	if duplicado {
		return http.StatusConflict, "Já existe um acesso com este grupo, empresa, filial, solução, perfil, aplicação e usuário."
	}
	if acesso.ID == 0 {
		_, err = app.acessos.IncluirAcesso(r.Context(), acesso)
	} else {
		err = app.acessos.AlterarAcesso(r.Context(), acesso)
	}
	if err == nil {
		app.redirecionarCadastro(w, r, "/acessos", "Acesso salvo.")
		return 0, ""
	}
	status, mensagem := erroAoSalvarCadastro(err)
	if mensagem == "" {
		app.erroCadastro(w, r, err)
		return 0, ""
	}
	return status, mensagem
}

func (app *application) excluirAcesso(w http.ResponseWriter, r *http.Request) {
	acesso, err := app.acessoDaRota(r)
	if err != nil {
		app.erroCadastro(w, r, err)
		return
	}
	view := exclusaoCadastroView{
		Titulo: "Excluir acesso",
		Nome:   fmt.Sprintf("Aplicação %s · grupo %d · usuário %d", acesso.Aplicacao, acesso.Grupo, acesso.Usuario),
		Acao:   fmt.Sprintf("/acessos/%d/excluir", acesso.ID),
		Voltar: "/acessos",
	}
	if r.Method == http.MethodPost {
		if err := app.acessos.ExcluirAcesso(r.Context(), acesso.ID); err != nil {
			app.erroCadastro(w, r, err)
			return
		}
		app.redirecionarCadastro(w, r, "/acessos", "Acesso excluído.")
		return
	}
	app.confirmarExclusaoCadastro(w, r, http.StatusOK, "", view)
}

func (app *application) acessoDaRota(r *http.Request) (store.Acesso, error) {
	id, err := strconv.ParseInt(r.PathValue("acesso"), 10, 64)
	if err != nil || id <= 0 {
		return store.Acesso{}, pgx.ErrNoRows
	}
	return app.acessos.BuscarAcesso(r.Context(), id)
}

// acessoDoFormulario lê o POST. Os selects chegam como texto; o retorno traz
// o valor lido mesmo quando há problema, para o formulário reabrir preenchido.
func acessoDoFormulario(r *http.Request, id int64) (store.Acesso, string) {
	a := store.Acesso{
		ID:        id,
		Aplicacao: strings.TrimSpace(r.PostForm.Get("aplicacao")),
		Super:     r.PostForm.Get("super") != "",
		Inclusao:  r.PostForm.Get("inclusao") != "",
		Alteracao: r.PostForm.Get("alteracao") != "",
		Consulta:  r.PostForm.Get("consulta") != "",
		Exclusao:  r.PostForm.Get("exclusao") != "",
	}
	campos := []struct {
		nome    string
		destino *int32
		rotulo  string
	}{
		{"grupo", &a.Grupo, "o grupo"},
		{"empresa", &a.Empresa, "a empresa"},
		{"filial", &a.Filial, "a filial"},
		{"solucao", &a.Solucao, "a solução"},
		{"perfil", &a.Perfil, "o perfil"},
		{"usuario", &a.Usuario, "o usuário"},
	}
	var problema string
	for _, c := range campos {
		v, err := strconv.ParseInt(strings.TrimSpace(r.PostForm.Get(c.nome)), 10, 32)
		if err != nil || v < 0 {
			if problema == "" {
				problema = "Selecione " + c.rotulo + "."
			}
			continue
		}
		*c.destino = int32(v)
	}
	if problema == "" {
		switch {
		case a.Aplicacao == "":
			problema = "Selecione a aplicação."
		case utf8.RuneCountInString(a.Aplicacao) > 100:
			problema = "O código da aplicação deve ter até 100 caracteres."
		}
	}
	return a, problema
}

func mensagemReferenciasAcesso(r store.ReferenciasAcesso) string {
	switch {
	case !r.Grupo:
		return "O grupo selecionado não existe."
	case !r.Empresa:
		return "A empresa selecionada não pertence ao grupo."
	case !r.Filial:
		return "A filial selecionada não pertence à empresa."
	case !r.Solucao:
		return "A solução selecionada não existe."
	case !r.Perfil:
		return "O perfil selecionado não pertence à solução."
	case !r.Aplicacao:
		return "A aplicação selecionada não pertence ao perfil."
	case !r.Usuario:
		return "O usuário selecionado não pertence ao grupo."
	}
	return ""
}

func rotuloCodigo(codigo, descricao string) string {
	if descricao == "" {
		return codigo
	}
	return codigo + " · " + descricao
}

// escolhaAcesso guarda o que está selecionado em cada listbox, como texto,
// para que um POST inválido reabra o formulário sem inventar seleções.
type escolhaAcesso struct {
	Grupo, Empresa, Filial, Solucao, Perfil, Aplicacao, Usuario string
}

func escolhaDoAcesso(a store.Acesso) escolhaAcesso {
	if a.ID == 0 {
		return escolhaAcesso{}
	}
	n := func(v int32) string { return strconv.FormatInt(int64(v), 10) }
	return escolhaAcesso{n(a.Grupo), n(a.Empresa), n(a.Filial), n(a.Solucao), n(a.Perfil), a.Aplicacao, n(a.Usuario)}
}

func escolhaDoPost(r *http.Request) escolhaAcesso {
	campo := func(nome string) string { return strings.TrimSpace(r.PostForm.Get(nome)) }
	return escolhaAcesso{campo("grupo"), campo("empresa"), campo("filial"), campo("solucao"), campo("perfil"),
		campo("aplicacao"), campo("usuario")}
}

func montarFormAcesso(a store.Acesso, e escolhaAcesso, o store.OpcoesAcesso) acessoFormView {
	n := func(v int32) string { return strconv.FormatInt(int64(v), 10) }

	v := acessoFormView{
		Acesso:  a,
		Voltar:  "/acessos",
		Grupo:   campoAcesso{ID: "acesso-grupo", Nome: "grupo", Rotulo: "Grupo"},
		Empresa: campoAcesso{ID: "acesso-empresa", Nome: "empresa", Rotulo: "Empresa do grupo", Depende: "acesso-grupo"},
		Filial:  campoAcesso{ID: "acesso-filial", Nome: "filial", Rotulo: "Filial da empresa", Depende: "acesso-grupo acesso-empresa"},
		Solucao: campoAcesso{ID: "acesso-solucao", Nome: "solucao", Rotulo: "Solução"},
		Perfil:  campoAcesso{ID: "acesso-perfil", Nome: "perfil", Rotulo: "Perfil da solução", Depende: "acesso-solucao"},
		Aplic:   campoAcesso{ID: "acesso-aplicacao", Nome: "aplicacao", Rotulo: "Aplicação do perfil", Depende: "acesso-perfil"},
		Usuario: campoAcesso{ID: "acesso-usuario", Nome: "usuario", Rotulo: "Usuário do grupo", Depende: "acesso-grupo"},
	}
	for _, g := range o.Grupos {
		v.Grupo.Opcoes = append(v.Grupo.Opcoes, opcaoAcesso{Valor: n(g.ID), Rotulo: rotuloCodigo(n(g.ID), g.Descricao),
			Marcada: n(g.ID) == e.Grupo})
	}
	for _, x := range o.Empresas {
		v.Empresa.Opcoes = append(v.Empresa.Opcoes, opcaoAcesso{Valor: n(x.Codigo), Rotulo: rotuloCodigo(n(x.Codigo), x.Descricao),
			Pai: n(x.Grupo), Marcada: n(x.Codigo) == e.Empresa && n(x.Grupo) == e.Grupo})
	}
	for _, f := range o.Filiais {
		v.Filial.Opcoes = append(v.Filial.Opcoes, opcaoAcesso{Valor: n(f.Codigo), Rotulo: rotuloCodigo(n(f.Codigo), f.Descricao),
			Pai: n(f.Grupo) + ":" + n(f.Empresa), Marcada: n(f.Codigo) == e.Filial && n(f.Grupo) == e.Grupo && n(f.Empresa) == e.Empresa})
	}
	for _, s := range o.Solucoes {
		v.Solucao.Opcoes = append(v.Solucao.Opcoes, opcaoAcesso{Valor: n(s.ID), Rotulo: rotuloCodigo(n(s.ID), s.Descricao),
			Marcada: n(s.ID) == e.Solucao})
	}
	for _, p := range o.Perfis {
		v.Perfil.Opcoes = append(v.Perfil.Opcoes, opcaoAcesso{Valor: n(p.ID), Rotulo: rotuloCodigo(n(p.ID), p.Descricao),
			Pai: n(p.Solucao), Marcada: n(p.ID) == e.Perfil && n(p.Solucao) == e.Solucao})
	}
	for _, ap := range o.Aplicacoes {
		v.Aplic.Opcoes = append(v.Aplic.Opcoes, opcaoAcesso{Valor: ap.Codigo, Rotulo: rotuloCodigo(ap.Codigo, ap.Descricao),
			Pai: n(ap.Perfil), Marcada: ap.Codigo == e.Aplicacao && n(ap.Perfil) == e.Perfil})
	}
	for _, u := range o.Usuarios {
		v.Usuario.Opcoes = append(v.Usuario.Opcoes, opcaoAcesso{Valor: n(u.ID), Rotulo: rotuloCodigo(n(u.ID), u.Descricao),
			Pai: n(u.Grupo), Marcada: n(u.ID) == e.Usuario && n(u.Grupo) == e.Grupo})
	}
	return v
}
