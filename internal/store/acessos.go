package store

import (
	"context"

	"github.com/jackc/pgx/v5"
)

// Acesso é uma linha de tbsg15_painel_aplic. Os cinco privilégios são
// integer no banco: 1 = true, 0 = false.
type Acesso struct {
	ID        int64
	Grupo     int32
	Empresa   int32
	Filial    int32
	Solucao   int32
	Perfil    int32
	Aplicacao string
	Usuario   int32
	Super     bool
	Inclusao  bool
	Alteracao bool
	Consulta  bool
	Exclusao  bool
}

// AcessoLinha traz as descrições das chaves para o grid.
type AcessoLinha struct {
	Acesso
	GrupoDesc     string
	EmpresaDesc   string
	FilialDesc    string
	SolucaoDesc   string
	PerfilDesc    string
	AplicacaoDesc string
	UsuarioDesc   string
}

// ReferenciasAcesso diz, para cada chave do acesso, se ela existe e pertence
// ao nível anterior da cascata.
type ReferenciasAcesso struct {
	Grupo     bool
	Empresa   bool
	Filial    bool
	Solucao   bool
	Perfil    bool
	Aplicacao bool
	Usuario   bool
}

type OpcaoGrupo struct {
	ID        int32
	Descricao string
}

type OpcaoEmpresa struct {
	Grupo     int32
	Codigo    int32
	Descricao string
}

type OpcaoFilial struct {
	Grupo     int32
	Empresa   int32
	Codigo    int32
	Descricao string
}

type OpcaoSolucao struct {
	ID        int32
	Descricao string
}

type OpcaoPerfil struct {
	ID        int32
	Solucao   int32
	Descricao string
}

type OpcaoAplicacao struct {
	Codigo    string
	Perfil    int32
	Descricao string
}

type OpcaoUsuario struct {
	Grupo     int32
	ID        int32
	Descricao string
}

// OpcoesAcesso reúne o conteúdo dos selects encadeados do formulário.
type OpcoesAcesso struct {
	Grupos     []OpcaoGrupo
	Empresas   []OpcaoEmpresa
	Filiais    []OpcaoFilial
	Solucoes   []OpcaoSolucao
	Perfis     []OpcaoPerfil
	Aplicacoes []OpcaoAplicacao
	Usuarios   []OpcaoUsuario
}

const colunasAcesso = `a.sg15id_reg, a.sg15id_grupo, a.sg15codemp, a.sg15filial, a.sg15id_sol,
    a.sg15perfil, rtrim(a.sg15aplic), a.sg15id_usu,
    a.sg15super = 1, a.sg15inclusao = 1, a.sg15alteracao = 1, a.sg15consulta = 1, a.sg15exclusao = 1`

// chaveAplicacao é o que vai em sg15aplic. Aplicações criadas pelo hs-adm não
// têm sg02codpro (fica NULL); nesse caso a chave é o próprio sg02id_reg.
func chaveAplicacao(alias string) string {
	return `COALESCE(NULLIF(btrim(` + alias + `.sg02codpro), ''), ` + alias + `.sg02id_reg::text)`
}

const nomeUsuario = `COALESCE(NULLIF(btrim(u.sg01desusu_r), ''), btrim(u.sg01email), '')`

func (a *Acesso) destinos() []any {
	return []any{&a.ID, &a.Grupo, &a.Empresa, &a.Filial, &a.Solucao, &a.Perfil, &a.Aplicacao, &a.Usuario,
		&a.Super, &a.Inclusao, &a.Alteracao, &a.Consulta, &a.Exclusao}
}

func bit(v bool) int32 {
	if v {
		return 1
	}
	return 0
}

// FiltroAcesso restringe o grid. Campo nil não filtra.
type FiltroAcesso struct {
	Grupo   *int32
	Empresa *int32
	Filial  *int32
	Solucao *int32
	Perfil  *int32
}

// chaveOrdem é o que ordena uma coluna do grid: a descrição exibida, sem
// diferenciar maiúsculas de minúsculas, ou o código (com zeros à esquerda,
// para os números se comporem) quando não há descrição. O código desempata
// descrições iguais.
func chaveOrdem(descricao, codigo string) string {
	return `COALESCE(NULLIF(lower(btrim(` + descricao + `)), ''), lpad(` + codigo + `::text, 10, '0')), ` + codigo
}

