package e2e

import (
	"context"
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"golang.org/x/crypto/bcrypt"
)

const (
	correoSesionE2E   = "sesion-e2e@base-tecnica.test"
	correoInactivoE2E = "sesion-inactiva-e2e@base-tecnica.test"
	claveSesionE2E    = "clave-ficticia-e2e"
	// bcrypt solo considera 72 bytes: esta cuenta prueba que un sufijo extra no se acepta.
	correoClaveLimiteE2E = "sesion-72-bytes-e2e@base-tecnica.test"
)

var claveDe72BytesE2E = strings.Repeat("c", 72)

func prepararSesiones(t *testing.T, ctx context.Context, conexion *pgx.Conn) string {
	t.Helper()
	aplicarMigraciones(t, ctx, conexion)

	id := crearCuenta(t, ctx, conexion, correoSesionE2E, "operador", claveSesionE2E, true)
	crearCuenta(t, ctx, conexion, correoInactivoE2E, "operador", claveSesionE2E, false)
	crearCuenta(t, ctx, conexion, correoClaveLimiteE2E, "operador", claveDe72BytesE2E, true)
	return id
}

func conectarBase(t *testing.T, ctx context.Context, urlBaseDatos string) *pgx.Conn {
	t.Helper()
	conexion, err := pgx.Connect(ctx, urlBaseDatos)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conexion.Close(context.Background()) })
	return conexion
}

func aplicarMigraciones(t *testing.T, ctx context.Context, conexion *pgx.Conn) {
	t.Helper()
	migraciones, err := filepath.Glob("../db/migrations/*.sql")
	if err != nil || len(migraciones) == 0 {
		t.Fatalf("no se encontraron las migraciones: %v", err)
	}
	for _, ruta := range migraciones {
		contenido, err := os.ReadFile(ruta)
		if err != nil {
			t.Fatal(err)
		}
		// La base es nueva. Solo se ejecutan las secciones Up de Goose.
		up, _, _ := strings.Cut(string(contenido), "-- +goose Down")
		if _, err := conexion.Exec(ctx, up); err != nil {
			t.Fatalf("falló la migración %s: %v", ruta, err)
		}
	}
}

// crearCuenta inserta una cuenta de prueba directo en PostgreSQL y devuelve su id.
// Usa el costo mínimo de bcrypt para no alargar el e2e.
func crearCuenta(t *testing.T, ctx context.Context, conexion *pgx.Conn, correo, rol, clave string, activo bool) string {
	t.Helper()
	hash, err := bcrypt.GenerateFromPassword([]byte(clave), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}

	const insertarUsuario = `
		INSERT INTO usuarios (correo, nombre, clave_hash, rol_id, activo)
		VALUES ($1, 'Cuenta E2E', $2, (SELECT id FROM roles WHERE nombre = $3), $4)
		RETURNING id::text`
	var id string
	if err := conexion.QueryRow(ctx, insertarUsuario, correo, string(hash), rol, activo).Scan(&id); err != nil {
		t.Fatalf("crear cuenta de prueba %s: %v", correo, err)
	}
	return id
}

