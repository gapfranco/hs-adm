package store

import (
	"context"
	"errors"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

func TestManutencaoDeSolucoesEPerfis(t *testing.T) {
	pg := newPG(t)
	clean(t, pg)
	ctx := context.Background()

	solucao := SolucaoCadastro{
		Descricao: "Relatórios", Tipo: "1",
		Link: "/relatorios", Observacao: "Uso interno",
	}
	var err error
	solucao.ID, err = pg.IncluirSolucao(ctx, solucao)
	if err != nil || solucao.ID <= 0 {
		t.Fatalf("incluir solução = %d, %v", solucao.ID, err)
	}
	outraID, err := pg.IncluirSolucao(ctx, SolucaoCadastro{Descricao: "Outra solução"})
	if err != nil {
		t.Fatal(err)
	}
	got, err := pg.BuscarSolucaoCadastro(ctx, solucao.ID)
	if err != nil || got != solucao {
		t.Fatalf("buscar solução = %+v, %v", got, err)
	}
	solucao.Observacao, solucao.Link = "", "/relatorios/novos"
	if err := pg.AlterarSolucao(ctx, solucao); err != nil {
		t.Fatal(err)
	}
	solucoes, err := pg.ListarSolucoes(ctx, 1, 0)
	if err != nil || len(solucoes) != 1 || solucoes[0] != solucao {
		t.Fatalf("primeira página de soluções = %+v, %v", solucoes, err)
	}
	solucoes, err = pg.ListarSolucoes(ctx, 1, 1)
	if err != nil || len(solucoes) != 1 || solucoes[0].ID != outraID {
		t.Fatalf("segunda página de soluções = %+v, %v", solucoes, err)
	}

	if _, err := pg.IncluirPerfil(ctx, solucao.ID, PerfilCadastro{Descricao: "Consultas"}); err != nil {
		t.Fatal(err)
	}
	perfis, err := pg.ListarPerfis(ctx, solucao.ID, 15, 0)
	if err != nil || len(perfis) != 1 || perfis[0].Descricao != "Consultas" || perfis[0].ID <= 0 {
		t.Fatalf("perfis da solução = %+v, %v", perfis, err)
	}
	perfil := perfis[0]
	perfil.Descricao, perfil.Modulo = "Consultas de gestão", "Gestão"
	_, err = pg.BuscarPerfil(ctx, outraID, perfil.ID)
	if !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("busca do perfil por outra solução = %v", err)
	}
	if err := pg.AlterarPerfil(ctx, outraID, perfil); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("alteração do perfil por outra solução = %v", err)
	}
	if err := pg.ExcluirPerfil(ctx, outraID, perfil.ID); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("exclusão do perfil por outra solução = %v", err)
	}
	if err := pg.AlterarPerfil(ctx, solucao.ID, perfil); err != nil {
		t.Fatal(err)
	}
	gotPerfil, err := pg.BuscarPerfil(ctx, solucao.ID, perfil.ID)
	if err != nil || gotPerfil != perfil {
		t.Fatalf("buscar perfil alterado = %+v, %v", gotPerfil, err)
	}
	var pgErr *pgconn.PgError
	if err := pg.ExcluirSolucao(ctx, solucao.ID); !errors.As(err, &pgErr) || pgErr.Code != "23503" {
		t.Fatalf("excluir solução com perfil vinculado = %v", err)
	}
	if err := pg.ExcluirPerfil(ctx, solucao.ID, perfil.ID); err != nil {
		t.Fatal(err)
	}
	if err := pg.ExcluirSolucao(ctx, solucao.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := pg.BuscarSolucaoCadastro(ctx, solucao.ID); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("buscar solução excluída = %v", err)
	}
}

func TestCadastroComColunasNumericas(t *testing.T) {
	pg := newPG(t)
	clean(t, pg)
	ctx := context.Background()
	if _, err := pg.pool.Exec(ctx, `ALTER TABLE tbsg14_perfil
        ALTER COLUMN sg14modulo TYPE numeric USING sg14modulo::numeric`); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if _, err := pg.pool.Exec(ctx, `ALTER TABLE tbsg14_perfil ALTER COLUMN sg14modulo TYPE varchar`); err != nil {
			t.Error(err)
		}
	})

	solucao := SolucaoCadastro{Descricao: "Relatórios", Tipo: "12.5"}
	var err error
	solucao.ID, err = pg.IncluirSolucao(ctx, solucao)
	if err != nil {
		t.Fatal(err)
	}
	solucoes, err := pg.ListarSolucoes(ctx, 15, 0)
	if err != nil || len(solucoes) != 1 || solucoes[0] != solucao {
		t.Fatalf("listar soluções = %+v, %v", solucoes, err)
	}
	solucao.Tipo = "0"
	if err := pg.AlterarSolucao(ctx, solucao); err != nil {
		t.Fatal(err)
	}
	got, err := pg.BuscarSolucaoCadastro(ctx, solucao.ID)
	if err != nil || got != solucao {
		t.Fatalf("buscar solução alterada = %+v, %v", got, err)
	}

	if _, err := pg.IncluirPerfil(ctx, solucao.ID, PerfilCadastro{Descricao: "Consultas", Modulo: "2"}); err != nil {
		t.Fatal(err)
	}
	perfis, err := pg.ListarPerfis(ctx, solucao.ID, 15, 0)
	if err != nil || len(perfis) != 1 || perfis[0].Modulo != "2" {
		t.Fatalf("listar perfis = %+v, %v", perfis, err)
	}
	perfil := perfis[0]
	perfil.Modulo = "3"
	if err := pg.AlterarPerfil(ctx, solucao.ID, perfil); err != nil {
		t.Fatal(err)
	}
	gotPerfil, err := pg.BuscarPerfil(ctx, solucao.ID, perfil.ID)
	if err != nil || gotPerfil != perfil {
		t.Fatalf("buscar perfil alterado = %+v, %v", gotPerfil, err)
	}
}
