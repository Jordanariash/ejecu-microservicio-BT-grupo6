package e2e

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"

	"base-tecnica-grupo6/internal/auth"
)

// cuentasDePrueba se crean en cada corrida con una clave aleatoria que nunca se imprime.
type cuentasDePrueba struct {
	clave           string
	idAdministrador string
	correoActiva    string
	correoInactiva  string
}

// aplicarMigraciones ejecuta la sección "-- +goose Up" de cada migración real, en orden,
// para que el e2e use el mismo esquema que crea el servicio migrate.
func aplicarMigraciones(t *testing.T, ctx context.Context, urlBaseDatos string) {
	t.Helper()
	archivos, err := filepath.Glob(filepath.Join("..", "db", "migrations", "*.sql"))
	if err != nil || len(archivos) == 0 {
		t.Fatalf("no se encontraron migraciones: %v", err)
	}

	conexion := conectar(t, ctx, urlBaseDatos)
	for _, archivo := range archivos {
		contenido, err := os.ReadFile(archivo)
		if err != nil {
			t.Fatal(err)
		}
		subida, _, _ := strings.Cut(string(contenido), "-- +goose Down")
		if _, err := conexion.Exec(ctx, subida); err != nil {
			t.Fatalf("falló la migración %s: %v", filepath.Base(archivo), err)
		}
	}
}

func crearCuentasDePrueba(t *testing.T, ctx context.Context, urlBaseDatos string) cuentasDePrueba {
	t.Helper()
	aleatorio := make([]byte, 18)
	if _, err := rand.Read(aleatorio); err != nil {
		t.Fatal(err)
	}
	cuentas := cuentasDePrueba{
		clave:          base64.RawURLEncoding.EncodeToString(aleatorio),
		correoActiva:   "admin-e2e@base-tecnica.test",
		correoInactiva: "baja-e2e@base-tecnica.test",
	}
	hash, err := auth.GenerarHashClave(cuentas.clave)
	if err != nil {
		t.Fatal(err)
	}

	conexion := conectar(t, ctx, urlBaseDatos)
	const insertar = `INSERT INTO usuarios (correo, nombre, clave_hash, activo, rol_id)
		SELECT $1, $2, $3, $4, id FROM roles WHERE nombre = $5
		RETURNING id::text`
	err = conexion.QueryRow(ctx, insertar, cuentas.correoActiva, "Administradora E2E", hash, true, "administrador").
		Scan(&cuentas.idAdministrador)
	if err != nil {
		t.Fatalf("no se pudo crear la cuenta activa: %v", err)
	}
	var idInactiva string
	err = conexion.QueryRow(ctx, insertar, cuentas.correoInactiva, "Cuenta de baja E2E", hash, false, "operador").
		Scan(&idInactiva)
	if err != nil {
		t.Fatalf("no se pudo crear la cuenta inactiva: %v", err)
	}
	return cuentas
}

func conectar(t *testing.T, ctx context.Context, urlBaseDatos string) *pgx.Conn {
	t.Helper()
	conexion, err := pgx.Connect(ctx, urlBaseDatos)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conexion.Close(context.Background()) })
	return conexion
}
