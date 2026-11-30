package store

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

type SolucaoCadastro struct {
	ID         int64
	Descricao  string
	Tipo       string
	Link       string
	Observacao string
}

const colunasSolucaoCadastro = `sg20id_sol, rtrim(sg20descr_sol),
    COALESCE(sg20tipo::text, ''),
    COALESCE(rtrim(sg20link::text), ''), COALESCE(sg20obs::text, '')`

func (p *PG) ListarSolucoes(ctx context.Context, limite int, deslocamento int64) ([]SolucaoCadastro, error) {
	rows, err := p.pool.Query(ctx, `SELECT `+colunasSolucaoCadastro+`
    FROM tbsg20_solucao ORDER BY sg20id_sol LIMIT $1 OFFSET $2`, limite, deslocamento)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[SolucaoCadastro])
}

func (p *PG) BuscarSolucaoCadastro(ctx context.Context, id int64) (SolucaoCadastro, error) {
	var s SolucaoCadastro
	err := p.pool.QueryRow(ctx, `SELECT `+colunasSolucaoCadastro+`
    FROM tbsg20_solucao WHERE sg20id_sol = $1`, id).
		Scan(&s.ID, &s.Descricao, &s.Tipo, &s.Link, &s.Observacao)
	return s, err
}

func (p *PG) IncluirSolucao(ctx context.Context, s SolucaoCadastro) (int64, error) {
	var id int64
	err := p.pool.QueryRow(ctx, `INSERT INTO tbsg20_solucao
    (sg20descr_sol, sg20tipo, sg20link, sg20obs)
    VALUES ($1, $2, $3, $4)
    RETURNING sg20id_sol`, s.Descricao, valorOpcional(s.Tipo), valorOpcional(s.Link),
		valorOpcional(s.Observacao)).Scan(&id)
	return id, err
}

func (p *PG) AlterarSolucao(ctx context.Context, s SolucaoCadastro) error {
	return verificarRegistroAfetado(p.pool.Exec(ctx, `UPDATE tbsg20_solucao
    SET sg20descr_sol = $2, sg20tipo = $3, sg20link = $4, sg20obs = $5
    WHERE sg20id_sol = $1 AND (rtrim(sg20descr_sol) <> $6 OR $2 = $6)`,
		s.ID, s.Descricao, valorOpcional(s.Tipo), valorOpcional(s.Link), valorOpcional(s.Observacao), SolucaoHSADM))
}

func (p *PG) ExcluirSolucao(ctx context.Context, id int64) error {
	return verificarRegistroAfetado(p.pool.Exec(ctx, `DELETE FROM tbsg20_solucao
    WHERE sg20id_sol = $1 AND rtrim(sg20descr_sol) <> $2`, id, SolucaoHSADM))
}

// Envia NULL para campos em branco e deixa o Postgres inferir o tipo pela coluna.
func valorOpcional(valor string) *string {
	if valor == "" {
		return nil
	}
	return &valor
}

func verificarRegistroAfetado(tag pgconn.CommandTag, err error) error {
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	return nil
}