// ordemAcessos classifica o grid por grupo, empresa, filial, solução, perfil,
// aplicação e usuário; sg15id_reg é o desempate final que estabiliza a
// paginação. O alfabético usa o collation do banco, só com lower().
var ordemAcessos = chaveOrdem("g.sg13desc_grupo", "a.sg15id_grupo") + ", " +
	chaveOrdem("e.ca07desemp", "a.sg15codemp") + ", " +
	chaveOrdem("f.ca22deslocal", "a.sg15filial") + ", " +
	chaveOrdem("s.sg20descr_sol", "a.sg15id_sol") + ", " +
	chaveOrdem("pf.sg14descr", "a.sg15perfil") + ", " +
	chaveOrdem("ap.sg02despro", "rtrim(a.sg15aplic)") + ", " +
	chaveOrdem(nomeUsuario, "a.sg15id_usu") + ", a.sg15id_reg"

// fromAcessos é o FROM e o WHERE compartilhados pela listagem e pela contagem,
// para que a contagem sempre bata com as linhas do grid. Os parâmetros $1 a
// $5 são os filtros.
var fromAcessos = `
  FROM tbsg15_painel_aplic a
  LEFT JOIN tbsg13_grupo_empresa g ON g.sg13id_grupo = a.sg15id_grupo
  LEFT JOIN tbca07_empresa e ON e.ca07id_grupo = a.sg15id_grupo AND e.ca07codemp = a.sg15codemp
  LEFT JOIN tbca22_filial f ON f.ca22id_grupo = a.sg15id_grupo
        AND f.ca22codemp = a.sg15codemp AND f.ca22local = a.sg15filial
  LEFT JOIN tbsg20_solucao s ON s.sg20id_sol = a.sg15id_sol
  LEFT JOIN tbsg14_perfil pf ON pf.sg14id_reg = a.sg15perfil
  LEFT JOIN tbsg02_aplicacao ap ON ` + chaveAplicacao("ap") + ` = rtrim(a.sg15aplic)
        AND ap.sg02id_perfil = a.sg15perfil
  LEFT JOIN tbsg01_usuario u ON u.sg01id_grupo = a.sg15id_grupo AND u.sg01id_usu = a.sg15id_usu
 WHERE ($1::integer IS NULL OR a.sg15id_grupo = $1::integer)
   AND ($2::integer IS NULL OR a.sg15codemp = $2::integer)
   AND ($3::integer IS NULL OR a.sg15filial = $3::integer)
   AND ($4::integer IS NULL OR a.sg15id_sol = $4::integer)
   AND ($5::bigint IS NULL OR a.sg15perfil = $5::bigint)`

// ContarAcessos conta os registros que ListarAcessos devolveria, somando todas as páginas.
func (p *PG) ContarAcessos(ctx context.Context, f FiltroAcesso) (int64, error) {
	var total int64
	err := p.pool.QueryRow(ctx, `SELECT count(*)`+fromAcessos, f.Grupo, f.Empresa, f.Filial, f.Solucao, f.Perfil).Scan(&total)
	return total, err
}

func (p *PG) ListarAcessos(ctx context.Context, f FiltroAcesso, limite int, deslocamento int64) ([]AcessoLinha, error) {
	rows, err := p.pool.Query(ctx, `SELECT `+colunasAcesso+`,
    COALESCE(rtrim(g.sg13desc_grupo), ''), COALESCE(rtrim(e.ca07desemp), ''),
    COALESCE(rtrim(f.ca22deslocal), ''), COALESCE(rtrim(s.sg20descr_sol), ''),
    COALESCE(rtrim(pf.sg14descr), ''), COALESCE(rtrim(ap.sg02despro), ''), `+nomeUsuario+
		fromAcessos+`
 ORDER BY `+ordemAcessos+` LIMIT $6 OFFSET $7`, f.Grupo, f.Empresa, f.Filial, f.Solucao, f.Perfil, limite, deslocamento)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (AcessoLinha, error) {
		var l AcessoLinha
		destinos := append(l.Acesso.destinos(), &l.GrupoDesc, &l.EmpresaDesc, &l.FilialDesc,
			&l.SolucaoDesc, &l.PerfilDesc, &l.AplicacaoDesc, &l.UsuarioDesc)
		return l, row.Scan(destinos...)
	})
}

