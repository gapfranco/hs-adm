package auth

import (
	"context"
	"errors"
	"strings"
	"sync"

	"golang.org/x/crypto/argon2"
)

// Login é a conta do ERP autorizada a entrar no HS/ADM.
type Login struct {
	IDUsu     int64
	Email     string
	SenhaHash string
}

// LoginRepository busca o login pelo e-mail, já restrito ao HS/ADM.
type LoginRepository interface {
	FindByEmail(ctx context.Context, email string) (Login, error)
}

// Authenticator junta o repositório e o verificador de senha.
type Authenticator struct {
	Logins    LoginRepository
	Passwords PasswordVerifier
}

// Authenticate devolve o login ou ErrCredenciaisInvalidas.
// O e-mail só perde espaços nas pontas. E-mail ausente, senha errada e falta
// de acesso passam por uma verificação Argon2id, para o tempo não entregar
// se a conta existe.
func (a Authenticator) Authenticate(ctx context.Context, email, senha string) (Login, error) {
	email = strings.TrimSpace(email)
	if email == "" || senha == "" || a.Logins == nil || a.Passwords == nil {
		_, _ = a.verifyDummy(ctx, email, senha)
		return Login{}, ErrCredenciaisInvalidas
	}

	login, err := a.Logins.FindByEmail(ctx, email)
	if errors.Is(err, ErrLoginNaoEncontrado) || errors.Is(err, ErrLoginAmbiguo) {
		_, _ = a.verifyDummy(ctx, email, senha)
		return Login{}, ErrCredenciaisInvalidas
	}
	if err != nil {
		return Login{}, err
	}

	ok, err := a.Passwords.Verify(ctx, email, senha, login.SenhaHash)
	if err != nil {
		return Login{}, err
	}
	if !ok {
		return Login{}, ErrCredenciaisInvalidas
	}
	login.SenhaHash = ""
	return login, nil
}

func (a Authenticator) verifyDummy(ctx context.Context, email, senha string) (bool, error) {
	if a.Passwords == nil {
		return false, nil
	}
	return a.Passwords.Verify(ctx, email, senha, dummyHash())
}

var (
	dummyOnce sync.Once
	dummy     string
)

func dummyHash() string {
	dummyOnce.Do(func() {
		hash, err := GerarHash("login-inexistente")
		if err != nil {
			salt := []byte{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16}
			p := argonParams{memory: argonMemory, time: argonTime, threads: argonThreads}
			key := argon2.IDKey([]byte("login-inexistente"), salt, p.time, p.memory, p.threads, argonKeyLen)
			dummy = formatPHC(p, salt, key)
			return
		}
		dummy = hash
	})
	return dummy
}
