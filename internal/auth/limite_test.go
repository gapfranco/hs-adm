package auth

import (
	"testing"
	"time"
)

func TestLimitePorIPEEmail(t *testing.T) {
	agora := time.Date(2026, 10, 26, 12, 0, 0, 0, time.UTC)
	l := NovoLimiteTentativas()
	l.agora = func() time.Time { return agora }
	l.Max = 5
	l.Janela = 10 * time.Minute

	for i := 0; i < 5; i++ {
		if l.Bloqueado("10.0.0.1", "a@b.c") {
			t.Fatalf("bloqueou na tentativa %d", i+1)
		}
		l.RegistrarFalha("10.0.0.1", "a@b.c")
	}
	if !l.Bloqueado("10.0.0.1", "outro@b.c") {
		t.Fatal("o IP deveria bloquear outro e-mail")
	}
	if !l.Bloqueado("10.0.0.2", "a@b.c") {
		t.Fatal("o e-mail deveria bloquear outro IP")
	}
	if l.Bloqueado("10.0.0.2", "outro@b.c") {
		t.Fatal("outro par deveria seguir livre")
	}

	l.LimparEmail("a@b.c")
	if l.Bloqueado("10.0.0.2", "a@b.c") {
		t.Fatal("o e-mail foi limpo")
	}
	if !l.Bloqueado("10.0.0.1", "novo@b.c") {
		t.Fatal("o IP permanece depois de limpar o e-mail")
	}

	agora = agora.Add(11 * time.Minute)
	if l.Bloqueado("10.0.0.1", "novo@b.c") {
		t.Fatal("a janela deveria ter passado")
	}
}
