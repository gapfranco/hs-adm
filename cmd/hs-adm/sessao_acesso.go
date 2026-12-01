package main

import "net/http"

func (app *application) gravarAcessoSessao(r *http.Request, idUsuario int64, email string) error {
	ctx := r.Context()
	if err := app.sessionManager.RenewToken(ctx); err != nil {
		return err
	}
	app.sessionManager.Put(ctx, "authenticatedUserID", idUsuario)
	app.sessionManager.Put(ctx, "authenticatedUser", email)
	return nil
}

func (app *application) limparAcessoSessao(r *http.Request) {
	app.sessionManager.Remove(r.Context(), "authenticatedUser")
	app.sessionManager.Remove(r.Context(), "authenticatedUserID")
}
