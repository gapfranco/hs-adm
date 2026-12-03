package store

import (
	"context"
	"errors"
	"testing"

	"github.com/jackc/pgx/v5"
)

func semearAcessos(t *testing.T, pg *PG) {
	t.Helper()
	_, err := pg.pool.Exec(context.Background(), `
		INSERT INTO tbsg13_grupo_empresa VALUES (1, 'Grupo Teste', 'GT'), (2, 'Outro Grupo', 'OG');
		INSERT INTO tbca07_empresa (ca07id_reg, ca07id_grupo, ca07codemp, ca07desemp)
			VALUES (1, 1, 1, 'Matriz Teste'), (2, 1, 2, 'Empresa Dois'), (3, 2, 1, 'Empresa Outro');
		INSERT INTO tbca22_filial (ca22id_reg, ca22id_grupo, ca22codemp, ca22local, ca22deslocal)
			VALUES (1, 1, 1, 1, 'Filial Um'), (2, 1, 2, 1, 'Filial Dois'), (3, 2, 1, 1, 'Filial Outro');
		INSERT INTO tbsg01_usuario (sg01id_reg, sg01codusu, sg01email, sg01id_grupo, sg01id_usu, sg01desusu_r)
			VALUES (1, 1, 'a@exemplo.test', 1, 1, 'Ana'), (2, 2, 'b@exemplo.test', 1, 2, 'Bruno'),
			       (3, 3, 'c@exemplo.test', 2, 1, 'Carla');
		INSERT INTO tbsg20_solucao (sg20descr_sol) VALUES ('ERP Teste'), ('Outra Solução');
		INSERT INTO tbsg14_perfil (sg14descr, sg14id_sol) VALUES ('Financeiro', 1), ('Gestão', 2);
		INSERT INTO tbsg02_aplicacao (sg02codpro, sg02despro, sg02nivel, sg02id_perfil)
			VALUES ('APP_A', 'Aplicação A', 3, 1), ('APP_B', 'Aplicação B', 5, 2)`)
	if err != nil {
		t.Fatal(err)
	}
}

func acessoBase() Acesso {
	return Acesso{
		Grupo: 1, Empresa: 1, Filial: 1, Usuario: 1, Perfil: 1, Aplicacao: "APP_A",
		Solucao: 1, Nivel: 3, Consulta: true,
	}
}

func TestResolverAcessoValidaChavesEDeriva(t *testing.T) {
	pg := newPG(t)
	clean(t, pg)
	semearAcessos(t, pg)
	ctx := context.Background()

	ref, err := pg.ResolverAcesso(ctx, acessoBase())
	if err != nil {
		t.Fatal(err)
	}
	if !ref.Grupo || !ref.Empresa || !ref.Filial || !ref.Usuario || !ref.Perfil || !ref.Aplicacao ||
		ref.Solucao != 1 || ref.Nivel != 3 {
		t.Fatalf("referências = %+v", ref)
	}

	invalido := acessoBase()
	invalido.Grupo, invalido.Empresa, invalido.Filial, invalido.Usuario, invalido.Perfil = 9, 9, 9, 9, 9
	invalido.Aplicacao = "APP_B"
	ref, err = pg.ResolverAcesso(ctx, invalido)
	if err != nil {
		t.Fatal(err)
	}
	if ref.Grupo || ref.Empresa || ref.Filial || ref.Usuario || ref.Perfil || ref.Aplicacao || ref.Solucao != 0 {
		t.Fatalf("chaves inexistentes aceitas: %+v", ref)
	}

	// Empresa 2 existe, mas só no grupo 1; a filial 1 da empresa 2 não pertence ao grupo 2.
	outro := acessoBase()
	outro.Grupo, outro.Empresa, outro.Usuario = 2, 2, 1
	ref, _ = pg.ResolverAcesso(ctx, outro)
	if ref.Empresa || ref.Filial {
		t.Fatalf("empresa de outro grupo aceita: %+v", ref)
	}

	// APP_B é do perfil 2: com o perfil 1 a aplicação não é válida.
	cruzado := acessoBase()
	cruzado.Aplicacao = "APP_B"
	ref, _ = pg.ResolverAcesso(ctx, cruzado)
	if ref.Aplicacao {
		t.Fatalf("aplicação de outro perfil aceita: %+v", ref)
	}
}

