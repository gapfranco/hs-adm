package store

import (
	"context"

	"github.com/jackc/pgx/v5"
)

// Valores gravados em tbsg15_painel_aplic. sg15inclusao, sg15alteracao,
// sg15consulta e sg15exclusao seguem o padrão S/N do ERP (como
// sg01superusu_acesso). sg15super nasceu com DEFAULT '1', então usa 1/0.
// Na leitura, S, s e 1 valem como "sim".
const (
	acessoSim      = "S"
	acessoNao      = "N"
	acessoSuperSim = "1"
	acessoSuperNao = "0"
)

// Acesso é uma linha de tbsg15_painel_aplic. Solucao e Nivel não vêm do
// formulário: ResolverAcesso os deriva do perfil e da aplicação.
type Acesso struct {
	ID        int64
	Grupo     int32
	Empresa   int32
	Filial    int32
	Usuario   int32
	Perfil    int32
	Aplicacao string
	Solucao   int32
	Nivel     int32
	Super     bool
	Inclusao  bool
	Alteracao bool
	Consulta  bool
	Exclusao  bool
}

// AcessoLinha é o registro com as descrições das chaves, para o grid.
type AcessoLinha struct {
	Acesso
	GrupoDesc     string
	EmpresaDesc   string
	FilialDesc    string
	UsuarioDesc   string
	PerfilDesc    string
	SolucaoDesc   string
	AplicacaoDesc string
}

type ChaveEmpresa struct{ Grupo, Empresa int32 }
type ChaveFilial struct{ Grupo, Empresa, Filial int32 }
type ChaveUsuario struct{ Grupo, Usuario int32 }

// FiltroAcessos: campo nulo significa "sem filtro". Empresa, filial e
// usuário carregam o grupo porque seus códigos só são únicos dentro dele.
type FiltroAcessos struct {
	Grupo   *int32
	Empresa *ChaveEmpresa
	Filial  *ChaveFilial
	Usuario *ChaveUsuario
	Perfil  *int32
	Solucao *int32
}

