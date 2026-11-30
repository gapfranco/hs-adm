package main

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"hs-adm/internal/store"
)

const mensagemSSO = "Credenciais inválidas"

// sso aceita o token do ERP. POST do campo token é o caminho preferido.
// GET ?token= existe por compatibilidade e responde com redirecionamento,
// para o token não permanecer na barra de endereço.
func (app *application) sso(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Referrer-Policy", "no-referrer")

	token, ok := tokenSSO(r)
	if !ok {
		app.ssoRecusado(w, r, "formulário")
		return
	}
	ip := enderecoIP(r)
	if app.tentativas.Bloqueado(ip, "") {
		app.ssoRecusado(w, r, "limite")
		return
	}
	if strings.TrimSpace(token) == "" {
		app.tentativas.RegistrarFalha(ip, "")
		app.ssoRecusado(w, r, "não encontrado")
		return
	}
	if app.ssoEntrada == nil {
		app.serverError(w, r, errors.New("sso indisponível"))
		return
	}

	acesso, err := app.ssoEntrada.BuscarSessaoSSO(r.Context(), token)
	if err != nil {
		motivo := motivoSSO(err)
		if motivo == "" {
			app.serverError(w, r, err)
			return
		}
		app.tentativas.RegistrarFalha(ip, "")
		app.ssoRecusado(w, r, motivo)
		return
	}

	if err := app.gravarAcessoSessao(r, acesso.IDUsu, acesso.Email, acesso.ID); err != nil {
		app.serverError(w, r, err)
		return
	}
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func tokenSSO(r *http.Request) (string, bool) {
	switch r.Method {
	case http.MethodPost:
		if err := r.ParseForm(); err != nil {
			return "", false
		}
		return r.PostForm.Get("token"), true
	case http.MethodGet:
		return r.URL.Query().Get("token"), true
	default:
		return "", false
	}
}

func (app *application) ssoRecusado(w http.ResponseWriter, r *http.Request, motivo string) {
	if motivo == "formulário" {
		app.tentativas.RegistrarFalha(enderecoIP(r), "")
	}
	app.logger.Warn("sso recusado", "motivo", motivo)
	app.sessionManager.Put(r.Context(), "flash_error", mensagemSSO)
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Referrer-Policy", "no-referrer")
	http.Redirect(w, r, "/login", http.StatusSeeOther)
}

func motivoSSO(err error) string {
	if errors.Is(err, store.ErrSSONaoEncontrado) {
		return "não encontrado"
	}
	return ""
}

func uriParaLog(r *http.Request) string {
	if r.URL == nil {
		return ""
	}
	if r.URL.Path != "/sso" || !r.URL.Query().Has("token") {
		return r.URL.RequestURI()
	}
	q := r.URL.Query()
	q.Set("token", "redigido")
	return r.URL.Path + "?" + q.Encode()
}

func (app *application) agora() time.Time {
	if app.relogio != nil {
		return app.relogio()
	}
	return time.Now()
}
