package main

import (
	"cmp"
	"context"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"hs-adm/internal/store"

	"github.com/jackc/pgx/v5"
)

const aplicacoesPorPagina = 10

type repositorioAplicacoes interface {
	ListarAplicacoes(context.Context, int64, int, int64) ([]store.AplicacaoCadastro, error)
	BuscarAplicacaoCadastro(context.Context, int64, int64) (store.AplicacaoCadastro, error)
	IncluirAplicacao(context.Context, int64, store.AplicacaoCadastro) error
	AlterarAplicacao(context.Context, int64, store.AplicacaoCadastro) error
	ExcluirAplicacao(context.Context, int64, int64) error
}

type aplicacaoFormView struct {
	Aplicacao  store.AplicacaoCadastro
	Perfil     store.PerfilCadastro
	BasePerfil string
	Voltar     string
}

func (app *application) formAplicacao(w http.ResponseWriter, r *http.Request) {
	view, err := app.aplicacaoDaRota(r)
	if err != nil {
		app.erroCadastro(w, r, err)
		return
	}
	status, mensagem := http.StatusOK, ""
	if r.Method == http.MethodPost {
		if err := r.ParseForm(); err != nil {
			app.clientError(w, http.StatusBadRequest)
			return
		}
		aplicacao := &view.Aplicacao
		aplicacao.Descricao = strings.TrimSpace(r.PostForm.Get("descricao"))
		rotaInvalida := false
		if r.PostForm.Has("rota") {
			rota := strings.TrimSpace(r.PostForm.Get("rota"))
			_, caminhoValido := store.NormalizarRotaWeb(rota)
			rotaInvalida = rota != "" && rota != aplicacao.Rota && !caminhoValido
			aplicacao.Rota = rota
		}
		nivel, erroNivel := lerNivelAplicacao(strings.TrimSpace(r.PostForm.Get("nivel")))
		aplicacao.Nivel = nivel
		habilitado := r.PostForm.Get("habilitado")
		aplicacao.Habilitado = habilitado == "1"
		switch {
		case erroNivel != nil:
			status, mensagem = http.StatusUnprocessableEntity, "Informe um número inteiro válido para Nível."
		case habilitado != "0" && habilitado != "1":
			status, mensagem = http.StatusUnprocessableEntity, "Selecione 0 – Não ou 1 – Sim para Habilitado."
		case rotaInvalida:
			status, mensagem = http.StatusUnprocessableEntity, "Informe um caminho interno que comece com /, como /solucoes."
		default:
			if aplicacao.ID == 0 {
				err = app.aplicacoes.IncluirAplicacao(r.Context(), view.Perfil.ID, *aplicacao)
			} else {
				err = app.aplicacoes.AlterarAplicacao(r.Context(), view.Perfil.ID, *aplicacao)
			}
			if err == nil {
				app.redirecionarCadastro(w, r, view.Voltar, "Aplicação salva.")
				return
			}
			status, mensagem = erroAoSalvarCadastro(err)
			if mensagem == "" {
				app.erroCadastro(w, r, err)
				return
			}
		}
	}

	data := app.newTemplateData(r)
	data.FlashError, data.Data = mensagem, view
	app.render(w, r, status, "aplicacao_form.html", data)
}

func lerNivelAplicacao(valor string) (*int32, error) {
	if valor == "" {
		return nil, nil
	}
	nivel, err := strconv.ParseInt(valor, 10, 32)
	if err != nil {
		return nil, err
	}
	inteiro := int32(nivel)
	return &inteiro, nil
}

func (app *application) excluirAplicacao(w http.ResponseWriter, r *http.Request) {
	dados, err := app.aplicacaoDaRota(r)
	if err != nil {
		app.erroCadastro(w, r, err)
		return
	}
	aplicacao := dados.Aplicacao
	view := exclusaoCadastroView{
		Titulo: "Excluir aplicação",
		Nome:   cmp.Or(aplicacao.Descricao, aplicacao.Codigo, fmt.Sprintf("aplicação %d", aplicacao.ID)),
		Acao:   fmt.Sprintf("%s/aplicacoes/%d/excluir", dados.BasePerfil, aplicacao.ID),
		Voltar: dados.Voltar,
	}
	status, mensagem := http.StatusOK, ""
	if r.Method == http.MethodPost {
		err := app.aplicacoes.ExcluirAplicacao(r.Context(), dados.Perfil.ID, aplicacao.ID)
		if err == nil {
			app.redirecionarCadastro(w, r, view.Voltar, "Aplicação excluída.")
			return
		}
		if codigoErroPostgres(err) != "23503" {
			app.erroCadastro(w, r, err)
			return
		}
		status, mensagem = http.StatusConflict, "A aplicação ainda tem registros vinculados. Remova os vínculos antes de excluí-la."
	}
	app.confirmarExclusaoCadastro(w, r, status, mensagem, view)
}

func (app *application) aplicacaoDaRota(r *http.Request) (aplicacaoFormView, error) {
	solucao, err := app.solucaoDaRota(r)
	if err != nil {
		return aplicacaoFormView{}, err
	}
	perfil, err := app.perfilDaRota(r, solucao.ID)
	if err != nil {
		return aplicacaoFormView{}, err
	}
	base := urlBasePerfil(solucao.ID, perfil.ID)
	view := aplicacaoFormView{Perfil: perfil, BasePerfil: base, Voltar: base + "/alterar#aplicacoes"}
	if valor := r.PathValue("aplicacao"); valor != "" {
		id, err := strconv.ParseInt(valor, 10, 64)
		if err != nil || id <= 0 {
			return aplicacaoFormView{}, pgx.ErrNoRows
		}
		view.Aplicacao, err = app.aplicacoes.BuscarAplicacaoCadastro(r.Context(), perfil.ID, id)
		if err != nil {
			return aplicacaoFormView{}, err
		}
	}
	return view, nil
}
