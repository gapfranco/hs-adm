package store

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"hs-adm/internal/brtime"
)

// SessaoSSO identifica o usuário autorizado e o movimento do ERP usado no logout.
type SessaoSSO struct {
	ID    int64
	IDUsu int64
	Email string
}

// ErrSSONaoEncontrado é token ausente, inválido ou sem autorização administrativa.
var ErrSSONaoEncontrado = errors.New("sso: não encontrado")

// BuscarSessaoSSO devolve a linha de tbsg07_mov_acesso cujo sg07id_sol
// é o da solução HS/ADM e cujo sg07token é o parâmetro, se o usuário tem
// autorização administrativa. O token deve identificar uma única linha com e-mail.
func (p *PG) BuscarSessaoSSO(ctx context.Context, token string) (SessaoSSO, error) {
	token = strings.TrimSpace(token)
	if token == "" {
		return SessaoSSO{}, ErrSSONaoEncontrado
	}

	q := fmt.Sprintf(`
SELECT a.%s::bigint, a.%s::bigint, rtrim(l.%s),
       EXISTS (SELECT 1 FROM %s h WHERE h.%s = l.%s)
  FROM %s a
  JOIN %s l ON l.%s = a.%s
 WHERE a.%s = $1
   AND a.%s = (
        SELECT s.%s
          FROM %s s
         WHERE rtrim(s.%s) = $2
       )`,
		ColSg07ID, ColSg07IDUsu, ColSg23Email,
		TableTbsgAdmUsuario, ColSgAdmIDUsuario, ColSg23IDUsu,
		TableTbsg07MovAcesso,
		TableTbsg23Login, ColSg23IDUsu, ColSg07IDUsu,
		ColSg07Token,
		ColSg07IDSol,
		ColSg20IDSol,
		TableTbsg20Solucao,
		ColSg20DescrSol,
	)
	rows, err := p.pool.Query(ctx, q, token, SolucaoHSADM)
	if err != nil {
		return SessaoSSO{}, err
	}
	defer rows.Close()

	var found SessaoSSO
	var encontradas int
	var autorizado bool
	for rows.Next() {
		var sessao SessaoSSO
		var temAcesso bool
		if err := rows.Scan(&sessao.ID, &sessao.IDUsu, &sessao.Email, &temAcesso); err != nil {
			return SessaoSSO{}, err
		}
		sessao.Email = strings.TrimSpace(sessao.Email)
		if sessao.Email == "" {
			continue
		}
		encontradas++
		found, autorizado = sessao, temAcesso
	}
	if err := rows.Err(); err != nil {
		return SessaoSSO{}, err
	}
	if encontradas != 1 || !autorizado {
		return SessaoSSO{}, ErrSSONaoEncontrado
	}
	return found, nil
}

// RegistrarSaidaSSO grava sg07dtsaida e sg07hhsaida da sessão que entrou pelo SSO.
// A hora segue o mesmo inteiro HHMMSS, em America/Sao_Paulo.
func (p *PG) RegistrarSaidaSSO(ctx context.Context, sg07id int64, agora time.Time) error {
	if sg07id <= 0 {
		return fmt.Errorf("sso: saída sem sg07id")
	}
	local := agora.In(brtime.SaoPaulo)
	q := fmt.Sprintf(`
UPDATE %s
   SET %s = $2::date, %s = $3
 WHERE %s = $1`,
		TableTbsg07MovAcesso, ColSg07DtSaida, ColSg07HhSaida, ColSg07ID,
	)
	tag, err := p.pool.Exec(ctx, q, sg07id, local.Format("2006-01-02"), brtime.FormatHHMMSS(local))
	if err != nil {
		return err
	}
	if tag.RowsAffected() != 1 {
		return fmt.Errorf("sso: saída sem linha")
	}
	return nil
}
