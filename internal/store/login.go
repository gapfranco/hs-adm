package store

import (
	"context"
	"fmt"
	"log/slog"
	"strings"

	"hs-adm/internal/auth"
)

// FindByEmail lê o login do ERP restrito à solução HS/ADM.
// O e-mail só perde espaços nas pontas. A senha não entra na consulta.
func (p *PG) FindByEmail(ctx context.Context, email string) (auth.Login, error) {
	email = strings.TrimSpace(email)
	q := fmt.Sprintf(`
SELECT l.%s, l.%s, l.%s
  FROM %s l
  JOIN %s a ON a.%s = l.%s
 WHERE l.%s = $1
   AND EXISTS (SELECT 1 FROM %s s WHERE rtrim(s.%s) = $2)
 LIMIT 2`,
		ColSg23IDUsu, ColSg23Email, ColSg23Senha,
		TableTbsg23Login,
		TableTbsgAdmUsuario, ColSgAdmIDUsuario, ColSg23IDUsu,
		ColSg23Email,
		TableTbsg20Solucao, ColSg20DescrSol,
	)
	rows, err := p.pool.Query(ctx, q, email, SolucaoHSADM)
	if err != nil {
		return auth.Login{}, err
	}
	defer rows.Close()

	var found []auth.Login
	for rows.Next() {
		var login auth.Login
		if err := rows.Scan(&login.IDUsu, &login.Email, &login.SenhaHash); err != nil {
			return auth.Login{}, err
		}
		found = append(found, login)
	}
	if err := rows.Err(); err != nil {
		return auth.Login{}, err
	}
	switch {
	case len(found) == 0:
		return auth.Login{}, auth.ErrLoginNaoEncontrado
	case len(found) > 1:
		slog.Warn("login do HS/ADM com mais de um usuário autorizado para o mesmo e-mail")
		return auth.Login{}, auth.ErrLoginAmbiguo
	default:
		return found[0], nil
	}
}