// ReferenciasAcesso diz quais chaves existem e traz o que se deriva delas.
type ReferenciasAcesso struct {
	Grupo     bool
	Empresa   bool
	Filial    bool
	Usuario   bool
	Perfil    bool
	Aplicacao bool
	Solucao   int32
	Nivel     int32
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

type OpcaoUsuario struct {
	Grupo     int32
	ID        int32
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
	Descricao string
	Perfil    int32
}

// OpcoesAcesso reúne o conteúdo dos selects do filtro e do formulário.
type OpcoesAcesso struct {
	Grupos     []OpcaoGrupo
	Empresas   []OpcaoEmpresa
	Filiais    []OpcaoFilial
	Usuarios   []OpcaoUsuario
	Solucoes   []OpcaoSolucao
	Perfis     []OpcaoPerfil
	Aplicacoes []OpcaoAplicacao
}

const simNao = `IN ('S', 's', '1')`

const colunasAcesso = `a.sg15id_reg, a.sg15id_grupo, a.sg15codemp, a.sg15filial, a.sg15id_usu,
    a.sg15perfil, rtrim(a.sg15aplic), a.sg15id_sol, a.sg15nivel,
    COALESCE(rtrim(a.sg15super) ` + simNao + `, false),
    rtrim(a.sg15inclusao) ` + simNao + `, rtrim(a.sg15alteracao) ` + simNao + `,
    rtrim(a.sg15consulta) ` + simNao + `, rtrim(a.sg15exclusao) ` + simNao

func (a *Acesso) destinos() []any {
	return []any{&a.ID, &a.Grupo, &a.Empresa, &a.Filial, &a.Usuario, &a.Perfil, &a.Aplicacao,
		&a.Solucao, &a.Nivel, &a.Super, &a.Inclusao, &a.Alteracao, &a.Consulta, &a.Exclusao}
}

func (p *PG) BuscarAcesso(ctx context.Context, id int64) (Acesso, error) {
	var a Acesso
	err := p.pool.QueryRow(ctx, `SELECT `+colunasAcesso+`
    FROM tbsg15_painel_aplic a WHERE a.sg15id_reg = $1`, id).Scan(a.destinos()...)
	return a, err
}

const nomeUsuarioSQL = `COALESCE(NULLIF(btrim(u.sg01desusu_r), ''), btrim(u.sg01email), '')`

func (p *PG) ListarAcessos(ctx context.Context, f FiltroAcessos, limite int, deslocamento int64) ([]AcessoLinha, error) {
	var empG, empC, filG, filE, filL, usuG, usuU *int32
	if f.Empresa != nil {
		empG, empC = &f.Empresa.Grupo, &f.Empresa.Empresa
	}
	if f.Filial != nil {
		filG, filE, filL = &f.Filial.Grupo, &f.Filial.Empresa, &f.Filial.Filial
	}
	if f.Usuario != nil {
		usuG, usuU = &f.Usuario.Grupo, &f.Usuario.Usuario
	}
	rows, err := p.pool.Query(ctx, `SELECT `+colunasAcesso+`,
    COALESCE(rtrim(g.sg13desc_grupo), ''), COALESCE(rtrim(e.ca07desemp), ''),
    COALESCE(rtrim(fi.ca22deslocal), ''), `+nomeUsuarioSQL+`,
    COALESCE(rtrim(pf.sg14descr), ''), COALESCE(rtrim(s.sg20descr_sol), ''),
    COALESCE(rtrim(ap.sg02despro), '')
  FROM tbsg15_painel_aplic a
  LEFT JOIN tbsg13_grupo_empresa g ON g.sg13id_grupo = a.sg15id_grupo
  LEFT JOIN tbca07_empresa e ON e.ca07id_grupo = a.sg15id_grupo AND e.ca07codemp = a.sg15codemp
  LEFT JOIN tbca22_filial fi ON fi.ca22id_grupo = a.sg15id_grupo
        AND fi.ca22codemp = a.sg15codemp AND fi.ca22local = a.sg15filial
  LEFT JOIN tbsg01_usuario u ON u.sg01id_grupo = a.sg15id_grupo AND u.sg01id_usu = a.sg15id_usu
  LEFT JOIN tbsg14_perfil pf ON pf.sg14id_reg = a.sg15perfil
  LEFT JOIN tbsg20_solucao s ON s.sg20id_sol = a.sg15id_sol
  LEFT JOIN tbsg02_aplicacao ap ON ap.sg02codpro = a.sg15aplic
 WHERE ($1::integer IS NULL OR a.sg15id_grupo = $1)
   AND ($2::integer IS NULL OR (a.sg15id_grupo = $2 AND a.sg15codemp = $3))
   AND ($4::integer IS NULL OR (a.sg15id_grupo = $4 AND a.sg15codemp = $5 AND a.sg15filial = $6))
   AND ($7::integer IS NULL OR (a.sg15id_grupo = $7 AND a.sg15id_usu = $8))
   AND ($9::integer IS NULL OR a.sg15perfil = $9)
   AND ($10::integer IS NULL OR a.sg15id_sol = $10)
 ORDER BY a.sg15id_reg LIMIT $11 OFFSET $12`,
		f.Grupo, empG, empC, filG, filE, filL, usuG, usuU, f.Perfil, f.Solucao, limite, deslocamento)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (AcessoLinha, error) {
		var l AcessoLinha
		destinos := append(l.Acesso.destinos(), &l.GrupoDesc, &l.EmpresaDesc, &l.FilialDesc,
			&l.UsuarioDesc, &l.PerfilDesc, &l.SolucaoDesc, &l.AplicacaoDesc)
		return l, row.Scan(destinos...)
	})
}

