package auth

import (
	"context"
	"strings"
	"testing"
)

func TestArgon2AceitaHashDaAPI(t *testing.T) {
	hash, err := GerarHash("frase-de-teste")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(hash, "$argon2id$v=19$m=65536,t=3,p=4$") {
		t.Fatalf("phc = %s", hash)
	}
	partes := strings.Split(hash, "$")
	if len(partes) != 6 || strings.Contains(partes[4], "=") || strings.Contains(partes[5], "=") {
		t.Fatalf("padding em %s", hash)
	}
	v := Argon2idVerifier{}
	ok, err := v.Verify(context.Background(), "a@b.c", "frase-de-teste", hash)
	if err != nil || !ok {
		t.Fatalf("verify = %v %v", ok, err)
	}
	ok, err = v.Verify(context.Background(), "a@b.c", "outra-frase", hash)
	if err != nil || ok {
		t.Fatalf("senha errada = %v %v", ok, err)
	}
}

func TestArgon2LeParametrosDoHash(t *testing.T) {
	hash, err := GerarHashCom("frase-de-teste", 32, 2, 1)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(hash, "$m=32,t=2,p=1$") {
		t.Fatalf("phc = %s", hash)
	}
	ok, err := Argon2idVerifier{}.Verify(context.Background(), "a@b.c", "frase-de-teste", hash)
	if err != nil || !ok {
		t.Fatalf("verify = %v %v", ok, err)
	}
}

func TestArgon2RejeitaFormato(t *testing.T) {
	valido, err := GerarHashCom("frase-de-teste", 32, 1, 1)
	if err != nil {
		t.Fatal(err)
	}
	partes := strings.Split(valido, "$")
	comPadding := strings.Join([]string{partes[0], partes[1], partes[2], partes[3], partes[4] + "=", partes[5]}, "$")
	ruins := []string{
		"",
		"frase-de-teste",
		"$argon2i$v=19$m=32,t=1,p=1$c2FsdHNhbHRzYWx0c2E$aGFzaGFzaA",
		"$argon2id$v=18$m=32,t=1,p=1$c2FsdHNhbHRzYWx0c2E$aGFzaGFzaA",
		"$argon2id$v=19$m=0,t=1,p=1$c2FsdHNhbHRzYWx0c2E$aGFzaGFzaA",
		"$argon2id$v=19$m=32,t=0,p=1$c2FsdHNhbHRzYWx0c2E$aGFzaGFzaA",
		"$argon2id$v=19$m=32,t=1,p=0$c2FsdHNhbHRzYWx0c2E$aGFzaGFzaA",
		"$argon2id$v=19$m=32,t=1,p=1$$",
		"$argon2id$v=19$m=32,t=1,p=1$****$****",
		"$argon2id$m=32,t=1,p=1$c2FsdHNhbHRzYWx0c2E$aGFzaGFzaA",
		"$argon2id$v=19$t=1,m=32,p=1$c2FsdHNhbHRzYWx0c2E$aGFzaGFzaA",
		comPadding,
		valido + "=",
	}
	v := Argon2idVerifier{}
	for _, s := range ruins {
		ok, err := v.Verify(context.Background(), "a@b.c", "frase-de-teste", s)
		if ok || err != nil {
			t.Fatalf("%q -> %v %v", s, ok, err)
		}
	}
}
