package main

import (
	"io"
	"net/http"

	"hs-adm/ui"
)

func (app *application) routes() http.Handler {
	mux := http.NewServeMux()

	fileServer := http.FileServer(http.FS(ui.Files))
	mux.Handle("GET /static/", fileServer)
	mux.HandleFunc("GET /healthz", healthz)

	standard := []func(http.Handler) http.Handler{
		app.recoverPanic,
		app.logRequest,
		commonHeaders,
	}

	dynamic := []func(http.Handler) http.Handler{
		app.sessionManager.LoadAndSave,
		app.preventCSRF,
		app.authenticate,
	}

	mux.Handle("GET /login", app.chain(http.HandlerFunc(app.login), dynamic...))
	mux.Handle("POST /login", app.chain(http.HandlerFunc(app.loginPost), dynamic...))

	protected := http.NewServeMux()
	protected.HandleFunc("GET /{$}", app.home)
	protected.HandleFunc("GET /todo", app.todo)
	protected.HandleFunc("POST /logout", app.logoutPost)
	protected.HandleFunc("GET /acessos", app.listarAcessos)
	protected.HandleFunc("GET /acessos/novo", app.formAcesso)
	protected.HandleFunc("POST /acessos/novo", app.formAcesso)
	protected.HandleFunc("GET /acessos/{acesso}/alterar", app.formAcesso)
	protected.HandleFunc("POST /acessos/{acesso}/alterar", app.formAcesso)
	protected.HandleFunc("GET /acessos/{acesso}/excluir", app.excluirAcesso)
	protected.HandleFunc("POST /acessos/{acesso}/excluir", app.excluirAcesso)
	protected.HandleFunc("GET /solucoes", app.listarSolucoes)
	protected.HandleFunc("GET /solucoes/nova", app.formSolucao)
	protected.HandleFunc("POST /solucoes/nova", app.formSolucao)
	protected.HandleFunc("GET /solucoes/{solucao}/alterar", app.formSolucao)
	protected.HandleFunc("POST /solucoes/{solucao}/alterar", app.formSolucao)
	protected.HandleFunc("GET /solucoes/{solucao}/excluir", app.excluirSolucao)
	protected.HandleFunc("POST /solucoes/{solucao}/excluir", app.excluirSolucao)
	protected.HandleFunc("GET /solucoes/{solucao}/perfis/novo", app.formPerfil)
	protected.HandleFunc("POST /solucoes/{solucao}/perfis/novo", app.formPerfil)
	protected.HandleFunc("GET /solucoes/{solucao}/perfis/{perfil}/alterar", app.formPerfil)
	protected.HandleFunc("POST /solucoes/{solucao}/perfis/{perfil}/alterar", app.formPerfil)
	protected.HandleFunc("GET /solucoes/{solucao}/perfis/{perfil}/excluir", app.excluirPerfil)
	protected.HandleFunc("POST /solucoes/{solucao}/perfis/{perfil}/excluir", app.excluirPerfil)
	protected.HandleFunc("GET /solucoes/{solucao}/perfis/{perfil}/aplicacoes/nova", app.formAplicacao)
	protected.HandleFunc("POST /solucoes/{solucao}/perfis/{perfil}/aplicacoes/nova", app.formAplicacao)
	protected.HandleFunc("GET /solucoes/{solucao}/perfis/{perfil}/aplicacoes/{aplicacao}/alterar", app.formAplicacao)
	protected.HandleFunc("POST /solucoes/{solucao}/perfis/{perfil}/aplicacoes/{aplicacao}/alterar", app.formAplicacao)
	protected.HandleFunc("GET /solucoes/{solucao}/perfis/{perfil}/aplicacoes/{aplicacao}/excluir", app.excluirAplicacao)
	protected.HandleFunc("POST /solucoes/{solucao}/perfis/{perfil}/aplicacoes/{aplicacao}/excluir", app.excluirAplicacao)

	mux.Handle("/", app.chain(protected, append(dynamic, app.requireAuthentication)...))

	handler := app.chain(mux, standard...)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "" {
			r = r.Clone(r.Context())
			r.URL.Path = "/"
		}
		handler.ServeHTTP(w, r)
	})
}

// healthz responde 200 assim que o processo está escutando. O Fly usa
// esse caminho: não cria sessão, não passa pelo CSRF e não exige login.
func healthz(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusOK)
	_, _ = io.WriteString(w, "ok\n")
}

func (app *application) chain(h http.Handler, middlewares ...func(http.Handler) http.Handler) http.Handler {
	for i := len(middlewares) - 1; i >= 0; i-- {
		h = middlewares[i](h)
	}
	return h
}
