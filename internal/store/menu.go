package store

import (
	"context"
	"errors"
	"net/url"
	"path"
	"strings"
	"unicode"

	"github.com/jackc/pgx/v5"
)

type PerfilMenu struct {
	Nome       string
	Aplicacoes []AplicacaoMenu
}

type AplicacaoMenu struct {
	ID   int64
	Nome string
	Rota string
}

var ErrAplicacaoNaoEncontrada = errors.New("aplicação não encontrada")

const rotaWebMenuSQL = `COALESCE(btrim(a.sg02rota_web), '')`

const aplicacoesMenuSQL = `
  FROM tbsg20_solucao s
  JOIN tbsg14_perfil p ON p.sg14id_sol = s.sg20id_sol
  JOIN tbsg02_aplicacao a ON a.sg02id_perfil = p.sg14id_reg
 WHERE rtrim(s.sg20descr_sol) = $1
   AND a.sg02habilitado = 1
   AND btrim(p.sg14descr) <> ''
   AND btrim(a.sg02despro) <> ''`

func (p *PG) ListarMenu(ctx context.Context, solucao string) ([]PerfilMenu, error) {
	rows, err := p.pool.Query(ctx, `
SELECT p.sg14id_reg, btrim(p.sg14descr), a.sg02id_reg, btrim(a.sg02despro), `+rotaWebMenuSQL+aplicacoesMenuSQL+`
 ORDER BY p.sg14modulo NULLS LAST, btrim(p.sg14descr), p.sg14id_reg,
          a.sg02nivel NULLS LAST, btrim(a.sg02despro), a.sg02id_reg`, solucao)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var menu []PerfilMenu
	var ultimoPerfil int64
	for rows.Next() {
		var idPerfil int64
		var nomePerfil string
		var aplicacao AplicacaoMenu
		if err := rows.Scan(&idPerfil, &nomePerfil, &aplicacao.ID, &aplicacao.Nome, &aplicacao.Rota); err != nil {
			return nil, err
		}
		if aplicacao.Rota != "" {
			rota, ok := NormalizarRotaWeb(aplicacao.Rota)
			if !ok {
				continue
			}
			aplicacao.Rota = rota
		}
		if len(menu) == 0 || idPerfil != ultimoPerfil {
			menu = append(menu, PerfilMenu{Nome: nomePerfil})
			ultimoPerfil = idPerfil
		}
		perfil := &menu[len(menu)-1]
		perfil.Aplicacoes = append(perfil.Aplicacoes, aplicacao)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return menu, nil
}

func (p *PG) BuscarAplicacaoSemRota(ctx context.Context, solucao string, id int64) (string, error) {
	var nome string
	err := p.pool.QueryRow(ctx, `SELECT btrim(a.sg02despro)`+aplicacoesMenuSQL+`
   AND a.sg02id_reg = $2 AND `+rotaWebMenuSQL+` = ''`, solucao, id).Scan(&nome)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", ErrAplicacaoNaoEncontrada
	}
	return nome, err
}

// NormalizarRotaWeb aceita caminhos absolutos dentro do site e normaliza o escape da URL.
func NormalizarRotaWeb(valor string) (string, bool) {
	if !strings.HasPrefix(valor, "/") || strings.ContainsAny(valor, "?#") || strings.IndexFunc(valor, unicode.IsSpace) >= 0 {
		return "", false
	}
	rota, err := url.ParseRequestURI(valor)
	if err != nil || rota.IsAbs() || rota.Host != "" {
		return "", false
	}
	for _, c := range rota.Path {
		if c == '\\' || unicode.IsControl(c) {
			return "", false
		}
	}
	if strings.HasPrefix(rota.Path, "//") || strings.TrimSuffix(rota.Path, "/") != strings.TrimSuffix(path.Clean(rota.Path), "/") {
		return "", false
	}
	return (&url.URL{Path: rota.Path}).EscapedPath(), true
}
