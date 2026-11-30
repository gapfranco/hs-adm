package store

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
)

func TestListarMenu(t *testing.T) {
	ctx := context.Background()
	pg := newPG(t)
	clean(t, pg)
	if _, err := pg.pool.Exec(ctx, `
		INSERT INTO tbsg20_solucao (sg20id_sol, sg20descr_sol)
		VALUES (1, 'HS/ADM   '), (2, 'HS/FINANC');
		INSERT INTO tbsg14_perfil (sg14id_reg, sg14descr, sg14id_sol, sg14modulo)
		VALUES (10, 'Z - Consultas', 1, 'A'), (20, ' A - Gestão ', 1, 'B'), (30, 'Vazio', 1, NULL),
		       (40, 'Outra solução', 2, NULL), (50, 'Legado', NULL, NULL), (60, 'Rota inválida', 1, NULL),
		       (70, 'M - Operações', 1, 'A'), (80, 'A - Sem módulo', 1, NULL);
		INSERT INTO tbsg02_aplicacao (sg02id_reg, sg02id_perfil, sg02despro, sg02rota_web, sg02habilitado)
		VALUES (1, 10, 'Relatórios', '/relatorios', 1), (2, 20, 'Z - Horários', '/horarios', 1),
		       (3, 20, ' A - Acessos ', ' /acessos ', 1), (4, 20, 'Desabilitada', NULL, 0),
		       (5, 20, 'Sem rota', NULL, 1), (6, 20, 'Sem situação', '/sem-situacao', NULL),
		       (7, 20, NULL, '/sem-nome', 1), (8, 20, ' ', '/nome-em-branco', 1),
		       (9, 40, 'Externa', NULL, 1), (10, 50, 'Vínculo legado', '/legado', 1),
		       (11, 60, 'Inválida', '//example.com', 1), (12, NULL, 'Aplicação legada', NULL, 1),
		       (13, 20, 'Rota em branco', '   ', 1), (14, 70, 'Operações', '/operacoes', 1),
		       (15, 80, 'Consulta geral', '/consulta-geral', 1);
		UPDATE tbsg02_aplicacao SET sg02nivel = 1 WHERE sg02id_reg IN (2, 13);
		UPDATE tbsg02_aplicacao SET sg02nivel = 2 WHERE sg02id_reg = 3;
	`); err != nil {
		t.Fatal(err)
	}
	menu, err := pg.ListarMenu(ctx, SolucaoHSADM)
	if err != nil {
		t.Fatal(err)
	}
	quer := []PerfilMenu{
		{Nome: "M - Operações", Aplicacoes: []AplicacaoMenu{{ID: 14, Nome: "Operações", Rota: "/operacoes"}}},
		{Nome: "Z - Consultas", Aplicacoes: []AplicacaoMenu{{ID: 1, Nome: "Relatórios", Rota: "/relatorios"}}},
		{Nome: "A - Gestão", Aplicacoes: []AplicacaoMenu{
			{ID: 13, Nome: "Rota em branco"},
			{ID: 2, Nome: "Z - Horários", Rota: "/horarios"},
			{ID: 3, Nome: "A - Acessos", Rota: "/acessos"},
			{ID: 5, Nome: "Sem rota"},
		}},
		{Nome: "A - Sem módulo", Aplicacoes: []AplicacaoMenu{{ID: 15, Nome: "Consulta geral", Rota: "/consulta-geral"}}},
	}
	if !reflect.DeepEqual(menu, quer) {
		t.Fatalf("menu = %#v, esperado %#v", menu, quer)
	}
	for id, esperado := range map[int64]string{5: "Sem rota", 13: "Rota em branco"} {
		nome, err := pg.BuscarAplicacaoSemRota(ctx, SolucaoHSADM, id)
		if err != nil || nome != esperado {
			t.Errorf("aplicação %d = %q, %v; esperado %q", id, nome, err, esperado)
		}
	}
	for _, id := range []int64{3, 4, 9, 11, 12, 99} {
		if _, err := pg.BuscarAplicacaoSemRota(ctx, SolucaoHSADM, id); !errors.Is(err, ErrAplicacaoNaoEncontrada) {
			t.Errorf("aplicação %d: esperado erro de aplicação não encontrada, obtido %v", id, err)
		}
	}
	for _, stmt := range []string{
		`INSERT INTO tbsg14_perfil (sg14descr, sg14id_sol) VALUES ('Órfão', 9999)`,
		`INSERT INTO tbsg02_aplicacao (sg02id_reg, sg02id_perfil) VALUES (100, 9999)`,
		`DELETE FROM tbsg20_solucao WHERE sg20id_sol = 1`,
		`DELETE FROM tbsg14_perfil WHERE sg14id_reg = 20`,
	} {
		_, err := pg.pool.Exec(ctx, stmt)
		var pgErr *pgconn.PgError
		if !errors.As(err, &pgErr) || pgErr.Code != "23503" {
			t.Errorf("%s: esperado erro de FK, obtido %v", stmt, err)
		}
	}
}

func TestRotaMenu(t *testing.T) {
	for _, rota := range []string{"", "acessos", "https://example.com/a", "//example.com", "/%2fexample.com", `/\example.com`, `/ %5cexample.com`, "/%5cexample.com", "/%0d%0a/a", "/a/../b", "/a?x=1", "/a#b"} {
		if got, ok := NormalizarRotaWeb(rota); ok {
			t.Errorf("rota %q aceita como %q", rota, got)
		}
	}
	for rota, quer := range map[string]string{"/": "/", "/acessos": "/acessos", "/horarios/": "/horarios/", "/relatórios": "/relat%C3%B3rios"} {
		if got, ok := NormalizarRotaWeb(rota); !ok || got != quer {
			t.Errorf("rota %q = %q, %t, esperado %q", rota, got, ok, quer)
		}
	}
}