// ResolverAcesso confere se as chaves do acesso existem e deriva a solução
// (do perfil) e o nível (da aplicação). A aplicação precisa pertencer ao perfil.
func (p *PG) ResolverAcesso(ctx context.Context, a Acesso) (ReferenciasAcesso, error) {
	var r ReferenciasAcesso
	err := p.pool.QueryRow(ctx, `SELECT
    EXISTS (SELECT 1 FROM tbsg13_grupo_empresa WHERE sg13id_grupo = $1::integer),
    EXISTS (SELECT 1 FROM tbca07_empresa WHERE ca07id_grupo = $1::integer AND ca07codemp = $2::integer),
    EXISTS (SELECT 1 FROM tbca22_filial WHERE ca22id_grupo = $1::integer AND ca22codemp = $2::integer AND ca22local = $3::integer),
    EXISTS (SELECT 1 FROM tbsg01_usuario WHERE sg01id_grupo = $1::integer AND sg01id_usu = $4::integer),
    EXISTS (SELECT 1 FROM tbsg14_perfil WHERE sg14id_reg = $5::bigint AND sg14id_sol IS NOT NULL),
    COALESCE((SELECT sg14id_sol FROM tbsg14_perfil WHERE sg14id_reg = $5::bigint), 0),
    ap.sg02codpro IS NOT NULL, COALESCE(ap.sg02nivel, 0)
  FROM (SELECT 1) base
  LEFT JOIN tbsg02_aplicacao ap ON ap.sg02codpro = $6::text AND ap.sg02id_perfil = $5::bigint`,
		a.Grupo, a.Empresa, a.Filial, a.Usuario, a.Perfil, a.Aplicacao).
		Scan(&r.Grupo, &r.Empresa, &r.Filial, &r.Usuario, &r.Perfil, &r.Solucao, &r.Aplicacao, &r.Nivel)
	return r, err
}

