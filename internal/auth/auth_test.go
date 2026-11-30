package auth

import (
	"context"
	"errors"
	"testing"
)

type fakeRepo struct {
	login Login
	err   error
	calls int
	last  string
	only  string
}

func (f *fakeRepo) FindByEmail(_ context.Context, email string) (Login, error) {
	f.calls++
	f.last = email
	if f.err != nil {
		return Login{}, f.err
	}
	if f.only != "" && email != f.only {
		return Login{}, ErrLoginNaoEncontrado
	}
	return f.login, nil
}

func TestAuthenticateSemTrocarCaixa(t *testing.T) {
	hash, err := GerarHashCom("certa", 32, 1, 1)
	if err != nil {
		t.Fatal(err)
	}
	repo := &fakeRepo{
		only: "Ana@Example.com",
		login: Login{
			IDUsu: 10, Email: "Ana@Example.com", SenhaHash: hash,
		},
	}
	a := Authenticator{Logins: repo, Passwords: Argon2idVerifier{}}

	got, err := a.Authenticate(context.Background(), " Ana@Example.com ", "certa")
	if err != nil {
		t.Fatal(err)
	}
	if got.SenhaHash != "" || got.IDUsu != 10 || got.Email != "Ana@Example.com" {
		t.Fatalf("%+v", got)
	}
	if repo.last != "Ana@Example.com" {
		t.Fatalf("consulta = %q", repo.last)
	}

	if _, err := a.Authenticate(context.Background(), "ana@example.com", "certa"); !errors.Is(err, ErrCredenciaisInvalidas) {
		t.Fatalf("caixa = %v", err)
	}
	if _, err := a.Authenticate(context.Background(), "Ana@Example.com", "errada"); !errors.Is(err, ErrCredenciaisInvalidas) {
		t.Fatalf("senha = %v", err)
	}

	repo.err = ErrLoginNaoEncontrado
	if _, err := a.Authenticate(context.Background(), "Ana@Example.com", "certa"); !errors.Is(err, ErrCredenciaisInvalidas) {
		t.Fatalf("ausente = %v", err)
	}
}

func TestAuthenticateAmbiguoTambemGenerico(t *testing.T) {
	repo := &fakeRepo{err: ErrLoginAmbiguo}
	a := Authenticator{Logins: repo, Passwords: Argon2idVerifier{}}
	if _, err := a.Authenticate(context.Background(), "dup@example.com", "certa"); !errors.Is(err, ErrCredenciaisInvalidas) {
		t.Fatalf("ambiguo = %v", err)
	}
}
