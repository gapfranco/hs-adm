package store

import (
	"context"
	"errors"
	"testing"

	"github.com/jackc/pgx/v5"
)

func semearAcessos(t *testing.T, pg *PG) Acesso {
	t.Helper()
	ctx := context.Background()
	for _, sql := range []string{
		`INSERT INTO tbsg13_grupo_empresa VALUES (1, 'Grupo Um'), (2, 'Grupo Dois')`,
		`INSERT INTO tbca07_empresa (ca07id_reg, ca07id_grupo, ca07codemp, ca07desemp) VALUES
			(1, 1, 10, 'Empresa 10'), (2, 2, 10, 'Outra empresa 10'), (3, 2, 20, 'Empresa 20')`,
		`INSERT INTO tbca22_filial (ca22id_reg, ca22id_grupo, ca22codemp, ca22local, ca22deslocal) VALUES
			(1, 1, 10, 0, 'Matriz'), (2, 2, 20, 1, 'Filial 1')`,
		`INSERT INTO tbsg20_solucao (sg20id_sol, sg20descr_sol) VALUES (1, 'Financeiro'), (2, 'Estoque')`,
		`INSERT INTO tbsg14_perfil (sg14id_reg, sg14descr, sg14id_sol) VALUES (1, 'Contas', 1), (2, 'Depósito', 2)`,
		`INSERT INTO tbsg02_aplicacao (sg02id_reg, sg02codpro, sg02despro, sg02id_perfil) VALUES
			(31, 'FIN001', 'Contas a pagar', 1), (32, 'EST001', 'Saldo', 2), (33, NULL, 'Sem código', 1), (34, '', 'Código vazio', 2)`,
		`INSERT INTO tbsg01_usuario (sg01email, sg01id_grupo, sg01id_usu, sg01desusu_r) VALUES
			('ana@example.com', 1, 100, 'ANA'), ('beto@example.com', 2, 100, ''), ('caio@example.com', 2, 101, 'CAIO')`,
	} {
		if _, err := pg.pool.Exec(ctx, sql); err != nil {
			t.Fatal(err)
		}
	}
	return Acesso{Grupo: 1, Empresa: 10, Filial: 0, Solucao: 1, Perfil: 1, Aplicacao: "FIN001", Usuario: 100}
}

func TestManutencaoDeAcessos(t *testing.T) {
	pg := newPG(t)
	clean(t, pg)
	ctx := context.Background()
	a := semearAcessos(t, pg)

	ref, err := pg.ValidarAcesso(ctx, a)
	if err != nil || ref != (ReferenciasAcesso{true, true, true, true, true, true, true}) {
		t.Fatalf("referências válidas = %+v, %v", ref, err)
	}

	a.Consulta, a.Super = true, true
	a.ID, err = pg.IncluirAcesso(ctx, a)
	if err != nil || a.ID <= 0 {
		t.Fatalf("inclusão = %d, %v", a.ID, err)
	}
	var super, inclusao, consulta int
	if err := pg.pool.QueryRow(ctx, `SELECT sg15super, sg15inclusao, sg15consulta
        FROM tbsg15_painel_aplic WHERE sg15id_reg = $1`, a.ID).Scan(&super, &inclusao, &consulta); err != nil {
		t.Fatal(err)
	}
	if super != 1 || inclusao != 0 || consulta != 1 {
		t.Fatalf("flags gravadas = super %d, inclusão %d, consulta %d; esperado 1, 0, 1", super, inclusao, consulta)
	}

	lido, err := pg.BuscarAcesso(ctx, a.ID)
	if err != nil || lido != a {
		t.Fatalf("busca = %+v, %v; esperado %+v", lido, err, a)
	}

	lista, err := pg.ListarAcessos(ctx, FiltroAcesso{}, 10, 0)
	if err != nil || len(lista) != 1 {
		t.Fatalf("lista = %+v, %v", lista, err)
	}
	l := lista[0]
	if l.GrupoDesc != "Grupo Um" || l.EmpresaDesc != "Empresa 10" || l.FilialDesc != "Matriz" ||
		l.SolucaoDesc != "Financeiro" || l.PerfilDesc != "Contas" || l.AplicacaoDesc != "Contas a pagar" ||
		l.UsuarioDesc != "ANA" || !l.Super {
		t.Fatalf("linha do grid = %+v", l)
	}

	duplicado := a
	duplicado.ID = 0
	if existe, err := pg.ExisteAcesso(ctx, duplicado); err != nil || !existe {
		t.Fatalf("duplicado = %v, %v", existe, err)
	}
	if existe, err := pg.ExisteAcesso(ctx, a); err != nil || existe {
		t.Fatalf("o próprio registro não é duplicado: %v, %v", existe, err)
	}

	a.Super, a.Consulta, a.Alteracao = false, false, true
	if err := pg.AlterarAcesso(ctx, a); err != nil {
		t.Fatal(err)
	}
	if lido, _ := pg.BuscarAcesso(ctx, a.ID); lido != a {
		t.Fatalf("após alterar = %+v, esperado %+v", lido, a)
	}

	if err := pg.ExcluirAcesso(ctx, a.ID); err != nil {
		t.Fatal(err)
	}
	if err := pg.ExcluirAcesso(ctx, a.ID); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("exclusão repetida = %v", err)
	}
	if err := pg.AlterarAcesso(ctx, a); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("alteração de registro excluído = %v", err)
	}
}