// ExisteAcesso procura outro registro com a mesma chave única
// (grupo, usuário, empresa, filial, solução, perfil, aplicação).
func (p *PG) ExisteAcesso(ctx context.Context, a Acesso) (bool, error) {
	var existe bool
	err := p.pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM tbsg15_painel_aplic
    WHERE sg15id_grupo = $1::integer AND sg15id_usu = $2::integer AND sg15codemp = $3::integer AND sg15filial = $4::integer
      AND sg15id_sol = $5::integer AND sg15perfil = $6::integer AND rtrim(sg15aplic) = $7::text AND sg15id_reg <> $8::bigint)`,
		a.Grupo, a.Usuario, a.Empresa, a.Filial, a.Solucao, a.Perfil, a.Aplicacao, a.ID).Scan(&existe)
	return existe, err
}

func sn(v bool) string {
	if v {
		return acessoSim
	}
	return acessoNao
}

func snSuper(v bool) string {
	if v {
		return acessoSuperSim
	}
	return acessoSuperNao
}

func (p *PG) IncluirAcesso(ctx context.Context, a Acesso) (int64, error) {
	var id int64
	err := p.pool.QueryRow(ctx, `INSERT INTO tbsg15_painel_aplic
    (sg15id_grupo, sg15codemp, sg15filial, sg15id_sol, sg15perfil, sg15id_usu, sg15aplic,
     sg15nivel, sg15inclusao, sg15alteracao, sg15consulta, sg15exclusao, sg15super)
    VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)
    RETURNING sg15id_reg`,
		a.Grupo, a.Empresa, a.Filial, a.Solucao, a.Perfil, a.Usuario, a.Aplicacao, a.Nivel,
		sn(a.Inclusao), sn(a.Alteracao), sn(a.Consulta), sn(a.Exclusao), snSuper(a.Super)).Scan(&id)
	return id, err
}

func (p *PG) AlterarAcesso(ctx context.Context, a Acesso) error {
	return verificarRegistroAfetado(p.pool.Exec(ctx, `UPDATE tbsg15_painel_aplic
    SET sg15id_grupo = $2, sg15codemp = $3, sg15filial = $4, sg15id_sol = $5, sg15perfil = $6,
        sg15id_usu = $7, sg15aplic = $8, sg15nivel = $9, sg15inclusao = $10, sg15alteracao = $11,
        sg15consulta = $12, sg15exclusao = $13, sg15super = $14
    WHERE sg15id_reg = $1`,
		a.ID, a.Grupo, a.Empresa, a.Filial, a.Solucao, a.Perfil, a.Usuario, a.Aplicacao, a.Nivel,
		sn(a.Inclusao), sn(a.Alteracao), sn(a.Consulta), sn(a.Exclusao), snSuper(a.Super)))
}

func (p *PG) ExcluirAcesso(ctx context.Context, id int64) error {
	return verificarRegistroAfetado(p.pool.Exec(ctx, `DELETE FROM tbsg15_painel_aplic
    WHERE sg15id_reg = $1`, id))
}

func (p *PG) OpcoesAcesso(ctx context.Context) (OpcoesAcesso, error) {
	var o OpcoesAcesso
	consultas := []struct {
		sql string
		dst func(pgx.Rows) error
	}{
		{`SELECT sg13id_grupo, COALESCE(rtrim(sg13desc_grupo), '') FROM tbsg13_grupo_empresa ORDER BY 1`,
			func(r pgx.Rows) (err error) {
				var x OpcaoGrupo
				if err = r.Scan(&x.ID, &x.Descricao); err == nil {
					o.Grupos = append(o.Grupos, x)
				}
				return
			}},
		{`SELECT ca07id_grupo, ca07codemp, COALESCE(rtrim(ca07desemp), '') FROM tbca07_empresa ORDER BY 1, 2`,
			func(r pgx.Rows) (err error) {
				var x OpcaoEmpresa
				if err = r.Scan(&x.Grupo, &x.Codigo, &x.Descricao); err == nil {
					o.Empresas = append(o.Empresas, x)
				}
				return
			}},
		{`SELECT ca22id_grupo, ca22codemp, ca22local, COALESCE(rtrim(ca22deslocal), '') FROM tbca22_filial ORDER BY 1, 2, 3`,
			func(r pgx.Rows) (err error) {
				var x OpcaoFilial
				if err = r.Scan(&x.Grupo, &x.Empresa, &x.Codigo, &x.Descricao); err == nil {
					o.Filiais = append(o.Filiais, x)
				}
				return
			}},
		{`SELECT u.sg01id_grupo, u.sg01id_usu, ` + nomeUsuarioSQL + ` FROM tbsg01_usuario u ORDER BY 1, 2`,
			func(r pgx.Rows) (err error) {
				var x OpcaoUsuario
				if err = r.Scan(&x.Grupo, &x.ID, &x.Descricao); err == nil {
					o.Usuarios = append(o.Usuarios, x)
				}
				return
			}},
		{`SELECT sg20id_sol, COALESCE(rtrim(sg20descr_sol), '') FROM tbsg20_solucao ORDER BY 1`,
			func(r pgx.Rows) (err error) {
				var x OpcaoSolucao
				if err = r.Scan(&x.ID, &x.Descricao); err == nil {
					o.Solucoes = append(o.Solucoes, x)
				}
				return
			}},
		{`SELECT sg14id_reg, sg14id_sol, COALESCE(rtrim(sg14descr), '') FROM tbsg14_perfil
           WHERE sg14id_sol IS NOT NULL ORDER BY 2, 1`,
			func(r pgx.Rows) (err error) {
				var x OpcaoPerfil
				if err = r.Scan(&x.ID, &x.Solucao, &x.Descricao); err == nil {
					o.Perfis = append(o.Perfis, x)
				}
				return
			}},
		{`SELECT rtrim(sg02codpro), COALESCE(rtrim(sg02despro), ''), sg02id_perfil FROM tbsg02_aplicacao
           WHERE btrim(sg02codpro) <> '' AND sg02id_perfil IS NOT NULL ORDER BY 3, 1`,
			func(r pgx.Rows) (err error) {
				var x OpcaoAplicacao
				if err = r.Scan(&x.Codigo, &x.Descricao, &x.Perfil); err == nil {
					o.Aplicacoes = append(o.Aplicacoes, x)
				}
				return
			}},
	}
	for _, c := range consultas {
		rows, err := p.pool.Query(ctx, c.sql)
		if err != nil {
			return OpcoesAcesso{}, err
		}
		for rows.Next() {
			if err := c.dst(rows); err != nil {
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
