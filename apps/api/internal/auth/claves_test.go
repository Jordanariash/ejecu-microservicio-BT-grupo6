package auth

import (
	"errors"
	"strings"
	"testing"
)

func TestGenerarYCompararClave(t *testing.T) {
	hash, err := GenerarHashClave("clave-de-prueba")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(hash, "$2a$12$") || len(hash) != 60 {
		t.Fatalf("formato de hash inesperado: prefijo o largo (%d) incorrectos", len(hash))
	}
	if !CompararClave(hash, "clave-de-prueba") {
		t.Fatal("la clave correcta no coincidió con su hash")
	}
	if CompararClave(hash, "otra-clave") {
		t.Fatal("se aceptó una clave incorrecta")
	}
	if CompararClave("no-es-un-hash", "clave-de-prueba") {
		t.Fatal("se aceptó un hash malformado")
	}
}

func TestClaveSobreElLimiteDeBcrypt(t *testing.T) {
	larga := strings.Repeat("a", MaxBytesClave+1)

	if _, err := GenerarHashClave(larga); !errors.Is(err, ErrClaveDemasiadoLarga) {
		t.Fatalf("se esperaba ErrClaveDemasiadoLarga, llegó %v", err)
	}

	// bcrypt ignora lo que sigue al byte 72: sin el control, esta clave coincidiría.
	hash, err := GenerarHashClave(larga[:MaxBytesClave])
	if err != nil {
		t.Fatal(err)
	}
	if CompararClave(hash, larga) {
		t.Fatal("se aceptó una clave que supera el límite de bcrypt")
	}

	GastarTiempoDeComparacion(larga)
}