func TestManutencaoDeAcessos(t *testing.T) {
	pg := newPG(t)
	clean(t, pg)
	semearAcessos(t, pg)
	ctx := context.Background()

	a := acessoBase()
	a.ID, _ = pg.IncluirAcesso(ctx, a)
	if a.ID <= 0 {
		t.Fatal("id não gerado")
	}
	var inclusao, super string
	if err := pg.pool.QueryRow(ctx, `SELECT sg15inclusao, sg15super FROM tbsg15_painel_aplic WHERE sg15id_reg = $1`, a.ID).
		Scan(&inclusao, &super); err != nil || inclusao != "N" || super != "0" {
		t.Fatalf("gravação padrão = %q, %q, %v", inclusao, super, err)
	}
	got, err := pg.BuscarAcesso(ctx, a.ID)
	if err != nil || got != a {
		t.Fatalf("buscar = %+v, %v", got, err)
	}

	if existe, err := pg.ExisteAcesso(ctx, acessoBase()); err != nil || !existe {
		t.Fatalf("duplicidade não detectada: %v, %v", existe, err)
	}
	if existe, err := pg.ExisteAcesso(ctx, a); err != nil || existe {
		t.Fatalf("o próprio registro conta como duplicado: %v, %v", existe, err)
	}

	a.Super, a.Inclusao, a.Alteracao, a.Exclusao, a.Consulta = true, true, true, true, false
	if err := pg.AlterarAcesso(ctx, a); err != nil {
		t.Fatal(err)
	}
	got, _ = pg.BuscarAcesso(ctx, a.ID)
	if got != a {
		t.Fatalf("após alterar = %+v", got)
	}

	if err := pg.AlterarAcesso(ctx, Acesso{ID: 999}); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("alterar inexistente = %v", err)
	}
	if err := pg.ExcluirAcesso(ctx, a.ID); err != nil {
		t.Fatal(err)
	}
	if err := pg.ExcluirAcesso(ctx, a.ID); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("excluir de novo = %v", err)
	}
}

func TestListarAcessosFiltraEPagina(t *testing.T) {
	pg := newPG(t)
	clean(t, pg)
	semearAcessos(t, pg)
	ctx := context.Background()

	registros := []Acesso{
		{Grupo: 1, Empresa: 1, Filial: 1, Usuario: 1, Perfil: 1, Aplicacao: "APP_A", Solucao: 1, Nivel: 3, Super: true},
		{Grupo: 1, Empresa: 2, Filial: 1, Usuario: 2, Perfil: 1, Aplicacao: "APP_A", Solucao: 1, Nivel: 3},
		{Grupo: 1, Empresa: 1, Filial: 1, Usuario: 2, Perfil: 2, Aplicacao: "APP_B", Solucao: 2, Nivel: 5},
		{Grupo: 2, Empresa: 1, Filial: 1, Usuario: 1, Perfil: 2, Aplicacao: "APP_B", Solucao: 2, Nivel: 5},
	}
	for _, r := range registros {
		if _, err := pg.IncluirAcesso(ctx, r); err != nil {
			t.Fatal(err)
		}
	}

	todos, err := pg.ListarAcessos(ctx, FiltroAcessos{}, 16, 0)
	if err != nil || len(todos) != 4 {
		t.Fatalf("listagem = %d, %v", len(todos), err)
	}
	primeiro := todos[0]
	if primeiro.GrupoDesc != "Grupo Teste" || primeiro.EmpresaDesc != "Matriz Teste" || primeiro.FilialDesc != "Filial Um" ||
		primeiro.UsuarioDesc != "Ana" || primeiro.PerfilDesc != "Financeiro" || primeiro.SolucaoDesc != "ERP Teste" ||
		primeiro.AplicacaoDesc != "Aplicação A" || !primeiro.Super {
		t.Fatalf("descrições = %+v", primeiro)
	}

	pagina, _ := pg.ListarAcessos(ctx, FiltroAcessos{}, 2, 2)
	if len(pagina) != 2 || pagina[0].ID != todos[2].ID {
		t.Fatalf("segunda página = %+v", pagina)
	}

	um, dois := int32(1), int32(2)
	casos := []struct {
		nome   string
		filtro FiltroAcessos
		quer   int
	}{
		{"grupo", FiltroAcessos{Grupo: &um}, 3},
		{"empresa do grupo", FiltroAcessos{Empresa: &ChaveEmpresa{1, 2}}, 1},
		{"filial", FiltroAcessos{Filial: &ChaveFilial{2, 1, 1}}, 1},
		{"usuário do grupo", FiltroAcessos{Usuario: &ChaveUsuario{1, 2}}, 2},
		{"perfil", FiltroAcessos{Perfil: &dois}, 2},
		{"solução", FiltroAcessos{Solucao: &um}, 2},
		{"combinado", FiltroAcessos{Grupo: &um, Perfil: &dois, Solucao: &dois}, 1},
		{"sem resultado", FiltroAcessos{Grupo: &dois, Perfil: &um}, 0},
	}
	for _, c := range casos {
		got, err := pg.ListarAcessos(ctx, c.filtro, 16, 0)
		if err != nil || len(got) != c.quer {
			t.Errorf("filtro %s = %d registros, %v; quer %d", c.nome, len(got), err, c.quer)
		}
	}
}

func TestOpcoesAcesso(t *testing.T) {
	pg := newPG(t)
	clean(t, pg)
	semearAcessos(t, pg)
	o, err := pg.OpcoesAcesso(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(o.Grupos) != 2 || len(o.Empresas) != 3 || len(o.Filiais) != 3 || len(o.Usuarios) != 3 ||
		len(o.Solucoes) != 2 || len(o.Perfis) != 2 || len(o.Aplicacoes) != 2 {
		t.Fatalf("opções = %+v", o)
	}
	if o.Usuarios[0].Descricao != "Ana" || o.Aplicacoes[0].Perfil != 1 {
		t.Fatalf("opções = %+v", o)
	}
}
