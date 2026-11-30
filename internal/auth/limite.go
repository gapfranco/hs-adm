package auth

import (
	"strings"
	"sync"
	"time"
)

const (
	limiteTentativas = 5
	janelaTentativas = 10 * time.Minute
)

// Tentativas limita falhas de login em memória, por IP e por e-mail.
type Tentativas struct {
	mu     sync.Mutex
	falhas map[string][]time.Time
	Max    int
	Janela time.Duration
	agora  func() time.Time
}

func NovoLimiteTentativas() *Tentativas {
	return &Tentativas{
		falhas: map[string][]time.Time{},
		Max:    limiteTentativas,
		Janela: janelaTentativas,
		agora:  time.Now,
	}
}

// Bloqueado informa se o IP ou o e-mail já estourou a janela.
func (t *Tentativas) Bloqueado(ip, email string) bool {
	if t == nil {
		return false
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	agora := t.now()
	if ip != "" && t.contar("i:"+ip, agora) >= t.max() {
		return true
	}
	if chave, ok := chaveEmail(email); ok && t.contar(chave, agora) >= t.max() {
		return true
	}
	return false
}

// RegistrarFalha anota uma recusa para o IP e para o e-mail.
func (t *Tentativas) RegistrarFalha(ip, email string) {
	if t == nil {
		return
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	agora := t.now()
	if ip != "" {
		t.anotar("i:"+ip, agora)
	}
	if chave, ok := chaveEmail(email); ok {
		t.anotar(chave, agora)
	}
}

// LimparEmail zera o contador do e-mail depois de um login aceito.
func (t *Tentativas) LimparEmail(email string) {
	if t == nil {
		return
	}
	chave, ok := chaveEmail(email)
	if !ok {
		return
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	delete(t.falhas, chave)
}

func (t *Tentativas) anotar(chave string, agora time.Time) {
	vivos := t.dentro(t.falhas[chave], agora)
	t.falhas[chave] = append(vivos, agora)
}

func (t *Tentativas) contar(chave string, agora time.Time) int {
	vivos := t.dentro(t.falhas[chave], agora)
	if len(vivos) == 0 {
		delete(t.falhas, chave)
		return 0
	}
	t.falhas[chave] = vivos
	return len(vivos)
}

func (t *Tentativas) dentro(lista []time.Time, agora time.Time) []time.Time {
	limite := agora.Add(-t.janela())
	vivos := lista[:0:0]
	for _, ts := range lista {
		if ts.After(limite) {
			vivos = append(vivos, ts)
		}
	}
	return vivos
}

func (t *Tentativas) now() time.Time {
	if t.agora != nil {
		return t.agora()
	}
	return time.Now()
}

func (t *Tentativas) max() int {
	if t.Max > 0 {
		return t.Max
	}
	return limiteTentativas
}

func (t *Tentativas) janela() time.Duration {
	if t.Janela > 0 {
		return t.Janela
	}
	return janelaTentativas
}

func chaveEmail(email string) (string, bool) {
	email = strings.TrimSpace(email)
	if email == "" {
		return "", false
	}
	return "e:" + email, true
}
