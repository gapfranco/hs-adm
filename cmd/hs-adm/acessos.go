package main

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"hs-adm/internal/store"

	"github.com/jackc/pgx/v5"
)

type repositorioAcessos interface {
	ListarAcessos(context.Context, store.FiltroAcessos, int, int64) ([]store.AcessoLinha, error)
	BuscarAcesso(context.Context, int64) (store.Acesso, error)
	IncluirAcesso(context.Context, store.Acesso) (int64, error)
	AlterarAcesso(context.Context, store.Acesso) error
	ExcluirAcesso(context.Context, int64) error
	OpcoesAcesso(context.Context) (store.OpcoesAcesso, error)
	ResolverAcesso(context.Context, store.Acesso) (store.ReferenciasAcesso, error)
	ExisteAcesso(context.Context, store.Acesso) (bool, error)
}

// opcaoSelect é uma opção de <select>. Valor carrega a chave completa
// (grupo:empresa, por exemplo), Pai a chave do select que a restringe e Avo
// a do select acima dele, usada enquanto o pai está vazio.
type opcaoSelect struct {
	Valor  string
	Rotulo string
	Pai    string
	Avo    string
}

type opcoesAcessoView struct {
	Grupos     []opcaoSelect
	Empresas   []opcaoSelect
	Filiais    []opcaoSelect
	Usuarios   []opcaoSelect
	Solucoes   []opcaoSelect
	Perfis     []opcaoSelect
	Aplicacoes []opcaoSelect
}

// selecaoAcesso guarda o valor escolhido em cada select, na mesma forma
// dos valores das opções.
type selecaoAcesso struct {
	Grupo, Empresa, Filial, Usuario, Perfil, Solucao, Aplicacao string
}

// campoSelect descreve um <select> para o partial campo_select. PaiID e AvoID
// são os ids dos selects que restringem as opções (ver acessos.js).
type campoSelect struct {
	Nome, ID, Rotulo, Dica, Vazio, PaiID, AvoID, Sel string
	Opcoes                                           []opcaoSelect
	Obrigatorio                                      bool
}

type acessosView struct {
	Linhas    []store.AcessoLinha
	Paginacao paginacaoCadastro
	Campos    []campoSelect
	TemFiltro bool
}

type acessoFormView struct {
	Acesso                                             store.Acesso
	Grupo, Empresa, Filial, Usuario, Perfil, Aplicacao campoSelect
}

func camposFiltro(o opcoesAcessoView, s selecaoAcesso) []campoSelect {
	const todos = "Todos"
	return []campoSelect{
		{Nome: "grupo", ID: "filtro-grupo", Rotulo: "Grupo", Vazio: todos, Sel: s.Grupo, Opcoes: o.Grupos},
		{Nome: "empresa", ID: "filtro-empresa", Rotulo: "Empresa", Vazio: todos, Sel: s.Empresa, Opcoes: o.Empresas, PaiID: "filtro-grupo"},
		{Nome: "filial", ID: "filtro-filial", Rotulo: "Filial", Vazio: todos, Sel: s.Filial, Opcoes: o.Filiais, PaiID: "filtro-empresa", AvoID: "filtro-grupo"},
		{Nome: "usuario", ID: "filtro-usuario", Rotulo: "Usuário", Vazio: todos, Sel: s.Usuario, Opcoes: o.Usuarios, PaiID: "filtro-grupo"},
		{Nome: "perfil", ID: "filtro-perfil", Rotulo: "Perfil", Vazio: todos, Sel: s.Perfil, Opcoes: o.Perfis},
		{Nome: "solucao", ID: "filtro-solucao", Rotulo: "Solução", Vazio: todos, Sel: s.Solucao, Opcoes: o.Solucoes},
	}
}

