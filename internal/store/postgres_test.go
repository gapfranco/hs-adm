package store

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"hs-adm/internal/auth"
)

// pgIntegrationDisabled quando true: testes que dependem de Postgres fazem t.Skip.
var pgIntegrationDisabled bool

func TestMain(m *testing.M) {
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, testDSN())
	if err != nil {
		fmt.Fprintf(os.Stderr, "store: Postgres indisponível (%v); testes de integração pulados\n", err)
		pgIntegrationDisabled = true
		os.Exit(m.Run())
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		fmt.Fprintf(os.Stderr, "store: Postgres indisponível (%v); testes de integração pulados\n", err)
		pgIntegrationDisabled = true
		os.Exit(m.Run())
	}
	if err := resetSchema(ctx, pool); err != nil {
		pool.Close()
		panic(err)
	}
	pool.Close()
	os.Exit(m.Run())
}

func TestRequireTablesRecusaBancoVazio(t *testing.T) {
	if pgIntegrationDisabled {
		t.Skip("Postgres de teste indisponível")
	}
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, emptyDSN())
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	err = New(pool).RequireTables(ctx)
	if err == nil || !strings.Contains(err.Error(), TableTbsg23Login) || !strings.Contains(err.Error(), TableTbsgAdmUsuario) {
		t.Fatalf("schema de login incompleto = %v", err)
	}
	var reg *string
	if err := pool.QueryRow(ctx, `SELECT to_regclass($1)`, TableTbsg23Login).Scan(&reg); err != nil {
		t.Fatal(err)
	}
	if reg != nil {
		t.Fatal("RequireTables não pode criar tabela")
	}
}

func TestDDLNaoEhAplicadoPeloAplicativo(t *testing.T) {
	root := filepath.Join("..", "..")
	err := filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() {
			return err
		}
		if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		body, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if strings.Contains(string(body), "ddl-provisorio.sql") {
			t.Errorf("%s referencia o DDL; só o teste pode aplicá-lo", path)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func newPG(t *testing.T) *PG {
	t.Helper()
	if pgIntegrationDisabled {
		t.Skip("Postgres de teste indisponível (defina TEST_DATABASE_URL ou suba o serviço local)")
	}
	pool, err := pgxpool.New(context.Background(), testDSN())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	return New(pool)
}

func clean(t *testing.T, pg *PG) {
	t.Helper()
	_, err := pg.pool.Exec(context.Background(), `
		TRUNCATE tbsg07_mov_acesso, tbsg_adm_usuario,
		tbsg02_aplicacao, tbsg14_perfil,
			tbsg24_login_usu, tbsg23_login, tbsg20_solucao, tbca07_empresa, tbca22_filial,
			tbsg13_grupo_empresa, tbsg01_usuario, tbsg15_painel_aplic
			RESTART IDENTITY`)
	if err != nil {
		t.Fatal(err)
	}
}

func resetSchema(ctx context.Context, pool *pgxpool.Pool) error {
	if _, err := pool.Exec(ctx, `
		DROP TABLE IF EXISTS tbsg07_mov_acesso, tbsg_adm_usuario,
		tbsg02_aplicacao, tbsg14_perfil,
			tbsg24_login_usu, tbsg23_login, tbsg20_solucao, tbca07_empresa, tbca22_filial,
			tbsg13_grupo_empresa, tbsg01_usuario, tbsg15_painel_aplic CASCADE`); err != nil {
		return err
	}
	for _, arquivo := range []string{"ddl-provisorio.sql", "ddl-sg-adm-usuario.sql"} {
		body, err := os.ReadFile(filepath.Join("..", "..", "docs", arquivo))
		if err != nil {
			return err
		}
		for _, stmt := range splitSQL(string(body)) {
			if _, err := pool.Exec(ctx, stmt); err != nil {
				return err
			}
		}
	}
	return nil
}

func splitSQL(sql string) []string {
	var b strings.Builder
	for _, line := range strings.Split(sql, "\n") {
		if strings.HasPrefix(strings.TrimSpace(line), "--") {
			continue
		}
		b.WriteString(line)
		b.WriteByte('\n')
	}
	var out []string
	for _, part := range strings.Split(b.String(), ";") {
		part = strings.TrimSpace(part)
		if part != "" {
			out = append(out, part)
		}
	}
	return out
}

func testDSN() string {
	if v := os.Getenv("TEST_DATABASE_URL"); v != "" {
		return v
	}
	return "postgres://ubuntu@/hsadm_test?host=/var/run/postgresql&sslmode=disable"
}

func emptyDSN() string {
	if v := os.Getenv("TEST_DATABASE_URL_EMPTY"); v != "" {
		return v
	}
	return "postgres://ubuntu@/hsadm_empty?host=/var/run/postgresql&sslmode=disable"
}

func TestLoginERPExigeAutorizacaoAdministrativa(t *testing.T) {
	ctx := context.Background()
	pg := newPG(t)
	clean(t, pg)

	hash, err := auth.GerarHashCom("senha-do-teste", 32, 1, 1)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := pg.pool.Exec(ctx, `
		INSERT INTO tbsg20_solucao (sg20id_sol, sg20descr_sol) VALUES
			(1, 'HS/ADM   '),
			(2, 'HS/ACESSO')`); err != nil {
		t.Fatal(err)
	}
	if _, err := pg.pool.Exec(ctx, `
		INSERT INTO tbsg23_login (sg23id_usu, sg23email, sg23senha) VALUES
			(10, 'Ana@Example.com', $1), (11, 'operador@example.com', $1)`, hash); err != nil {
		t.Fatal(err)
	}
	if _, err := pg.pool.Exec(ctx, `
		INSERT INTO tbsg_adm_usuario (id_usuario) VALUES (10)`); err != nil {
		t.Fatal(err)
	}

	a := auth.Authenticator{Logins: pg, Passwords: auth.Argon2idVerifier{}}
	got, err := a.Authenticate(ctx, " Ana@Example.com ", "senha-do-teste")
	if err != nil || got.IDUsu != 10 || got.Email != "Ana@Example.com" {
		t.Fatalf("administrador sem vínculos operacionais = %+v, %v", got, err)
	}

	if _, err := pg.pool.Exec(ctx, `
		INSERT INTO tbsg24_login_usu
			(sg24id_reg, sg24id_usu, sg24id_sol, sg24id_grupo, sg24codemp, sg24filial, sg24padrao)
		VALUES
			(1, 11, 1, 7, 8, 1, 1),
			(2, 11, 2, 7, 8, 1, 1)`); err != nil {
		t.Fatal(err)
	}
	if _, err := a.Authenticate(ctx, "operador@example.com", "senha-do-teste"); !errors.Is(err, auth.ErrCredenciaisInvalidas) {
		t.Fatalf("operador com vínculo antigo e senha correta = %v", err)
	}

	if _, err := pg.pool.Exec(ctx, `DELETE FROM tbsg_adm_usuario WHERE id_usuario = 10`); err != nil {
		t.Fatal(err)
	}
	if _, err := a.Authenticate(ctx, "Ana@Example.com", "senha-do-teste"); !errors.Is(err, auth.ErrCredenciaisInvalidas) {
		t.Fatalf("administrador revogado = %v", err)
	}

	if _, err := pg.FindByEmail(ctx, "nao@existe.com"); !errors.Is(err, auth.ErrLoginNaoEncontrado) {
		t.Fatalf("ausente = %v", err)
	}
}