func (p *PG) BuscarAcesso(ctx context.Context, id int64) (Acesso, error) {
	var a Acesso
	err := p.pool.QueryRow(ctx, `SELECT `+colunasAcesso+`
    FROM tbsg15_painel_aplic a WHERE a.sg15id_reg = $1`, id).Scan(a.destinos()...)
	return a, err
}

// ValidarAcesso confere cada nível da cascata no banco: a empresa é do grupo,
// a filial é da empresa, o perfil é da solução, a aplicação é do perfil e o
// usuário é do grupo. O ERP não tem FK nessa tabela.
func (p *PG) ValidarAcesso(ctx context.Context, a Acesso) (ReferenciasAcesso, error) {
	var r ReferenciasAcesso
	err := p.pool.QueryRow(ctx, `SELECT
    EXISTS (SELECT 1 FROM tbsg13_grupo_empresa WHERE sg13id_grupo = $1::integer),
    EXISTS (SELECT 1 FROM tbca07_empresa WHERE ca07id_grupo = $1::integer AND ca07codemp = $2::integer),
    EXISTS (SELECT 1 FROM tbca22_filial
             WHERE ca22id_grupo = $1::integer AND ca22codemp = $2::integer AND ca22local = $3::integer),
    EXISTS (SELECT 1 FROM tbsg20_solucao WHERE sg20id_sol = $4::integer),
    EXISTS (SELECT 1 FROM tbsg14_perfil WHERE sg14id_reg = $5::bigint AND sg14id_sol = $4::integer),
    EXISTS (SELECT 1 FROM tbsg02_aplicacao ap WHERE `+chaveAplicacao("ap")+` = $6::text AND ap.sg02id_perfil = $5::bigint),
    EXISTS (SELECT 1 FROM tbsg01_usuario WHERE sg01id_grupo = $1::integer AND sg01id_usu = $7::integer)`,
		a.Grupo, a.Empresa, a.Filial, a.Solucao, a.Perfil, a.Aplicacao, a.Usuario).
		Scan(&r.Grupo, &r.Empresa, &r.Filial, &r.Solucao, &r.Perfil, &r.Aplicacao, &r.Usuario)
	return r, err
}

