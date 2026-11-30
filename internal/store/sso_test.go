package store

import (
	"context"
	"errors"
	"testing"
	"time"

	"hs-adm/internal/brtime"
)

func TestSSOEncontraLinhaDaSolucaoPeloToken(t *testing.T) {
	ctx := context.Background()
	pg := newPG(t)
	baseSSO(t, pg)

	insereAcesso(t, pg, acessoLinha{
		id: 1, sol: 1, grupo: 7, usu: 10, emp: 9, filial: 2,
		data: "2026-10-26", hora: 100000, token: "token-valido", usado: 1,
	})
	insereAcesso(t, pg, acessoLinha{
		id: 4, sol: 2, grupo: 7, usu: 10, emp: 8, filial: 1,
		data: "2026-10-26", hora: 100000, token: "token-valido", usado: 0,
	})

	got, err := pg.BuscarSessaoSSO(ctx, " token-valido ")
	if err != nil {
		t.Fatal(err)
	}
	if got.ID != 1 || got.IDUsu != 10 || got.Email != "Ana@Example.com" {
		t.Fatalf("%+v", got)
	}
}

func TestSSOOutraSolucao(t *testing.T) {
	ctx := context.Background()
	pg := newPG(t)
	baseSSO(t, pg)
	insereAcesso(t, pg, acessoLinha{
		id: 4, sol: 2, grupo: 7, usu: 10, emp: 9, filial: 2,
		data: "2026-10-26", hora: 100000, token: "token-outra", usado: 0,
	})
	_, err := pg.BuscarSessaoSSO(ctx, "token-outra")
	if !errors.Is(err, ErrSSONaoEncontrado) {
		t.Fatalf("outra solução = %v", err)
	}
}

func TestSSOExigeAutorizacaoAdministrativa(t *testing.T) {
	ctx := context.Background()
	pg := newPG(t)
	baseSSO(t, pg)
	insereAcesso(t, pg, acessoLinha{
		id: 5, sol: 1, grupo: 7, usu: 11, emp: 8, filial: 1,
		data: "2026-10-26", hora: 100000, token: "token-vinculo-antigo", usado: 0,
	})
	if _, err := pg.BuscarSessaoSSO(ctx, "token-vinculo-antigo"); !errors.Is(err, ErrSSONaoEncontrado) {
		t.Fatalf("usuário com vínculo antigo = %v", err)
	}
}

func TestSSOTokenAmbiguoMesmoComUmaUnicaContaAutorizada(t *testing.T) {
	ctx := context.Background()
	pg := newPG(t)
	baseSSO(t, pg)
	for _, idUsuario := range []int64{10, 11} {
		insereAcesso(t, pg, acessoLinha{
			id: idUsuario, sol: 1, grupo: 7, usu: idUsuario, emp: 8, filial: 1,
			data: "2026-10-26", hora: 100000, token: "token-ambiguo", usado: 0,
		})
	}
	if _, err := pg.BuscarSessaoSSO(ctx, "token-ambiguo"); !errors.Is(err, ErrSSONaoEncontrado) {
		t.Fatalf("token ambíguo = %v", err)
	}
}

func TestSSOTokenDesconhecido(t *testing.T) {
	ctx := context.Background()
	pg := newPG(t)
	baseSSO(t, pg)
	_, err := pg.BuscarSessaoSSO(ctx, "nao-existe")
	if !errors.Is(err, ErrSSONaoEncontrado) {
		t.Fatalf("ausente = %v", err)
	}
	_, err = pg.BuscarSessaoSSO(ctx, "   ")
	if !errors.Is(err, ErrSSONaoEncontrado) {
		t.Fatalf("vazio = %v", err)
	}
}

func TestSSORegistraSaida(t *testing.T) {
	ctx := context.Background()
	pg := newPG(t)
	baseSSO(t, pg)
	insereAcesso(t, pg, acessoLinha{
		id: 8, sol: 1, grupo: 7, usu: 10, emp: 9, filial: 2,
		data: "2026-10-26", hora: 100000, token: "token-saida", usado: 1,
	})
	quando := time.Date(2026, 10, 26, 18, 7, 8, 0, brtime.SaoPaulo)
	if err := pg.RegistrarSaidaSSO(ctx, 8, quando); err != nil {
		t.Fatal(err)
	}
	var data time.Time
	var hora int
	if err := pg.pool.QueryRow(ctx, `SELECT sg07dtsaida, sg07hhsaida::int FROM tbsg07_mov_acesso WHERE sg07id = 8`).Scan(&data, &hora); err != nil {
		t.Fatal(err)
	}
	if data.UTC().Format("2006-01-02") != "2026-10-26" || hora != 180708 {
		t.Fatalf("saída = %s %d", data.UTC().Format("2006-01-02"), hora)
	}
}

type acessoLinha struct {
	id, sol, grupo, usu, emp, filial int64
	data                             string
	hora, usado                      int
	token                            string
}

func baseSSO(t *testing.T, pg *PG) {
	t.Helper()
	clean(t, pg)
	ctx := context.Background()
	if _, err := pg.pool.Exec(ctx, `
		INSERT INTO tbsg20_solucao (sg20id_sol, sg20descr_sol) VALUES
			(1, 'HS/ADM   '),
			(2, 'OUTRA')`); err != nil {
		t.Fatal(err)
	}
	if _, err := pg.pool.Exec(ctx, `
		INSERT INTO tbsg23_login (sg23id_usu, sg23email, sg23senha) VALUES
			(10, 'Ana@Example.com', 'hash'),
			(11, 'sem@example.com', 'hash')`); err != nil {
		t.Fatal(err)
	}
	if _, err := pg.pool.Exec(ctx, `
		INSERT INTO tbsg_adm_usuario (id_usuario) VALUES (10)`); err != nil {
		t.Fatal(err)
	}
	if _, err := pg.pool.Exec(ctx, `
		INSERT INTO tbsg24_login_usu
			(sg24id_reg, sg24id_usu, sg24id_sol, sg24id_grupo, sg24codemp, sg24filial, sg24padrao)
		VALUES (1, 11, 1, 7, 8, 1, 1)`); err != nil {
		t.Fatal(err)
	}
}

func insereAcesso(t *testing.T, pg *PG, l acessoLinha) {
	t.Helper()
	_, err := pg.pool.Exec(context.Background(), `
		INSERT INTO tbsg07_mov_acesso (
			sg07id, sg07id_sol, sg07id_grupo, sg07id_usu, sg07codemp, sg07filial,
			sg07dtacess, sg07hhacess, sg07token, sg07token_usado)
		VALUES ($1, $2, $3, $4, $5, $6, $7::date, $8, $9, $10)`,
		l.id, l.sol, l.grupo, l.usu, l.emp, l.filial, l.data, l.hora, l.token, l.usado)
	if err != nil {
		t.Fatal(err)
	}
}
