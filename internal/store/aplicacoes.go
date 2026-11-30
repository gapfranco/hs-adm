package store

import (
	"context"

	"github.com/jackc/pgx/v5"
)

type AplicacaoCadastro struct {
	ID         int64
	Codigo     string
	Descricao  string
	Nivel      *int32
	Habilitado bool
	Rota       string
}

const colunasAplicacaoCadastro = `sg02id_reg, COALESCE(rtrim(sg02codpro), ''),
    COALESCE(rtrim(sg02despro), ''), sg02nivel, COALESCE(sg02habilitado = 1, false),
    COALESCE(btrim(sg02rota_web), '')`

func (p *PG) ListarAplicacoes(ctx context.Context, perfilID int64, limite int, deslocamento int64) ([]AplicacaoCadastro, error) {
	rows, err := p.pool.Query(ctx, `SELECT `+colunasAplicacaoCadastro+`
    FROM tbsg02_aplicacao WHERE sg02id_perfil = $1
    ORDER BY sg02id_reg LIMIT $2 OFFSET $3`, perfilID, limite, deslocamento)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[AplicacaoCadastro])
}

func (p *PG) BuscarAplicacaoCadastro(ctx context.Context, perfilID, aplicacaoID int64) (AplicacaoCadastro, error) {
	rows, err := p.pool.Query(ctx, `SELECT `+colunasAplicacaoCadastro+`
    FROM tbsg02_aplicacao WHERE sg02id_perfil = $1 AND sg02id_reg = $2`, perfilID, aplicacaoID)
	if err != nil {
		return AplicacaoCadastro{}, err
	}
	return pgx.CollectOneRow(rows, pgx.RowToStructByPos[AplicacaoCadastro])
}

func (p *PG) IncluirAplicacao(ctx context.Context, perfilID int64, a AplicacaoCadastro) error {
	return verificarRegistroAfetado(p.pool.Exec(ctx, `INSERT INTO tbsg02_aplicacao
    (sg02id_perfil, sg02despro, sg02nivel, sg02habilitado, sg02rota_web)
    SELECT sg14id_reg, $2, $3, $4::boolean::integer, $5
      FROM tbsg14_perfil WHERE sg14id_reg = $1`,
		perfilID, valorOpcional(a.Descricao), a.Nivel, a.Habilitado, valorOpcional(a.Rota)))
}

func (p *PG) AlterarAplicacao(ctx context.Context, perfilID int64, a AplicacaoCadastro) error {
	return verificarRegistroAfetado(p.pool.Exec(ctx, `UPDATE tbsg02_aplicacao
    SET sg02despro = $3, sg02nivel = $4, sg02habilitado = $5::boolean::integer, sg02rota_web = $6
    WHERE sg02id_perfil = $1 AND sg02id_reg = $2`,
		perfilID, a.ID, valorOpcional(a.Descricao), a.Nivel, a.Habilitado, valorOpcional(a.Rota)))
}

func (p *PG) ExcluirAplicacao(ctx context.Context, perfilID, aplicacaoID int64) error {
	return verificarRegistroAfetado(p.pool.Exec(ctx, `DELETE FROM tbsg02_aplicacao
    WHERE sg02id_perfil = $1 AND sg02id_reg = $2`, perfilID, aplicacaoID))
}
