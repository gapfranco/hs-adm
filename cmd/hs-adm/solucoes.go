package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"hs-adm/internal/store"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

type repositorioSolucoes interface {
	ListarSolucoes(context.Context, int, int64) ([]store.SolucaoCadastro, error)
	BuscarSolucaoCadastro(context.Context, int64) (store.SolucaoCadastro, error)
	IncluirSolucao(context.Context, store.SolucaoCadastro) (int64, error)
	AlterarSolucao(context.Context, store.SolucaoCadastro) error
	ExcluirSolucao(context.Context, int64) error
	ListarPerfis(context.Context, int64, int, int64) ([]store.PerfilCadastro, error)
	BuscarPerfil(context.Context, int64, int64) (store.PerfilCadastro, error)
	IncluirPerfil(context.Context, int64, store.PerfilCadastro) (int64, error)
	AlterarPerfil(context.Context, int64, store.PerfilCadastro) error
	ExcluirPerfil(context.Context, int64, int64) error
}

const registrosPorPagina = 15

type paginacaoCadastro struct {
	Pagina   int64
	Anterior string
	Proxima  string
}

type solucaoFormView struct {
	Solucao       store.SolucaoCadastro
	Perfis        []store.PerfilCadastro
	Paginacao     paginacaoCadastro
	NomeProtegido bool
}

type exclusaoCadastroView struct {
	Titulo   string
	Nome     string
	Acao     string
	Voltar   string
	Bloqueio string
}

func (app *application) listarSolucoes(w http.ResponseWriter, r *http.Request) {
	pagina := paginaCadastro(r, "pagina")
	solucoes, err := app.solucoes.ListarSolucoes(r.Context(), registrosPorPagina+1, (pagina-1)*registrosPorPagina)
	if err != nil {
		app.serverError(w, r, err)
		return
	}
	solucoes, paginacao := paginarCadastro(solucoes, pagina, registrosPorPagina, "pagina", "")
	data := app.newTemplateData(r)
	data.Data = struct {
		Solucoes  []store.SolucaoCadastro
		Paginacao paginacaoCadastro
	}{solucoes, paginacao}
	app.render(w, r, http.StatusOK, "solucoes.html", data)
}

func (app *application) formSolucao(w http.ResponseWriter, r *http.Request) {
	var solucao store.SolucaoCadastro
	if r.PathValue("solucao") != "" {
		var err error
		solucao, err = app.solucaoDaRota(r)
		if err != nil {
			app.erroCadastro(w, r, err)
			return
		}
	}
	protegida := solucao.Descricao == store.SolucaoHSADM
	status, mensagem := http.StatusOK, ""
	if r.Method == http.MethodPost {
		if err := r.ParseForm(); err != nil {
			app.clientError(w, http.StatusBadRequest)
			return
		}
		solucao.Descricao = strings.TrimSpace(r.PostForm.Get("descricao"))
		solucao.Tipo = strings.TrimSpace(r.PostForm.Get("tipo"))
		solucao.Link = strings.TrimSpace(r.PostForm.Get("link"))
		solucao.Observacao = strings.TrimSpace(r.PostForm.Get("observacao"))

		switch {
		case protegida && solucao.Descricao != store.SolucaoHSADM:
			status, mensagem = http.StatusConflict, "A descrição HS/ADM identifica a solução administrativa e deve ser mantida."
			solucao.Descricao = store.SolucaoHSADM
		case !protegida && solucao.Descricao == store.SolucaoHSADM:
			status, mensagem = http.StatusConflict, "A descrição HS/ADM é reservada para a solução administrativa."
		case solucao.Descricao == "":
			status, mensagem = http.StatusUnprocessableEntity, "Informe a descrição da solução."
		default:
			var err error
			if solucao.ID == 0 {
				solucao.ID, err = app.solucoes.IncluirSolucao(r.Context(), solucao)
			} else {
				err = app.solucoes.AlterarSolucao(r.Context(), solucao)
			}
			if err == nil {
				app.redirecionarCadastro(w, r, urlEdicaoSolucao(solucao.ID), "Solução salva.")
				return
			}
			status, mensagem = erroAoSalvarCadastro(err)
			if mensagem == "" {
				app.erroCadastro(w, r, err)
				return
			}
		}
	}

	view := solucaoFormView{Solucao: solucao, NomeProtegido: protegida}
	if solucao.ID != 0 {
		pagina := paginaCadastro(r, "pagina_perfis")
		perfis, err := app.solucoes.ListarPerfis(r.Context(), solucao.ID, registrosPorPagina+1, (pagina-1)*registrosPorPagina)
		if err != nil {
			app.serverError(w, r, err)
			return
		}
		view.Perfis, view.Paginacao = paginarCadastro(perfis, pagina, registrosPorPagina, "pagina_perfis", "#perfis")
	}
	data := app.newTemplateData(r)
	data.FlashError, data.Data = mensagem, view
	app.render(w, r, status, "solucao_form.html", data)
}

