package store

import (
	"context"
	"testing"
)

func TestBuscarSolucao(t *testing.T) {
	ctx := context.Background()
	pg := newPG(t)
	clean(t, pg)
	if _, err := pg.pool.Exec(ctx, `
INSERT INTO tbsg20_solucao (sg20id_sol, sg20descr_sol, sg20obs)
VALUES (1, 'Outra', NULL), (2, 'HS/ADM   ', E'Controle de acesso\npor empresa e filial')`); err != nil {
		t.Fatal(err)
	}
	for _, esperado := range []Solucao{
		{Nome: SolucaoHSADM, Descricao: "Controle de acesso\npor empresa e filial"},
		{Nome: "Outra"},
	} {
		solucao, err := pg.BuscarSolucao(ctx, esperado.Nome)
		if err != nil || solucao != esperado {
			t.Errorf("BuscarSolucao(%q) = %+v, %v; esperado %+v", esperado.Nome, solucao, err, esperado)
		}
	}
}
