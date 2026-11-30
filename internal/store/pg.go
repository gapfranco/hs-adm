package store

import (
	"context"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
)

// PG é o acesso ao Postgres atrás das interfaces do pacote.
type PG struct {
	pool *pgxpool.Pool
}

func New(pool *pgxpool.Pool) *PG {
	return &PG{pool: pool}
}

// RequireTables confirma que o ERP/DBA já criou as tabelas.
// Não cria e não altera nada.
func (p *PG) RequireTables(ctx context.Context) error {
	names := []string{
		TableTbsg23Login,
		TableTbsgAdmUsuario,
		TableTbsg20Solucao,
		TableTbsg14Perfil,
		TableTbsg02Aplicacao,
		TableTbsg07MovAcesso,
	}
	var missing []string
	for _, name := range names {
		var reg *string
		if err := p.pool.QueryRow(ctx, `SELECT to_regclass($1)`, name).Scan(&reg); err != nil {
			return fmt.Errorf("checar tabela %s: %w", name, err)
		}
		if reg == nil || *reg == "" {
			missing = append(missing, name)
		}
	}
	if len(missing) > 0 {
		return fmt.Errorf("tabelas ausentes (%s); o ERP/DBA cria o schema e o hs-adm não aplica DDL", strings.Join(missing, ", "))
	}
	return nil
}
