package e2e

import (
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"net/http/cookiejar"
	"strconv"
	"strings"
	"testing"
	"time"
)

func probarSesiones(t *testing.T, direccion string, reporte *strings.Builder, cuentas cuentasDePrueba) {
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
		cuerpo, err := json.Marshal(map[string]string{"correo": correo, "clave": clave})
		if err != nil {
			t.Fatal(err)
		}
		return string(cuerpo)
	}

	_, datosJWKS := pedir("Consulta de claves públicas JWKS", http.MethodGet, "/.well-known/jwks.json", "")
	pedir("Consulta sin sesión", http.MethodGet, rutaSesionActual, "")
	pedir("Inicio con clave incorrecta", http.MethodPost, rutaSesiones, credenciales(cuentas.correoActiva, "incorrecta"))
	pedir("Inicio con correo inexistente", http.MethodPost, rutaSesiones, credenciales("nadie@base-tecnica.test", cuentas.clave))
	pedir("Inicio con cuenta inactiva", http.MethodPost, rutaSesiones, credenciales(cuentas.correoInactiva, cuentas.clave))
	cookies, _ := pedir("Inicio de sesión con cuenta de PostgreSQL", http.MethodPost, rutaSesiones,
		credenciales(strings.ToUpper(cuentas.correoActiva), cuentas.clave))
	if len(cookies) != 1 {
		t.Fatalf("se esperaba una cookie de sesión, llegaron %d", len(cookies))
	}
	sesion := cookies[0]
	if sesion.Name != "sesion" || !sesion.HttpOnly || !sesion.Secure || sesion.SameSite != http.SameSiteLaxMode {
		t.Fatalf("atributos de la cookie de sesión incorrectos: %s", sesion)
	}

	verificarJWTContraJWKS(t, sesion.Value, datosJWKS)

	_, datosSesion := pedir("Consulta con sesión activa", http.MethodGet, rutaSesionActual, "")
	verificarSesionReal(t, datosSesion, cuentas)
	pedir("Cierre de sesión", http.MethodDelete, rutaSesiones, "")
	pedir("Consulta después del cierre", http.MethodGet, rutaSesionActual, "")
}

// verificarSesionReal compara la sesión con la fila creada en PostgreSQL y el catálogo de permisos.
func verificarSesionReal(t *testing.T, datos []byte, cuentas cuentasDePrueba) {
	t.Helper()
	var sesion struct {
		ID       string   `json:"id"`
		Correo   string   `json:"correo"`
		Rol      string   `json:"rol"`
		Permisos []string `json:"permisos"`
	}
	if err := json.Unmarshal(datos, &sesion); err != nil {
		t.Fatalf("respuesta de sesión inválida: %v", err)
	}
	if sesion.ID != cuentas.idAdministrador || sesion.Correo != cuentas.correoActiva || sesion.Rol != "administrador" {
		t.Fatalf("la sesión no corresponde a la fila de PostgreSQL: %+v", sesion)
	}
	esperados := []string{"auditoria:leer", "roles:leer", "sesiones:leer", "usuarios:crear", "usuarios:editar", "usuarios:leer"}
	if strings.Join(sesion.Permisos, ",") != strings.Join(esperados, ",") {
		t.Fatalf("permisos del administrador inesperados: %v", sesion.Permisos)
	}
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