func (app *application) excluirSolucao(w http.ResponseWriter, r *http.Request) {
	solucao, err := app.solucaoDaRota(r)
	if err != nil {
		app.erroCadastro(w, r, err)
		return
	}
	view := exclusaoCadastroView{
		Titulo: "Excluir solução",
		Nome:   solucao.Descricao,
		Acao:   fmt.Sprintf("/solucoes/%d/excluir", solucao.ID),
		Voltar: "/solucoes",
	}
	if solucao.Descricao == store.SolucaoHSADM {
		view.Bloqueio = "O aplicativo usa a solução HS/ADM para autenticação e navegação."
	}
	status, mensagem := http.StatusOK, ""
	if r.Method == http.MethodPost {
		if view.Bloqueio != "" {
			status = http.StatusConflict
		} else {
			err := app.solucoes.ExcluirSolucao(r.Context(), solucao.ID)
			if err == nil {
				app.redirecionarCadastro(w, r, "/solucoes", "Solução excluída.")
				return
			}
			if codigoErroPostgres(err) != "23503" {
				app.erroCadastro(w, r, err)
				return
			}
			status, mensagem = http.StatusConflict, "A solução ainda tem registros vinculados. Remova os vínculos antes de excluí-la."
		}
	}
	app.confirmarExclusaoCadastro(w, r, status, mensagem, view)
}

func (app *application) solucaoDaRota(r *http.Request) (store.SolucaoCadastro, error) {
	id, err := strconv.ParseInt(r.PathValue("solucao"), 10, 32)
	if err != nil || id <= 0 {
		return store.SolucaoCadastro{}, pgx.ErrNoRows
	}
	return app.solucoes.BuscarSolucaoCadastro(r.Context(), id)
}

func urlEdicaoSolucao(id int64) string {
	return fmt.Sprintf("/solucoes/%d/alterar", id)
}

func paginaCadastro(r *http.Request, parametro string) int64 {
	pagina, err := strconv.ParseInt(r.URL.Query().Get(parametro), 10, 32)
	if err != nil || pagina < 1 {
		return 1
	}
	return pagina
}

func paginarCadastro[T any](registros []T, pagina int64, limite int, parametro, ancora string) ([]T, paginacaoCadastro) {
	navegacao := paginacaoCadastro{Pagina: pagina}
	if pagina > 1 {
		navegacao.Anterior = fmt.Sprintf("?%s=%d%s", parametro, pagina-1, ancora)
		if len(registros) == 0 {
			navegacao.Anterior = fmt.Sprintf("?%s=1%s", parametro, ancora)
		}
	}
	if len(registros) > limite {
		navegacao.Proxima = fmt.Sprintf("?%s=%d%s", parametro, pagina+1, ancora)
		registros = registros[:limite]
	}
	return registros, navegacao
}

func (app *application) erroCadastro(w http.ResponseWriter, r *http.Request, err error) {
	if errors.Is(err, pgx.ErrNoRows) {
		app.clientError(w, http.StatusNotFound)
		return
	}
	app.serverError(w, r, err)
}

func codigoErroPostgres(err error) string {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		return pgErr.Code
	}
	return ""
}

func erroAoSalvarCadastro(err error) (int, string) {
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) {
		return 0, ""
	}
	if pgErr.Code == "23502" && pgErr.ColumnName == store.ColSg20IDSol {
		return http.StatusServiceUnavailable, "A inclusão de soluções depende da geração automática do ID no banco do ERP."
	}
	switch pgErr.Code {
	case "22001", "22003", "22P02", "23502", "23514":
		return http.StatusUnprocessableEntity, "Confira os valores e o tamanho dos campos e tente novamente."
	case "23505":
		return http.StatusConflict, "O cadastro entrou em conflito com um registro existente."
	default:
		return 0, ""
	}
}

func (app *application) redirecionarCadastro(w http.ResponseWriter, r *http.Request, destino, mensagem string) {
	app.sessionManager.Put(r.Context(), "flash_success", mensagem)
	http.Redirect(w, r, destino, http.StatusSeeOther)
}

func (app *application) confirmarExclusaoCadastro(w http.ResponseWriter, r *http.Request, status int, mensagem string, view exclusaoCadastroView) {
	data := app.newTemplateData(r)
	data.FlashError, data.Data = mensagem, view
	app.render(w, r, status, "confirmar_exclusao.html", data)
}
