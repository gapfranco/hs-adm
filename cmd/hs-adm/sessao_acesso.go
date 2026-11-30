package main

import "net/http"

func (app *application) gravarAcessoSessao(r *http.Request, idUsuario int64, email string, sg07id int64) error {
	ctx := r.Context()
	if err := app.sessionManager.RenewToken(ctx); err != nil {
		return err
	}
	app.sessionManager.Put(ctx, "authenticatedUserID", idUsuario)
	app.sessionManager.Put(ctx, "authenticatedUser", email)
	if sg07id > 0 {
		app.sessionManager.Put(ctx, "sg07id", sg07id)
	} else {
		app.sessionManager.Remove(ctx, "sg07id")
	}
	return nil
}

func (app *application) limparAcessoSessao(r *http.Request) {
	app.sessionManager.Remove(r.Context(), "authenticatedUser")
	app.sessionManager.Remove(r.Context(), "authenticatedUserID")
	app.sessionManager.Remove(r.Context(), "sg07id")
}