func TestValidarAcessoExigePertencimentoEmCadaNivel(t *testing.T) {
	pg := newPG(t)
	clean(t, pg)
	ctx := context.Background()
	base := semearAcessos(t, pg)

	casos := []struct {
		nome  string
		muda  func(*Acesso)
		falta func(ReferenciasAcesso) bool
	}{
		{"empresa de outro grupo", func(a *Acesso) { a.Empresa = 20 }, func(r ReferenciasAcesso) bool { return r.Empresa }},
		{"filial de outra empresa", func(a *Acesso) { a.Filial = 1 }, func(r ReferenciasAcesso) bool { return r.Filial }},
		{"perfil de outra solução", func(a *Acesso) { a.Solucao = 2 }, func(r ReferenciasAcesso) bool { return r.Perfil }},
		{"aplicação de outro perfil", func(a *Acesso) { a.Aplicacao = "EST001" }, func(r ReferenciasAcesso) bool { return r.Aplicacao }},
		{"usuário de outro grupo", func(a *Acesso) { a.Usuario = 101 }, func(r ReferenciasAcesso) bool { return r.Usuario }},
		{"grupo inexistente", func(a *Acesso) { a.Grupo = 9 }, func(r ReferenciasAcesso) bool { return r.Grupo }},
		{"solução inexistente", func(a *Acesso) { a.Solucao = 9 }, func(r ReferenciasAcesso) bool { return r.Solucao }},
	}
	for _, c := range casos {
		a := base
		c.muda(&a)
		ref, err := pg.ValidarAcesso(ctx, a)
		if err != nil || c.falta(ref) {
			t.Errorf("%s: referências = %+v, %v; o nível deveria ser recusado", c.nome, ref, err)
		}
	}
}

