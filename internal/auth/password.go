// Package auth verifica a senha do ERP em Go.
// tbsg23_login.sg23senha guarda Argon2id em PHC. Não há chamada de rede.
package auth

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"golang.org/x/crypto/argon2"
)

// ErrCredenciaisInvalidas é a única resposta de login recusado.
// Não distingue e-mail inexistente, senha errada ou falta de acesso.
var ErrCredenciaisInvalidas = errors.New("credenciais inválidas")

// ErrLoginNaoEncontrado é interno do repositório. O Authenticator traduz
// isso para ErrCredenciaisInvalidas.
var ErrLoginNaoEncontrado = errors.New("login não encontrado")

// ErrLoginAmbiguo é interno: o mesmo e-mail aponta para mais de um sg23id_usu.
var ErrLoginAmbiguo = errors.New("login ambíguo")

// PasswordVerifier compara a senha digitada com o valor gravado.
// stored é o hash PHC. plain é o que foi digitado.
type PasswordVerifier interface {
	Verify(ctx context.Context, email, plain, stored string) (bool, error)
}

// Parâmetros com que a API gera o hash: m=65536, t=3, p=4,
// salt de 16 bytes e chave de 32 bytes.
const (
	argonMemory  = 64 * 1024
	argonTime    = 3
	argonThreads = 4
	argonSaltLen = 16
	argonKeyLen  = 32

	argonMaxMemory  = 256 * 1024
	argonMaxTime    = 32
	argonMaxThreads = 16
	argonMaxSalt    = 64
	argonMaxKey     = 64
	argonMinKey     = 4
)

// Argon2idVerifier confere o PHC gerado por golang.org/x/crypto/argon2.IDKey.
// Lê m, t e p do próprio hash. Formato inválido devolve false, sem panic.
type Argon2idVerifier struct{}

func (Argon2idVerifier) Verify(_ context.Context, _, plain, stored string) (ok bool, err error) {
	defer func() {
		if recover() != nil {
			ok = false
			err = nil
		}
	}()
	p, salt, want, okParse := parsePHC(stored)
	if !okParse {
		return false, nil
	}
	sum := argon2.IDKey([]byte(plain), salt, p.time, p.memory, p.threads, uint32(len(want)))
	if len(sum) != len(want) {
		return false, nil
	}
	return subtle.ConstantTimeCompare(sum, want) == 1, nil
}

type argonParams struct {
	memory  uint32
	time    uint32
	threads uint8
}

// GerarHash monta o PHC com os parâmetros da API.
func GerarHash(plain string) (string, error) {
	return gerarHash(plain, argonParams{memory: argonMemory, time: argonTime, threads: argonThreads})
}

// GerarHashCom monta o PHC com m, t e p informados.
// A verificação lê esses valores do próprio hash.
func GerarHashCom(plain string, memory, timeCost uint32, threads uint8) (string, error) {
	return gerarHash(plain, argonParams{memory: memory, time: timeCost, threads: threads})
}

func gerarHash(plain string, p argonParams) (string, error) {
	if plain == "" || !paramsAceitos(p) {
		return "", errors.New("parâmetros de argon2id inválidos")
	}
	salt := make([]byte, argonSaltLen)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}
	key := argon2.IDKey([]byte(plain), salt, p.time, p.memory, p.threads, argonKeyLen)
	return formatPHC(p, salt, key), nil
}

func formatPHC(p argonParams, salt, key []byte) string {
	return fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s",
		argon2.Version, p.memory, p.time, p.threads,
		base64.RawStdEncoding.EncodeToString(salt),
		base64.RawStdEncoding.EncodeToString(key),
	)
}

func parsePHC(stored string) (argonParams, []byte, []byte, bool) {
	parts := strings.Split(stored, "$")
	if len(parts) != 6 || parts[0] != "" || parts[1] != "argon2id" {
		return argonParams{}, nil, nil, false
	}
	if parts[2] != "v="+strconv.Itoa(argon2.Version) {
		return argonParams{}, nil, nil, false
	}
	p, ok := parseParams(parts[3])
	if !ok || !paramsAceitos(p) {
		return argonParams{}, nil, nil, false
	}
	salt, err := base64.RawStdEncoding.Strict().DecodeString(parts[4])
	if err != nil || len(salt) == 0 || len(salt) > argonMaxSalt {
		return argonParams{}, nil, nil, false
	}
	sum, err := base64.RawStdEncoding.Strict().DecodeString(parts[5])
	if err != nil || len(sum) < argonMinKey || len(sum) > argonMaxKey {
		return argonParams{}, nil, nil, false
	}
	return p, salt, sum, true
}

func parseParams(s string) (argonParams, bool) {
	items := strings.Split(s, ",")
	if len(items) != 3 {
		return argonParams{}, false
	}
	memory, okM := parseCampoU32(items[0], "m")
	timeCost, okT := parseCampoU32(items[1], "t")
	threads, okP := parseCampoU8(items[2], "p")
	if !okM || !okT || !okP {
		return argonParams{}, false
	}
	return argonParams{memory: memory, time: timeCost, threads: threads}, true
}

func parseCampoU32(item, nome string) (uint32, bool) {
	prefixo := nome + "="
	if !strings.HasPrefix(item, prefixo) || strings.TrimPrefix(item, prefixo) == "" {
		return 0, false
	}
	n, err := strconv.ParseUint(strings.TrimPrefix(item, prefixo), 10, 32)
	if err != nil || n == 0 {
		return 0, false
	}
	return uint32(n), true
}

func parseCampoU8(item, nome string) (uint8, bool) {
	prefixo := nome + "="
	if !strings.HasPrefix(item, prefixo) || strings.TrimPrefix(item, prefixo) == "" {
		return 0, false
	}
	n, err := strconv.ParseUint(strings.TrimPrefix(item, prefixo), 10, 8)
	if err != nil || n == 0 {
		return 0, false
	}
	return uint8(n), true
}

func paramsAceitos(p argonParams) bool {
	if p.memory == 0 || p.memory > argonMaxMemory {
		return false
	}
	if p.time == 0 || p.time > argonMaxTime {
		return false
	}
	if p.threads == 0 || p.threads > argonMaxThreads {
		return false
	}
	return true
}
