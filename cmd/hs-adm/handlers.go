package main

import (
	"errors"
	"net"
	"net/http"
	"strings"

	"hs-adm/internal/auth"
	"hs-adm/internal/store"
)

type userLoginForm struct {
	Usuario string `form:"usuario"`
	Senha   string `form:"senha"`
}

func (app *application) login(w http.ResponseWriter, r *http.Request) {
	data := app.newTemplateData(r)
	data.Data = struct{ NomeEmpresa string }{NomeEmpresa: app.config.NomeEmpresa}
	app.render(w, r, http.StatusOK, "login.html", data)
}

func (app *application) loginPost(w http.ResponseWriter, r *http.Request) {
	var form userLoginForm
	if err := app.decodePostForm(r, &form); err != nil {
		app.clientError(w, http.StatusBadRequest)
		return
	}

	email := strings.TrimSpace(form.Usuario)
	ip := enderecoIP(r)
	if app.tentativas.Bloqueado(ip, email) {
		app.loginRecusado(w, r)
		return
	}

	user, err := app.authn.Authenticate(r.Context(), email, form.Senha)
	if errors.Is(err, auth.ErrCredenciaisInvalidas) {
		app.tentativas.RegistrarFalha(ip, email)
		app.loginRecusado(w, r)
		return
	}
	if err != nil {
		app.serverError(w, r, err)
		return
	}

	app.tentativas.LimparEmail(email)
	if err := app.gravarAcessoSessao(r, user.IDUsu, user.Email, 0); err != nil {
		app.serverError(w, r, err)
		return
	}
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (app *application) loginRecusado(w http.ResponseWriter, r *http.Request) {
	data := app.newTemplateData(r)
	data.FlashError = "Credenciais inválidas"
	data.Data = struct{ NomeEmpresa string }{NomeEmpresa: app.config.NomeEmpresa}
	app.render(w, r, http.StatusUnprocessableEntity, "login.html", data)
}

func enderecoIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

func (app *application) logoutPost(w http.ResponseWriter, r *http.Request) {
	id := app.sessionManager.GetInt64(r.Context(), "sg07id")
	if id > 0 {
		if app.ssoEntrada == nil {
			app.serverError(w, r, errors.New("sso indisponível"))
			return
		}
		if err := app.ssoEntrada.RegistrarSaidaSSO(r.Context(), id, app.agora()); err != nil {
			app.serverError(w, r, err)
			return
		}
	}
	if err := app.sessionManager.RenewToken(r.Context()); err != nil {
		app.serverError(w, r, err)
		return
	}
	app.limparAcessoSessao(r)
	destino := "/login"
	if id > 0 {
		destino = "/desconectado"
	}
	http.Redirect(w, r, destino, http.StatusSeeOther)
}

func (app *application) desconectado(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	app.render(w, r, http.StatusOK, "desconectado.html", templateData{})
}

func (app *application) home(w http.ResponseWriter, r *http.Request) {
	solucao, err := app.solucao.BuscarSolucao(r.Context(), store.SolucaoHSADM)
	if err != nil {
		app.serverError(w, r, err)
		return
	}
	data := app.newTemplateData(r)
	data.Data = solucao
	app.render(w, r, http.StatusOK, "home.html", data)
}