func TestOpcoesAcessoUsaDescricaoOuEmailDoUsuario(t *testing.T) {
	pg := newPG(t)
	clean(t, pg)
	semearAcessos(t, pg)

	o, err := pg.OpcoesAcesso(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(o.Grupos) != 2 || len(o.Empresas) != 3 || len(o.Filiais) != 2 || len(o.Solucoes) != 2 ||
		len(o.Perfis) != 2 || len(o.Aplicacoes) != 4 || len(o.Usuarios) != 3 {
		t.Fatalf("opções = %+v", o)
	}
	if o.Usuarios[1] != (OpcaoUsuario{Grupo: 2, ID: 100, Descricao: "beto@example.com"}) {
		t.Fatalf("usuário sem nome reduzido = %+v", o.Usuarios[1])
	}
}

func TestListarAcessosPagina(t *testing.T) {
	pg := newPG(t)
	clean(t, pg)
	ctx := context.Background()
	a := semearAcessos(t, pg)
	for i := range 4 {
		a.Filial = int32(i)
		if _, err := pg.IncluirAcesso(ctx, a); err != nil {
			t.Fatal(err)
		}
	}
	lista, err := pg.ListarAcessos(ctx, FiltroAcesso{}, 3, 3)
	if err != nil || len(lista) != 1 {
		t.Fatalf("segunda página = %+v, %v", lista, err)
	}
}

func TestAplicacaoSemCodigoUsaOIDComoChave(t *testing.T) {
	pg := newPG(t)
	clean(t, pg)
	ctx := context.Background()
	a := semearAcessos(t, pg)

	o, err := pg.OpcoesAcesso(ctx)
	if err != nil {
		t.Fatal(err)
	}
	chaves := map[OpcaoAplicacao]bool{}
	for _, ap := range o.Aplicacoes {
		chaves[ap] = true
	}
	for _, esperada := range []OpcaoAplicacao{
		{Codigo: "FIN001", Perfil: 1, Descricao: "Contas a pagar"},
		{Codigo: "33", Perfil: 1, Descricao: "Sem código"},
		{Codigo: "EST001", Perfil: 2, Descricao: "Saldo"},
		{Codigo: "34", Perfil: 2, Descricao: "Código vazio"},
	} {
		if !chaves[esperada] {
			t.Errorf("opções sem %+v: %+v", esperada, o.Aplicacoes)
		}
	}

	a.Aplicacao = "33"
	if ref, err := pg.ValidarAcesso(ctx, a); err != nil || !ref.Aplicacao {
		t.Fatalf("aplicação sem código no perfil certo = %+v, %v", ref, err)
	}
	a.Perfil, a.Solucao = 2, 2
	if ref, err := pg.ValidarAcesso(ctx, a); err != nil || ref.Aplicacao {
		t.Fatalf("aplicação sem código em outro perfil deve ser recusada: %+v, %v", ref, err)
	}

	a.Perfil, a.Solucao = 1, 1
	a.ID, err = pg.IncluirAcesso(ctx, a)
	if err != nil {
		t.Fatal(err)
	}
	lista, err := pg.ListarAcessos(ctx, FiltroAcesso{}, 10, 0)
	if err != nil || len(lista) != 1 || lista[0].Aplicacao != "33" || lista[0].AplicacaoDesc != "Sem código" {
		t.Fatalf("grid com aplicação sem código = %+v, %v", lista, err)
	}
}

func TestListarAcessosComFiltros(t *testing.T) {
	pg := newPG(t)
	clean(t, pg)
	ctx := context.Background()
	base := semearAcessos(t, pg)

	ids := map[string]int64{}
	for nome, a := range map[string]Acesso{
		"A": base,
		"B": {Grupo: 2, Empresa: 10, Filial: 0, Solucao: 1, Perfil: 1, Aplicacao: "FIN001", Usuario: 100},
		"C": {Grupo: 2, Empresa: 20, Filial: 1, Solucao: 2, Perfil: 2, Aplicacao: "EST001", Usuario: 101},
		"D": {Grupo: 2, Empresa: 20, Filial: 1, Solucao: 1, Perfil: 1, Aplicacao: "FIN001", Usuario: 100},
	} {
		id, err := pg.IncluirAcesso(ctx, a)
		if err != nil {
			t.Fatal(err)
		}
		ids[nome] = id
	}
	n := func(v int32) *int32 { return &v }
	nomes := func(lista []AcessoLinha) string {
		var out string
		for _, l := range lista {
			for nome, id := range ids {
				if l.ID == id {
					out += nome
				}
			}
		}
		return out
	}
	ordenado := func(s string) string {
		b := []byte(s)
		for i := range b {
			for j := i + 1; j < len(b); j++ {
				if b[j] < b[i] {
					b[i], b[j] = b[j], b[i]
				}
			}
		}
		return string(b)
	}

	casos := []struct {
		nome     string
		filtro   FiltroAcesso
		esperado string
	}{
		{"sem filtro", FiltroAcesso{}, "ABCD"},
		{"grupo", FiltroAcesso{Grupo: n(2)}, "BCD"},
		{"empresa", FiltroAcesso{Empresa: n(10)}, "AB"},
		{"filial", FiltroAcesso{Filial: n(1)}, "CD"},
		{"filial zero", FiltroAcesso{Filial: n(0)}, "AB"},
		{"solução", FiltroAcesso{Solucao: n(2)}, "C"},
		{"perfil", FiltroAcesso{Perfil: n(1)}, "ABD"},
		{"grupo e empresa", FiltroAcesso{Grupo: n(2), Empresa: n(10)}, "B"},
		{"grupo, empresa e filial", FiltroAcesso{Grupo: n(2), Empresa: n(20), Filial: n(1)}, "CD"},
		{"grupo e solução", FiltroAcesso{Grupo: n(2), Solucao: n(1)}, "BD"},
		{"solução e perfil", FiltroAcesso{Solucao: n(1), Perfil: n(1)}, "ABD"},
		{"todos os cinco", FiltroAcesso{Grupo: n(2), Empresa: n(20), Filial: n(1), Solucao: n(2), Perfil: n(2)}, "C"},
		{"sem resultado", FiltroAcesso{Grupo: n(1), Solucao: n(2)}, ""},
		{"código inexistente", FiltroAcesso{Grupo: n(99)}, ""},
	}
	for _, c := range casos {
		lista, err := pg.ListarAcessos(ctx, c.filtro, 10, 0)
		if err != nil || ordenado(nomes(lista)) != c.esperado {
			t.Errorf("%s: registros = %q, %v; esperado %q", c.nome, ordenado(nomes(lista)), err, c.esperado)
		}
	}

	filtro := FiltroAcesso{Grupo: n(2)}
	primeira, err := pg.ListarAcessos(ctx, filtro, 2, 0)
	if err != nil || len(primeira) != 2 {
		t.Fatalf("primeira página filtrada = %+v, %v", primeira, err)
	}
	segunda, err := pg.ListarAcessos(ctx, filtro, 2, 2)
	if err != nil || len(segunda) != 1 || segunda[0].Grupo != 2 {
		t.Fatalf("segunda página filtrada = %+v, %v", segunda, err)
	}
	completa, err := pg.ListarAcessos(ctx, filtro, 10, 0)
	if err != nil || len(completa) != 3 || completa[1].ID != primeira[1].ID || completa[2].ID != segunda[0].ID {
		t.Errorf("a página 2 deve continuar a página 1: %+v, %+v, %+v, %v", primeira, segunda, completa, err)
	}
}

func TestListarAcessosOrdenaPorDescricaoDeCadaChave(t *testing.T) {
	pg := newPG(t)
	clean(t, pg)
	ctx := context.Background()
	semearAcessos(t, pg)
	for _, sql := range []string{
		`UPDATE tbsg20_solucao SET sg20descr_sol = 'financeiro' WHERE sg20id_sol = 1`,
		`UPDATE tbsg20_solucao SET sg20descr_sol = 'Zebra' WHERE sg20id_sol = 2`,
	} {
		if _, err := pg.pool.Exec(ctx, sql); err != nil {
			t.Fatal(err)
		}
	}

	ids := map[int64]string{}
	for nome, a := range map[string]Acesso{
		"A": {Grupo: 1, Empresa: 10, Filial: 0, Solucao: 1, Perfil: 1, Aplicacao: "FIN001", Usuario: 100},
		"B": {Grupo: 2, Empresa: 10, Filial: 0, Solucao: 1, Perfil: 1, Aplicacao: "FIN001", Usuario: 100},
		"C": {Grupo: 2, Empresa: 20, Filial: 1, Solucao: 2, Perfil: 2, Aplicacao: "EST001", Usuario: 101},
		"D": {Grupo: 2, Empresa: 20, Filial: 1, Solucao: 1, Perfil: 1, Aplicacao: "FIN001", Usuario: 100},
		"E": {Grupo: 2, Empresa: 20, Filial: 1, Solucao: 1, Perfil: 1, Aplicacao: "33", Usuario: 100},
		"F": {Grupo: 2, Empresa: 20, Filial: 1, Solucao: 1, Perfil: 1, Aplicacao: "FIN001", Usuario: 101},
	} {
		id, err := pg.IncluirAcesso(ctx, a)
		if err != nil {
			t.Fatal(err)
		}
		ids[id] = nome
	}
	ordem := func(f FiltroAcesso, limite int, desloc int64) string {
		lista, err := pg.ListarAcessos(ctx, f, limite, desloc)
		if err != nil {
			t.Fatal(err)
		}
		var out string
		for _, l := range lista {
			out += ids[l.ID]
		}
		return out
	}
	n := func(v int32) *int32 { return &v }

	// Grupo Dois antes de Grupo Um (alfabético, não pelo código); "Empresa 20"
	// antes de "Outra empresa 10"; "financeiro" (minúsculo) antes de "Zebra";
	// por aplicação, "Contas a pagar" antes de "Sem código"; por usuário,
	// beto@example.com antes de CAIO.
	if got := ordem(FiltroAcesso{}, 10, 0); got != "DFECBA" {
		t.Fatalf("ordem alfabética = %q, esperado DFECBA", got)
	}
	if got := ordem(FiltroAcesso{Solucao: n(1)}, 10, 0); got != "DFEBA" {
		t.Errorf("ordem com filtro = %q, esperado DFEBA", got)
	}

	for _, f := range []FiltroAcesso{{}, {Grupo: n(2)}, {Solucao: n(1)}} {
		completa := ordem(f, 10, 0)
		var paginas string
		for desloc := int64(0); desloc < int64(len(completa)); desloc += 2 {
			paginas += ordem(f, 2, desloc)
		}
		if paginas != completa {
			t.Errorf("filtro %+v: páginas de 2 = %q, lista completa = %q", f, paginas, completa)
		}
	}

	// Sem descrição, vale o código: a empresa 10 do grupo 2 passa à frente.
	if _, err := pg.pool.Exec(ctx, `UPDATE tbca07_empresa SET ca07desemp = NULL WHERE ca07id_grupo = 2 AND ca07codemp = 10`); err != nil {
		t.Fatal(err)
	}
	if got := ordem(FiltroAcesso{}, 10, 0); got != "BDFECA" {
		t.Errorf("ordem com descrição nula = %q, esperado BDFECA", got)
	}
}

func TestListarAcessosPaginaDeSeisComFiltro(t *testing.T) {
	pg := newPG(t)
	clean(t, pg)
	ctx := context.Background()
	a := semearAcessos(t, pg)
	for i := range 14 {
		g := a
		g.Grupo, g.Empresa, g.Usuario, g.Filial = 2, 20, 101, int32(i)
		if _, err := pg.IncluirAcesso(ctx, g); err != nil {
			t.Fatal(err)
		}
	}
	for i := range 3 {
		u := a
		u.Filial = int32(i)
		if _, err := pg.IncluirAcesso(ctx, u); err != nil {
			t.Fatal(err)
		}
	}
	grupo := int32(2)
	filtro := FiltroAcesso{Grupo: &grupo}

	// O handler pede 6+1 registros para saber se há próxima página.
	var vistos []int64
	for pagina, esperados := range []int{7, 7, 2} {
		lista, err := pg.ListarAcessos(ctx, filtro, 7, int64(pagina*6))
		if err != nil || len(lista) != esperados {
			t.Fatalf("página %d filtrada = %d registros, %v; esperado %d", pagina+1, len(lista), err, esperados)
		}
		for _, l := range lista[:min(6, len(lista))] {
			if l.Grupo != 2 {
				t.Errorf("página %d trouxe o grupo %d", pagina+1, l.Grupo)
			}
			vistos = append(vistos, l.ID)
		}
	}
	completa, err := pg.ListarAcessos(ctx, filtro, 50, 0)
	if err != nil || len(completa) != 14 || len(vistos) != 14 {
		t.Fatalf("lista completa = %d, páginas somam %d, %v", len(completa), len(vistos), err)
	}
	for i, l := range completa {
		if vistos[i] != l.ID {
			t.Fatalf("posição %d: páginas de 6 = %d, lista completa = %d; a página seguinte deve continuar a anterior", i, vistos[i], l.ID)
		}
	}

	todos, err := pg.ListarAcessos(ctx, FiltroAcesso{}, 7, 12)
	if err != nil || len(todos) != 5 {
		t.Fatalf("sem filtro, página 3 de 6 (17 registros) = %d, %v; esperado 5", len(todos), err)
	}
}

func TestContarAcessosComOsMesmosFiltrosDaListagem(t *testing.T) {
	pg := newPG(t)
	clean(t, pg)
	ctx := context.Background()
	base := semearAcessos(t, pg)

	if total, err := pg.ContarAcessos(ctx, FiltroAcesso{}); err != nil || total != 0 {
		t.Fatalf("contagem sem registros = %d, %v", total, err)
	}
	for _, a := range []Acesso{
		base,
		{Grupo: 2, Empresa: 10, Filial: 0, Solucao: 1, Perfil: 1, Aplicacao: "FIN001", Usuario: 100},
		{Grupo: 2, Empresa: 20, Filial: 1, Solucao: 2, Perfil: 2, Aplicacao: "EST001", Usuario: 101},
		{Grupo: 2, Empresa: 20, Filial: 1, Solucao: 1, Perfil: 1, Aplicacao: "FIN001", Usuario: 100},
		{Grupo: 2, Empresa: 20, Filial: 1, Solucao: 1, Perfil: 1, Aplicacao: "33", Usuario: 100},
		{Grupo: 2, Empresa: 20, Filial: 1, Solucao: 1, Perfil: 1, Aplicacao: "FIN001", Usuario: 101},
	} {
		if _, err := pg.IncluirAcesso(ctx, a); err != nil {
			t.Fatal(err)
		}
	}
	n := func(v int32) *int32 { return &v }
	casos := []struct {
		nome   string
		filtro FiltroAcesso
		total  int64
	}{
		{"sem filtro", FiltroAcesso{}, 6},
		{"grupo", FiltroAcesso{Grupo: n(2)}, 5},
		{"empresa", FiltroAcesso{Empresa: n(10)}, 2},
		{"filial", FiltroAcesso{Filial: n(1)}, 4},
		{"filial zero", FiltroAcesso{Filial: n(0)}, 2},
		{"solução", FiltroAcesso{Solucao: n(2)}, 1},
		{"perfil", FiltroAcesso{Perfil: n(1)}, 5},
		{"grupo e empresa", FiltroAcesso{Grupo: n(2), Empresa: n(20)}, 4},
		{"grupo, solução e perfil", FiltroAcesso{Grupo: n(2), Solucao: n(1), Perfil: n(1)}, 4},
		{"todos os cinco", FiltroAcesso{Grupo: n(2), Empresa: n(20), Filial: n(1), Solucao: n(2), Perfil: n(2)}, 1},
		{"sem resultado", FiltroAcesso{Grupo: n(1), Solucao: n(2)}, 0},
	}
	for _, c := range casos {
		total, err := pg.ContarAcessos(ctx, c.filtro)
		if err != nil || total != c.total {
			t.Errorf("%s: contagem = %d, %v; esperado %d", c.nome, total, err, c.total)
		}
		lista, err := pg.ListarAcessos(ctx, c.filtro, 100, 0)
		if err != nil || int64(len(lista)) != total {
			t.Errorf("%s: a listagem tem %d linhas, %v, e a contagem %d", c.nome, len(lista), err, total)
		}
	}
}