func viewFormAcesso(a store.Acesso, o opcoesAcessoView, s selecaoAcesso) acessoFormView {
	const escolha = "Selecione"
	return acessoFormView{
		Acesso:    a,
		Grupo:     campoSelect{Nome: "grupo", ID: "acesso-grupo", Rotulo: "Grupo da empresa (sg15id_grupo)", Dica: "tbsg13_grupo_empresa", Vazio: escolha, Sel: s.Grupo, Opcoes: o.Grupos, Obrigatorio: true},
		Empresa:   campoSelect{Nome: "empresa", ID: "acesso-empresa", Rotulo: "Empresa (sg15codemp)", Dica: "tbca07_empresa", Vazio: escolha, Sel: s.Empresa, Opcoes: o.Empresas, PaiID: "acesso-grupo", Obrigatorio: true},
		Filial:    campoSelect{Nome: "filial", ID: "acesso-filial", Rotulo: "Filial (sg15filial)", Dica: "tbca22_filial (ca22local)", Vazio: escolha, Sel: s.Filial, Opcoes: o.Filiais, PaiID: "acesso-empresa", AvoID: "acesso-grupo", Obrigatorio: true},
		Usuario:   campoSelect{Nome: "usuario", ID: "acesso-usuario", Rotulo: "Usuário (sg15id_usu)", Dica: "tbsg01_usuario", Vazio: escolha, Sel: s.Usuario, Opcoes: o.Usuarios, PaiID: "acesso-grupo", Obrigatorio: true},
		Perfil:    campoSelect{Nome: "perfil", ID: "acesso-perfil", Rotulo: "Perfil (sg15perfil)", Dica: "tbsg14_perfil", Vazio: escolha, Sel: s.Perfil, Opcoes: o.Perfis, Obrigatorio: true},
		Aplicacao: campoSelect{Nome: "aplicacao", ID: "acesso-aplicacao", Rotulo: "Solução / Aplicação (sg15aplic)", Dica: "tbsg02_aplicacao (aplic → perfil → solução)", Vazio: escolha, Sel: s.Aplicacao, Opcoes: o.Aplicacoes, PaiID: "acesso-perfil", Obrigatorio: true},
	}
}

func (app *application) listarAcessos(w http.ResponseWriter, r *http.Request) {
	opcoes, err := app.acessos.OpcoesAcesso(r.Context())
	if err != nil {
		app.serverError(w, r, err)
		return
	}
	filtro, sel, consulta := filtroAcessosDaRequisicao(r)
	pagina := paginaCadastro(r, "pagina")
	linhas, err := app.acessos.ListarAcessos(r.Context(), filtro, registrosPorPagina+1, (pagina-1)*registrosPorPagina)
	if err != nil {
		app.serverError(w, r, err)
		return
	}
	parametro := "pagina"
	if len(consulta) > 0 {
		parametro = consulta.Encode() + "&pagina"
	}
	linhas, paginacao := paginarCadastro(linhas, pagina, registrosPorPagina, parametro, "")
	data := app.newTemplateData(r)
	data.Data = acessosView{
		Linhas: linhas, Paginacao: paginacao, Campos: camposFiltro(opcoesParaView(opcoes), sel),
		TemFiltro: len(consulta) > 0,
	}
	app.render(w, r, http.StatusOK, "acessos.html", data)
}

// filtroAcessosDaRequisicao lê os filtros da query string. Valores
// malformados são ignorados, como se o filtro estivesse vazio.
func filtroAcessosDaRequisicao(r *http.Request) (store.FiltroAcessos, selecaoAcesso, url.Values) {
	q := r.URL.Query()
	var f store.FiltroAcessos
	var sel selecaoAcesso
	consulta := url.Values{}
	if v, ok := inteiro32(q.Get("grupo")); ok {
		f.Grupo, sel.Grupo = &v, q.Get("grupo")
	}
	if k, ok := chaveInteira(q.Get("empresa"), 2); ok {
		f.Empresa, sel.Empresa = &store.ChaveEmpresa{Grupo: k[0], Empresa: k[1]}, q.Get("empresa")
	}
	if k, ok := chaveInteira(q.Get("filial"), 3); ok {
		f.Filial, sel.Filial = &store.ChaveFilial{Grupo: k[0], Empresa: k[1], Filial: k[2]}, q.Get("filial")
	}
	if k, ok := chaveInteira(q.Get("usuario"), 2); ok {
		f.Usuario, sel.Usuario = &store.ChaveUsuario{Grupo: k[0], Usuario: k[1]}, q.Get("usuario")
	}
	if v, ok := inteiro32(q.Get("perfil")); ok {
		f.Perfil, sel.Perfil = &v, q.Get("perfil")
	}
	if v, ok := inteiro32(q.Get("solucao")); ok {
		f.Solucao, sel.Solucao = &v, q.Get("solucao")
	}
	for nome, valor := range map[string]string{
		"grupo": sel.Grupo, "empresa": sel.Empresa, "filial": sel.Filial,
		"usuario": sel.Usuario, "perfil": sel.Perfil, "solucao": sel.Solucao,
	} {
		if valor != "" {
			consulta.Set(nome, valor)
		}
	}
	return f, sel, consulta
}

