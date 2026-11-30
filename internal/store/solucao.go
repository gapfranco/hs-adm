package store

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
)

type Solucao struct {
	Nome      string
	Descricao string
}

func (p *PG) BuscarSolucao(ctx context.Context, nome string) (Solucao, error) {
	rows, err := p.pool.Query(ctx, `
SELECT rtrim(sg20descr_sol), COALESCE(sg20obs, '')
  FROM tbsg20_solucao
 WHERE rtrim(sg20descr_sol) = $1`, nome)
	if err != nil {
		return Solucao{}, fmt.Errorf("buscar solução %q: %w", nome, err)
	}
	solucao, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByPos[Solucao])
	if err != nil {
		return Solucao{}, fmt.Errorf("buscar solução %q: %w", nome, err)
	}
	return solucao, nil
}