func probarSesiones(t *testing.T, direccion, idUsuario string, reporte *strings.Builder) {
	t.Helper()

	cookiesCliente, err := cookiejar.New(nil)
	if err != nil {
		t.Fatal(err)
	}
	cliente := http.Client{Jar: cookiesCliente, Timeout: 5 * time.Second}
	pedir := func(paso, metodo, ruta, cuerpo string) ([]*http.Cookie, []byte) {
		t.Helper()
		peticion, err := http.NewRequest(metodo, direccion+ruta, strings.NewReader(cuerpo))
		if err != nil {
			t.Fatal(err)
		}
		if cuerpo != "" {
			peticion.Header.Set("Content-Type", "application/json")
		}
		respuesta, err := cliente.Do(peticion)
		if err != nil {
			t.Fatal(err)
		}
		defer respuesta.Body.Close()
		datos, err := io.ReadAll(respuesta.Body)
		if err != nil {
			t.Fatal(err)
		}
		anotar(reporte, paso, strconv.Itoa(respuesta.StatusCode))
		return respuesta.Cookies(), datos
	}

	const rutaSesiones = "/api/sesiones"
	const rutaSesionActual = rutaSesiones + "/actual"
	credenciales := func(correo, clave string) string {
		return fmt.Sprintf(`{"correo":%q,"clave":%q}`, correo, clave)
	}

	_, datosJWKS := pedir("Consulta de claves públicas JWKS", http.MethodGet, "/.well-known/jwks.json", "")
	pedir("Consulta sin sesión", http.MethodGet, rutaSesionActual, "")
	pedir("Inicio con clave incorrecta", http.MethodPost, rutaSesiones, credenciales(correoSesionE2E, "incorrecta"))
	pedir("Inicio con correo inexistente", http.MethodPost, rutaSesiones, credenciales("no-existe@base-tecnica.test", claveSesionE2E))
	pedir("Inicio con cuenta inactiva", http.MethodPost, rutaSesiones, credenciales(correoInactivoE2E, claveSesionE2E))
	pedir("Inicio con clave de 72 bytes exactos", http.MethodPost, rutaSesiones, credenciales(correoClaveLimiteE2E, claveDe72BytesE2E))
	pedir("Inicio con la misma clave y un sufijo tras el byte 72", http.MethodPost, rutaSesiones,
		credenciales(correoClaveLimiteE2E, claveDe72BytesE2E+"sufijo"))
	cookies, datosSesion := pedir("Inicio de sesión", http.MethodPost, rutaSesiones, credenciales(strings.ToUpper(correoSesionE2E), claveSesionE2E))
	var cuenta struct {
		ID       string   `json:"id"`
		Correo   string   `json:"correo"`
		Rol      string   `json:"rol"`
		Permisos []string `json:"permisos"`
	}
	if err := json.Unmarshal(datosSesion, &cuenta); err != nil {
		t.Fatal(err)
	}
	permisosOperador := []string{"roles:leer", "sesiones:leer", "usuarios:leer"}
	if cuenta.ID != idUsuario || cuenta.Correo != correoSesionE2E || cuenta.Rol != "operador" || !slices.Equal(cuenta.Permisos, permisosOperador) {
		t.Fatalf("la sesión no coincide con la cuenta en PostgreSQL: %+v", cuenta)
	}

	if len(cookies) != 1 {
		t.Fatalf("se esperaba una cookie de sesión, llegaron %d", len(cookies))
	}
	sesion := cookies[0]
	if sesion.Name != "sesion" || !sesion.HttpOnly || !sesion.Secure || sesion.SameSite != http.SameSiteLaxMode {
		t.Fatalf("atributos de la cookie de sesión incorrectos: %s", sesion)
	}

	verificarJWTContraJWKS(t, sesion.Value, datosJWKS)

	pedir("Consulta con sesión activa", http.MethodGet, rutaSesionActual, "")
	pedir("Cierre de sesión", http.MethodDelete, rutaSesiones, "")
	pedir("Consulta después del cierre", http.MethodGet, rutaSesionActual, "")
}

func verificarJWTContraJWKS(t *testing.T, token string, datosJWKS []byte) {
	t.Helper()

	var jwks struct {
		Keys []struct {
			Kty string `json:"kty"`
			Alg string `json:"alg"`
			Crv string `json:"crv"`
			X   string `json:"x"`
		} `json:"keys"`
	}
	if err := json.Unmarshal(datosJWKS, &jwks); err != nil || len(jwks.Keys) == 0 {
		t.Fatalf("JWKS inválido: %v", err)
	}
	if jwks.Keys[0].Alg != "EdDSA" || jwks.Keys[0].Crv != "Ed25519" || jwks.Keys[0].Kty != "OKP" {
		t.Fatalf("parámetros JWK inesperados: %+v", jwks.Keys[0])
	}

	pubBytes, err := base64.RawURLEncoding.DecodeString(jwks.Keys[0].X)
	if err != nil || len(pubBytes) != ed25519.PublicKeySize {
		t.Fatalf("clave pública Ed25519 inválida en JWKS: %v", err)
	}
	pub := ed25519.PublicKey(pubBytes)

	partes := strings.Split(token, ".")
	if len(partes) != 3 {
		t.Fatalf("la cookie de sesión no tiene formato JWT de 3 segmentos")
	}

	firma, err := base64.RawURLEncoding.DecodeString(partes[2])
	if err != nil || len(firma) != ed25519.SignatureSize {
		t.Fatalf("firma EdDSA inválida en JWT")
	}

	if !ed25519.Verify(pub, []byte(partes[0]+"."+partes[1]), firma) {
		t.Fatalf("la firma del JWT no verifica contra la clave pública Ed25519 publicada en /.well-known/jwks.json")
	}
}
