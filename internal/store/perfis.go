package store

import (
	"context"

	"github.com/jackc/pgx/v5"
)

type PerfilCadastro struct {
	ID        int64
	Descricao string
	Modulo    string
}

const colunasPerfilCadastro = `sg14id_reg, rtrim(sg14descr), COALESCE(rtrim(sg14modulo::text), '')`

func (p *PG) ListarPerfis(ctx context.Context, solucaoID int64, limite int, deslocamento int64) ([]PerfilCadastro, error) {
	rows, err := p.pool.Query(ctx, `SELECT `+colunasPerfilCadastro+`
    FROM tbsg14_perfil WHERE sg14id_sol = $1
    ORDER BY sg14id_reg LIMIT $2 OFFSET $3`, solucaoID, limite, deslocamento)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[PerfilCadastro])
}

func (p *PG) BuscarPerfil(ctx context.Context, solucaoID, perfilID int64) (PerfilCadastro, error) {
	var perfil PerfilCadastro
	err := p.pool.QueryRow(ctx, `SELECT `+colunasPerfilCadastro+`
    FROM tbsg14_perfil WHERE sg14id_sol = $1 AND sg14id_reg = $2`, solucaoID, perfilID).
		Scan(&perfil.ID, &perfil.Descricao, &perfil.Modulo)
	return perfil, err
}

func (p *PG) IncluirPerfil(ctx context.Context, solucaoID int64, perfil PerfilCadastro) (int64, error) {
	var id int64
	err := p.pool.QueryRow(ctx, `INSERT INTO tbsg14_perfil
    (sg14id_sol, sg14descr, sg14modulo)
    SELECT sg20id_sol, $2, $3 FROM tbsg20_solucao WHERE sg20id_sol = $1
    RETURNING sg14id_reg`, solucaoID, perfil.Descricao, valorOpcional(perfil.Modulo)).Scan(&id)
	return id, err
}

func (p *PG) AlterarPerfil(ctx context.Context, solucaoID int64, perfil PerfilCadastro) error {
	return verificarRegistroAfetado(p.pool.Exec(ctx, `UPDATE tbsg14_perfil
    SET sg14descr = $3, sg14modulo = $4
    WHERE sg14id_sol = $1 AND sg14id_reg = $2`, solucaoID, perfil.ID, perfil.Descricao, valorOpcional(perfil.Modulo)))
}

func (p *PG) ExcluirPerfil(ctx context.Context, solucaoID, perfilID int64) error {
	return verificarRegistroAfetado(p.pool.Exec(ctx, `DELETE FROM tbsg14_perfil
    WHERE sg14id_sol = $1 AND sg14id_reg = $2`, solucaoID, perfilID))
}
