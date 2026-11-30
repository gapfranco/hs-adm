package main

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"hs-adm/internal/store"
)

type repositorioMenu interface {
	ListarMenu(ctx context.Context, solucao string) ([]store.PerfilMenu, error)
	BuscarAplicacaoSemRota(ctx context.Context, solucao string, id int64) (string, error)
}

type perfilMenuView struct {
	Nome       string
	Ativo      bool
	Aplicacoes []aplicacaoMenuView
}

type aplicacaoMenuView struct {
	Nome  string
	Href  string
	Atual string
}

func (app *application) todo(w http.ResponseWriter, r *http.Request) {
	id := idAplicacaoPendente(r)
	if id == 0 {
		app.clientError(w, http.StatusNotFound)
		return
	}
	nome, err := app.menu.BuscarAplicacaoSemRota(r.Context(), store.SolucaoHSADM, id)
	if errors.Is(err, store.ErrAplicacaoNaoEncontrada) {
		app.clientError(w, http.StatusNotFound)
		return
	}
	if err != nil {
		app.serverError(w, r, err)
		return
	}
	data := app.newTemplateData(r)
	data.Data = nome
	app.render(w, r, http.StatusOK, "todo.html", data)
}

func idAplicacaoPendente(r *http.Request) int64 {
	id, err := strconv.ParseInt(r.URL.Query().Get("id_aplicacao"), 10, 64)
	if err != nil || id <= 0 {
		return 0
	}
	return id
}

func (app *application) menuDaPagina(r *http.Request) []perfilMenuView {
	perfis, err := app.menu.ListarMenu(r.Context(), store.SolucaoHSADM)
	if err != nil {
		app.logger.Error("falha ao carregar menu", "solucao", store.SolucaoHSADM, "error", err)
		return nil
	}
	aplicacaoAtual := -1
	perfilAtual := -1
	maiorRota := -1
	var atual string
	caminho := (&url.URL{Path: r.URL.Path}).EscapedPath()
	caminho = strings.TrimSuffix(caminho, "/")
	var idPendente int64
	if caminho == "/todo" {
		idPendente = idAplicacaoPendente(r)
	}
	menu := make([]perfilMenuView, len(perfis))
	for i, perfil := range perfis {
		menu[i].Nome = perfil.Nome
		menu[i].Aplicacoes = make([]aplicacaoMenuView, len(perfil.Aplicacoes))
		for j, aplicacao := range perfil.Aplicacoes {
			link := &menu[i].Aplicacoes[j]
			link.Nome = aplicacao.Nome
			link.Href = aplicacao.Rota
			if aplicacao.Rota == "" {
				link.Href = "/todo?id_aplicacao=" + strconv.FormatInt(aplicacao.ID, 10)
				if idPendente > 0 && idPendente == aplicacao.ID {
					menu[i].Ativo = true
					link.Atual = "page"
				}
				continue
			}
			if idPendente > 0 {
				continue
			}
			rota := strings.TrimSuffix(aplicacao.Rota, "/")
			mesmaPagina := rota == caminho
			subpagina := rota != "" && strings.HasPrefix(caminho, rota+"/")
			if len(rota) <= maiorRota || (!mesmaPagina && !subpagina) {
				continue
			}
			maiorRota = len(rota)
			perfilAtual, aplicacaoAtual = i, j
			atual = "location"
			if mesmaPagina {
				atual = "page"
			}
		}
	}
	if perfilAtual >= 0 {
		menu[perfilAtual].Ativo = true
		menu[perfilAtual].Aplicacoes[aplicacaoAtual].Atual = atual
	}
	return menu
}