func (app *application) formAcesso(w http.ResponseWriter, r *http.Request) {
	var acesso store.Acesso
	if r.PathValue("acesso") != "" {
		var err error
		acesso, err = app.acessoDaRota(r)
		if err != nil {
			app.erroCadastro(w, r, err)
			return
		}
	}
	sel := selecaoDoAcesso(acesso)
	status, mensagem := http.StatusOK, ""
	if r.Method == http.MethodPost {
		if err := r.ParseForm(); err != nil {
			app.clientError(w, http.StatusBadRequest)
			return
		}
		var ok bool
		acesso, sel, ok = acessoDoFormulario(r, acesso.ID)
		if !ok {
			status, mensagem = http.StatusUnprocessableEntity, "Informe grupo, empresa, filial, usuário, perfil e aplicação."
		} else {
			status, mensagem = app.salvarAcesso(w, r, &acesso)
			if status == 0 {
				return
			}
		}
	}

	opcoes, err := app.acessos.OpcoesAcesso(r.Context())
	if err != nil {
		app.serverError(w, r, err)
		return
	}
	view := opcoesParaView(opcoes)
	view.garantir(sel)
	data := app.newTemplateData(r)
	data.FlashError, data.Data = mensagem, viewFormAcesso(acesso, view, sel)
	app.render(w, r, status, "acesso_form.html", data)
}

// salvarAcesso valida as chaves no banco, deriva solução e nível e grava.
// Devolve status 0 quando já respondeu com o redirecionamento.
func (app *application) salvarAcesso(w http.ResponseWriter, r *http.Request, acesso *store.Acesso) (int, string) {
	ref, err := app.acessos.ResolverAcesso(r.Context(), *acesso)
	if err != nil {
		app.serverError(w, r, err)
		return 0, ""
	}
	if mensagem := mensagemReferencias(ref); mensagem != "" {
		return http.StatusUnprocessableEntity, mensagem
	}
	acesso.Solucao, acesso.Nivel = ref.Solucao, ref.Nivel
	existe, err := app.acessos.ExisteAcesso(r.Context(), *acesso)
	if err != nil {
		app.serverError(w, r, err)
		return 0, ""
	}
	if existe {
		return http.StatusConflict, "Já existe um acesso com este grupo, empresa, filial, usuário, perfil e aplicação."
	}
	if acesso.ID == 0 {
		acesso.ID, err = app.acessos.IncluirAcesso(r.Context(), *acesso)
	} else {
		err = app.acessos.AlterarAcesso(r.Context(), *acesso)
	}
	if err == nil {
		app.redirecionarCadastro(w, r, urlEdicaoAcesso(acesso.ID), "Acesso salvo.")
		return 0, ""
	}
	status, mensagem := erroAoSalvarCadastro(err)
	if mensagem == "" {
		app.erroCadastro(w, r, err)
		return 0, ""
	}
	return status, mensagem
}

