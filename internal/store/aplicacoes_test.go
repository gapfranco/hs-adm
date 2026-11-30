package store

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"github.com/jackc/pgx/v5"
)

func TestManutencaoDeAplicacoesPorPerfil(t *testing.T) {
	pg := newPG(t)
	clean(t, pg)
	ctx := context.Background()
	solucaoID, err := pg.IncluirSolucao(ctx, SolucaoCadastro{Descricao: "Financeiro"})
	if err != nil {
		t.Fatal(err)
	}
	perfilID, err := pg.IncluirPerfil(ctx, solucaoID, PerfilCadastro{Descricao: "Consultas"})
	if err != nil {
		t.Fatal(err)
	}
	outroID, err := pg.IncluirPerfil(ctx, solucaoID, PerfilCadastro{Descricao: "Relatórios"})
	if err != nil {
		t.Fatal(err)
	}

	nivel := int32(3)
	aplicacao := AplicacaoCadastro{Descricao: "Consultar lançamentos", Nivel: &nivel, Rota: "/consultas"}
	if err := pg.IncluirAplicacao(ctx, perfilID, aplicacao); err != nil {
		t.Fatal(err)
	}
	if err := pg.IncluirAplicacao(ctx, outroID, AplicacaoCadastro{Descricao: "Outro perfil"}); err != nil {
		t.Fatal(err)
	}
	lista, err := pg.ListarAplicacoes(ctx, perfilID, 10, 0)
	if err != nil || len(lista) != 1 || lista[0].ID <= 0 {
		t.Fatalf("aplicações do perfil = %+v, %v", lista, err)
	}
	aplicacao.ID = lista[0].ID
	if !reflect.DeepEqual(lista[0], aplicacao) {
		t.Fatalf("aplicação incluída = %+v, esperado %+v", lista[0], aplicacao)
	}

	if _, err := pg.BuscarAplicacaoCadastro(ctx, outroID, aplicacao.ID); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("busca pelo outro perfil = %v", err)
	}
	if err := pg.AlterarAplicacao(ctx, outroID, aplicacao); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("alteração pelo outro perfil = %v", err)
	}
	if err := pg.ExcluirAplicacao(ctx, outroID, aplicacao.ID); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("exclusão pelo outro perfil = %v", err)
	}

	if _, err := pg.pool.Exec(ctx, `UPDATE tbsg02_aplicacao
        SET sg02codpro = 'CONSULTA', sg02tippro = 'C', sg02destino = 'FINCONSULTA',
            sg02vr_zebrado = 1, sg02obs_apl = 'Uso interno'
        WHERE sg02id_reg = $1`, aplicacao.ID); err != nil {
		t.Fatal(err)
	}
	aplicacao.Habilitado, aplicacao.Nivel = true, nil
	aplicacao.Rota = "/consultas/novas"
	if err := pg.AlterarAplicacao(ctx, perfilID, aplicacao); err != nil {
		t.Fatal(err)
	}
	got, err := pg.BuscarAplicacaoCadastro(ctx, perfilID, aplicacao.ID)
	aplicacao.Codigo = "CONSULTA"
	if err != nil || got != aplicacao {
		t.Fatalf("aplicação alterada = %+v, %v", got, err)
	}
	var zebrado, habilitado int
	var tipo, destino, observacao string
	err = pg.pool.QueryRow(ctx, `SELECT sg02tippro, sg02destino, sg02vr_zebrado, sg02habilitado, sg02obs_apl
        FROM tbsg02_aplicacao WHERE sg02id_reg = $1`, aplicacao.ID).Scan(&tipo, &destino, &zebrado, &habilitado, &observacao)
	if err != nil || tipo != "C" || destino != "FINCONSULTA" || zebrado != 1 || habilitado != 1 || observacao != "Uso interno" {
		t.Fatalf("tipo=%q, destino=%q, zebrado=%d, habilitado=%d, observação=%q, erro=%v", tipo, destino, zebrado, habilitado, observacao, err)
	}
	menu, err := pg.ListarMenu(ctx, "Financeiro")
	if err != nil || len(menu) != 1 || len(menu[0].Aplicacoes) != 1 || menu[0].Aplicacoes[0].Rota != aplicacao.Rota {
		t.Fatalf("menu do perfil = %+v, %v", menu, err)
	}
	if err := pg.ExcluirAplicacao(ctx, perfilID, aplicacao.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := pg.BuscarAplicacaoCadastro(ctx, perfilID, aplicacao.ID); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("busca depois da exclusão = %v", err)
	}
}