// ExisteAcesso procura outro registro com a chave única idx_sg15_key0.
func (p *PG) ExisteAcesso(ctx context.Context, a Acesso) (bool, error) {
	var existe bool
	err := p.pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM tbsg15_painel_aplic
    WHERE sg15id_grupo = $1::integer AND sg15id_usu = $2::integer AND sg15codemp = $3::integer
      AND sg15filial = $4::integer AND sg15id_sol = $5::integer AND sg15perfil = $6::integer
      AND rtrim(sg15aplic) = $7::text AND sg15id_reg <> $8::bigint)`,
		a.Grupo, a.Usuario, a.Empresa, a.Filial, a.Solucao, a.Perfil, a.Aplicacao, a.ID).Scan(&existe)
	return existe, err
}

func (p *PG) IncluirAcesso(ctx context.Context, a Acesso) (int64, error) {
	var id int64
	err := p.pool.QueryRow(ctx, `INSERT INTO tbsg15_painel_aplic
    (sg15id_grupo, sg15codemp, sg15filial, sg15id_sol, sg15perfil, sg15aplic, sg15id_usu,
     sg15super, sg15inclusao, sg15alteracao, sg15consulta, sg15exclusao)
    VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
    RETURNING sg15id_reg`,
		a.Grupo, a.Empresa, a.Filial, a.Solucao, a.Perfil, a.Aplicacao, a.Usuario,
		bit(a.Super), bit(a.Inclusao), bit(a.Alteracao), bit(a.Consulta), bit(a.Exclusao)).Scan(&id)
	return id, err
}

func (p *PG) AlterarAcesso(ctx context.Context, a Acesso) error {
	return verificarRegistroAfetado(p.pool.Exec(ctx, `UPDATE tbsg15_painel_aplic
    SET sg15id_grupo = $2, sg15codemp = $3, sg15filial = $4, sg15id_sol = $5, sg15perfil = $6,
        sg15aplic = $7, sg15id_usu = $8, sg15super = $9, sg15inclusao = $10, sg15alteracao = $11,
        sg15consulta = $12, sg15exclusao = $13
    WHERE sg15id_reg = $1`,
		a.ID, a.Grupo, a.Empresa, a.Filial, a.Solucao, a.Perfil, a.Aplicacao, a.Usuario,
		bit(a.Super), bit(a.Inclusao), bit(a.Alteracao), bit(a.Consulta), bit(a.Exclusao)))
}

func (p *PG) ExcluirAcesso(ctx context.Context, id int64) error {
	return verificarRegistroAfetado(p.pool.Exec(ctx, `DELETE FROM tbsg15_painel_aplic
    WHERE sg15id_reg = $1`, id))
}

// OpcoesAcesso carrega os cadastros de origem dos selects. Perfis e
// aplicações sem vínculo não entram: não há como escolhê-los pela cascata.
func (p *PG) OpcoesAcesso(ctx context.Context) (OpcoesAcesso, error) {
	var o OpcoesAcesso
	consultas := []struct {
		sql  string
		cada func(pgx.Rows) error
	}{
		{`SELECT sg13id_grupo, COALESCE(rtrim(sg13desc_grupo), '') FROM tbsg13_grupo_empresa ORDER BY 1`,
			func(r pgx.Rows) error {
				var x OpcaoGrupo
				err := r.Scan(&x.ID, &x.Descricao)
				o.Grupos = append(o.Grupos, x)
				return err
			}},
		{`SELECT ca07id_grupo, ca07codemp, COALESCE(rtrim(ca07desemp), '') FROM tbca07_empresa ORDER BY 1, 2`,
			func(r pgx.Rows) error {
				var x OpcaoEmpresa
				err := r.Scan(&x.Grupo, &x.Codigo, &x.Descricao)
				o.Empresas = append(o.Empresas, x)
				return err
			}},
		{`SELECT ca22id_grupo, ca22codemp, ca22local, COALESCE(rtrim(ca22deslocal), '')
            FROM tbca22_filial ORDER BY 1, 2, 3`,
			func(r pgx.Rows) error {
				var x OpcaoFilial
				err := r.Scan(&x.Grupo, &x.Empresa, &x.Codigo, &x.Descricao)
				o.Filiais = append(o.Filiais, x)
				return err
			}},
		{`SELECT sg20id_sol, COALESCE(rtrim(sg20descr_sol), '') FROM tbsg20_solucao ORDER BY 1`,
			func(r pgx.Rows) error {
				var x OpcaoSolucao
				err := r.Scan(&x.ID, &x.Descricao)
				o.Solucoes = append(o.Solucoes, x)
				return err
			}},
		{`SELECT sg14id_reg, sg14id_sol, COALESCE(rtrim(sg14descr), '') FROM tbsg14_perfil
           WHERE sg14id_sol IS NOT NULL ORDER BY 2, 1`,
			func(r pgx.Rows) error {
				var x OpcaoPerfil
				err := r.Scan(&x.ID, &x.Solucao, &x.Descricao)
				o.Perfis = append(o.Perfis, x)
				return err
			}},
		{`SELECT ` + chaveAplicacao("ap") + `, ap.sg02id_perfil, COALESCE(rtrim(ap.sg02despro), '')
           FROM tbsg02_aplicacao ap WHERE ap.sg02id_perfil IS NOT NULL ORDER BY 2, ap.sg02id_reg`,
			func(r pgx.Rows) error {
				var x OpcaoAplicacao
				err := r.Scan(&x.Codigo, &x.Perfil, &x.Descricao)
				o.Aplicacoes = append(o.Aplicacoes, x)
				return err
			}},
		{`SELECT u.sg01id_grupo, u.sg01id_usu, ` + nomeUsuario + ` FROM tbsg01_usuario u ORDER BY 1, 2`,
			func(r pgx.Rows) error {
				var x OpcaoUsuario
				err := r.Scan(&x.Grupo, &x.ID, &x.Descricao)
				o.Usuarios = append(o.Usuarios, x)
				return err
			}},
	}
	for _, c := range consultas {
		rows, err := p.pool.Query(ctx, c.sql)
		if err != nil {
			return OpcoesAcesso{}, err
		}
		for rows.Next() {
			if err := c.cada(rows); err != nil {
				rows.Close()
				return OpcoesAcesso{}, err
			}
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return OpcoesAcesso{}, err
		}
	}
	return o, nil
}