func mensagemReferencias(ref store.ReferenciasAcesso) string {
	switch {
	case !ref.Grupo:
		return "O grupo da empresa informado não existe."
	case !ref.Empresa:
		return "A empresa informada não existe neste grupo."
	case !ref.Filial:
		return "A filial informada não existe nesta empresa."
	case !ref.Usuario:
		return "O usuário informado não existe neste grupo."
	case !ref.Perfil:
		return "O perfil informado não existe ou não está ligado a uma solução."
	case !ref.Aplicacao:
		return "A aplicação informada não existe ou não pertence ao perfil escolhido."
	}
	return ""
}

func (app *application) excluirAcesso(w http.ResponseWriter, r *http.Request) {
	acesso, err := app.acessoDaRota(r)
	if err != nil {
		app.erroCadastro(w, r, err)
		return
	}
	view := exclusaoCadastroView{
		Titulo: "Excluir acesso",
		Nome: fmt.Sprintf("acesso %d (grupo %d, empresa %d, filial %d, usuário %d, aplicação %s)",
			acesso.ID, acesso.Grupo, acesso.Empresa, acesso.Filial, acesso.Usuario, acesso.Aplicacao),
		Acao:   fmt.Sprintf("/acessos/%d/excluir", acesso.ID),
		Voltar: urlEdicaoAcesso(acesso.ID),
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

func urlEdicaoAcesso(id int64) string {
	return fmt.Sprintf("/acessos/%d/alterar", id)
}

func inteiro32(s string) (int32, bool) {
	v, err := strconv.ParseInt(strings.TrimSpace(s), 10, 32)
	return int32(v), err == nil && v > 0
}

// chaveInteira lê uma chave composta como "grupo:empresa:filial".
func chaveInteira(s string, partes int) ([]int32, bool) {
	campos := strings.Split(s, ":")
	if len(campos) != partes {
		return nil, false
	}
	chave := make([]int32, partes)
	for i, c := range campos {
		v, ok := inteiro32(c)
		if !ok {
			return nil, false
		}
		chave[i] = v
	}
	return chave, true
}

// acessoDoFormulario lê o POST. ok é falso quando algum select veio vazio ou
// malformado. Empresa, filial e usuário trazem o próprio grupo na chave, e o
// grupo escolhido tem de ser o mesmo: caso contrário o formulário foi adulterado.
func acessoDoFormulario(r *http.Request, id int64) (store.Acesso, selecaoAcesso, bool) {
	f := r.PostForm
	sel := selecaoAcesso{
		Grupo: f.Get("grupo"), Empresa: f.Get("empresa"), Filial: f.Get("filial"),
		Usuario: f.Get("usuario"), Perfil: f.Get("perfil"), Aplicacao: strings.TrimSpace(f.Get("aplicacao")),
	}
	a := store.Acesso{
		ID: id, Aplicacao: sel.Aplicacao,
		Super: f.Get("super") != "", Inclusao: f.Get("inclusao") != "", Alteracao: f.Get("alteracao") != "",
		Consulta: f.Get("consulta") != "", Exclusao: f.Get("exclusao") != "",
	}
	grupo, okG := inteiro32(sel.Grupo)
	emp, okE := chaveInteira(sel.Empresa, 2)
	fil, okF := chaveInteira(sel.Filial, 3)
	usu, okU := chaveInteira(sel.Usuario, 2)
	perfil, okP := inteiro32(sel.Perfil)
	if !okG || !okE || !okF || !okU || !okP || a.Aplicacao == "" || len(a.Aplicacao) > 100 {
		return a, sel, false
	}
	if emp[0] != grupo || fil[0] != grupo || usu[0] != grupo || fil[1] != emp[1] {
		return a, sel, false
	}
	a.Grupo, a.Empresa, a.Filial, a.Usuario, a.Perfil = grupo, emp[1], fil[2], usu[1], perfil
	return a, sel, true
}

func selecaoDoAcesso(a store.Acesso) selecaoAcesso {
	if a.ID == 0 {
		return selecaoAcesso{}
	}
	return selecaoAcesso{
		Grupo:     strconv.Itoa(int(a.Grupo)),
		Empresa:   fmt.Sprintf("%d:%d", a.Grupo, a.Empresa),
		Filial:    fmt.Sprintf("%d:%d:%d", a.Grupo, a.Empresa, a.Filial),
		Usuario:   fmt.Sprintf("%d:%d", a.Grupo, a.Usuario),
		Perfil:    strconv.Itoa(int(a.Perfil)),
		Solucao:   strconv.Itoa(int(a.Solucao)),
		Aplicacao: a.Aplicacao,
	}
}

func opcoesParaView(o store.OpcoesAcesso) opcoesAcessoView {
	var v opcoesAcessoView
	for _, g := range o.Grupos {
		v.Grupos = append(v.Grupos, opcaoSelect{Valor: strconv.Itoa(int(g.ID)), Rotulo: rotulo(g.ID, g.Descricao)})
	}
	for _, e := range o.Empresas {
		v.Empresas = append(v.Empresas, opcaoSelect{
			Valor: fmt.Sprintf("%d:%d", e.Grupo, e.Codigo), Rotulo: rotulo(e.Codigo, e.Descricao), Pai: strconv.Itoa(int(e.Grupo)),
		})
	}
	for _, f := range o.Filiais {
		v.Filiais = append(v.Filiais, opcaoSelect{
			Valor: fmt.Sprintf("%d:%d:%d", f.Grupo, f.Empresa, f.Codigo), Rotulo: rotulo(f.Codigo, f.Descricao),
			Pai: fmt.Sprintf("%d:%d", f.Grupo, f.Empresa), Avo: strconv.Itoa(int(f.Grupo)),
		})
	}
	for _, u := range o.Usuarios {
		v.Usuarios = append(v.Usuarios, opcaoSelect{
			Valor: fmt.Sprintf("%d:%d", u.Grupo, u.ID), Rotulo: rotulo(u.ID, u.Descricao), Pai: strconv.Itoa(int(u.Grupo)),
		})
	}
	for _, s := range o.Solucoes {
		v.Solucoes = append(v.Solucoes, opcaoSelect{Valor: strconv.Itoa(int(s.ID)), Rotulo: rotulo(s.ID, s.Descricao)})
	}
	for _, p := range o.Perfis {
		v.Perfis = append(v.Perfis, opcaoSelect{Valor: strconv.Itoa(int(p.ID)), Rotulo: rotulo(p.ID, p.Descricao)})
	}
	for _, a := range o.Aplicacoes {
		v.Aplicacoes = append(v.Aplicacoes, opcaoSelect{
			Valor: a.Codigo, Rotulo: a.Codigo + " · " + a.Descricao, Pai: strconv.Itoa(int(a.Perfil)),
		})
	}
	return v
}

// garantir acrescenta ao select a opção já gravada no registro quando o
// cadastro de origem não a tem mais, para o formulário não perdê-la em silêncio.
func (v *opcoesAcessoView) garantir(sel selecaoAcesso) {
	v.Grupos = comOpcao(v.Grupos, sel.Grupo, "")
	v.Empresas = comOpcao(v.Empresas, sel.Empresa, sel.Grupo)
	v.Filiais = comOpcao(v.Filiais, sel.Filial, sel.Empresa)
	v.Usuarios = comOpcao(v.Usuarios, sel.Usuario, sel.Grupo)
	v.Perfis = comOpcao(v.Perfis, sel.Perfil, "")
	v.Aplicacoes = comOpcao(v.Aplicacoes, sel.Aplicacao, sel.Perfil)
}

func comOpcao(opcoes []opcaoSelect, valor, pai string) []opcaoSelect {
	if valor == "" {
		return opcoes
	}
	for _, o := range opcoes {
		if o.Valor == valor {
			return opcoes
		}
	}
	return append(opcoes, opcaoSelect{Valor: valor, Rotulo: valor + " · (cadastro não encontrado)", Pai: pai})
}

func rotulo(id any, descricao string) string {
	if strings.TrimSpace(descricao) == "" {
		return fmt.Sprint(id)
	}
	return fmt.Sprintf("%v · %s", id, descricao)
}
