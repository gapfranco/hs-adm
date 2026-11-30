package main

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"unicode/utf8"

	"hs-adm/internal/store"

	"github.com/jackc/pgx/v5"
)

type perfilFormView struct {
	Solucao        store.SolucaoCadastro
	Perfil         store.PerfilCadastro
	Voltar         string
	BaseAplicacoes string
	Aplicacoes     []store.AplicacaoCadastro
	Paginacao      paginacaoCadastro
}

func (app *application) formPerfil(w http.ResponseWriter, r *http.Request) {
	solucao, err := app.solucaoDaRota(r)
	if err != nil {
		app.erroCadastro(w, r, err)
		return
	}
	var perfil store.PerfilCadastro
	if r.PathValue("perfil") != "" {
		perfil, err = app.perfilDaRota(r, solucao.ID)
		if err != nil {
			app.erroCadastro(w, r, err)
			return
		}
	}
	voltar := urlEdicaoSolucao(solucao.ID) + "#perfis"
	status, mensagem := http.StatusOK, ""
	if r.Method == http.MethodPost {
		if err := r.ParseForm(); err != nil {
			app.clientError(w, http.StatusBadRequest)
			return
		}
		perfil.Descricao = strings.TrimSpace(r.PostForm.Get("descricao"))
		perfil.Modulo = strings.TrimSpace(r.PostForm.Get("modulo"))
		switch {
		case perfil.Descricao == "":
			status, mensagem = http.StatusUnprocessableEntity, "Informe a descrição do perfil."
		case utf8.RuneCountInString(perfil.Descricao) > 100:
			status, mensagem = http.StatusUnprocessableEntity, "A descrição do perfil deve ter até 100 caracteres."
		default:
			destino := voltar
			if perfil.ID == 0 {
				var id int64
				id, err = app.solucoes.IncluirPerfil(r.Context(), solucao.ID, perfil)
				destino = urlBasePerfil(solucao.ID, id) + "/alterar#aplicacoes"
			} else {
				err = app.solucoes.AlterarPerfil(r.Context(), solucao.ID, perfil)
			}
			if err == nil {
				app.redirecionarCadastro(w, r, destino, "Perfil salvo.")
				return
			}
			status, mensagem = erroAoSalvarCadastro(err)
			if mensagem == "" {
				app.erroCadastro(w, r, err)
				return
			}
		}
	}

	view := perfilFormView{Solucao: solucao, Perfil: perfil, Voltar: voltar}
	if perfil.ID != 0 {
		view.BaseAplicacoes = urlBasePerfil(solucao.ID, perfil.ID) + "/aplicacoes"
		pagina := paginaCadastro(r, "pagina_aplicacoes")
		aplicacoes, err := app.aplicacoes.ListarAplicacoes(r.Context(), perfil.ID, aplicacoesPorPagina+1, (pagina-1)*aplicacoesPorPagina)
		if err != nil {
			app.serverError(w, r, err)
			return
		}
		view.Aplicacoes, view.Paginacao = paginarCadastro(aplicacoes, pagina, aplicacoesPorPagina, "pagina_aplicacoes", "#aplicacoes")
	}
	data := app.newTemplateData(r)
	data.FlashError, data.Data = mensagem, view
	app.render(w, r, status, "perfil_form.html", data)
}

func (app *application) excluirPerfil(w http.ResponseWriter, r *http.Request) {
	solucao, err := app.solucaoDaRota(r)
	if err != nil {
		app.erroCadastro(w, r, err)
		return
	}
	perfil, err := app.perfilDaRota(r, solucao.ID)
	if err != nil {
		app.erroCadastro(w, r, err)
		return
	}
	view := exclusaoCadastroView{
		Titulo: "Excluir perfil",
		Nome:   perfil.Descricao,
		Acao:   urlBasePerfil(solucao.ID, perfil.ID) + "/excluir",
		Voltar: urlEdicaoSolucao(solucao.ID) + "#perfis",
	}
	status, mensagem := http.StatusOK, ""
	if r.Method == http.MethodPost {
		err := app.solucoes.ExcluirPerfil(r.Context(), solucao.ID, perfil.ID)
		if err == nil {
			app.redirecionarCadastro(w, r, view.Voltar, "Perfil excluído.")
			return
		}
		if codigoErroPostgres(err) != "23503" {
			app.erroCadastro(w, r, err)
			return
		}
		status, mensagem = http.StatusConflict, "O perfil ainda tem registros vinculados. Remova os vínculos antes de excluí-lo."
	}
	app.confirmarExclusaoCadastro(w, r, status, mensagem, view)
}

func (app *application) perfilDaRota(r *http.Request, solucaoID int64) (store.PerfilCadastro, error) {
	id, err := strconv.ParseInt(r.PathValue("perfil"), 10, 64)
	if err != nil || id <= 0 {
		return store.PerfilCadastro{}, pgx.ErrNoRows
	}
	return app.solucoes.BuscarPerfil(r.Context(), solucaoID, id)
}

func urlBasePerfil(solucaoID, perfilID int64) string {
	return fmt.Sprintf("/solucoes/%d/perfis/%d", solucaoID, perfilID)
}
