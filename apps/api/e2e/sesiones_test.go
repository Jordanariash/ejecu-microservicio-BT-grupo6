package e2e

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"io"
	"math/big"
	"net/http"
	"net/http/cookiejar"
	"strconv"
	"strings"
	"testing"
	"time"
)

func probarSesiones(t *testing.T, direccion string, reporte *strings.Builder) {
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
	const credencialesInvalidas = `{"correo":"operador@base-tecnica.test","clave":"incorrecta"}`
	const credencialesValidas = `{"correo":"operador@base-tecnica.test","clave":"demo"}`

	_, datosJWKS := pedir("Consulta de claves públicas JWKS", http.MethodGet, "/.well-known/jwks.json", "")
	pedir("Consulta sin sesión", http.MethodGet, rutaSesionActual, "")
	pedir("Inicio con clave incorrecta", http.MethodPost, rutaSesiones, credencialesInvalidas)
	cookies, _ := pedir("Inicio de sesión", http.MethodPost, rutaSesiones, credencialesValidas)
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
			Alg string `json:"alg"`
			Crv string `json:"crv"`
			X   string `json:"x"`
			Y   string `json:"y"`
		} `json:"keys"`
	}
	if err := json.Unmarshal(datosJWKS, &jwks); err != nil || len(jwks.Keys) == 0 {
		t.Fatalf("JWKS inválido: %v", err)
	}

	xBytes, err := base64.RawURLEncoding.DecodeString(jwks.Keys[0].X)
	if err != nil {
		t.Fatal(err)
	}
	yBytes, err := base64.RawURLEncoding.DecodeString(jwks.Keys[0].Y)
	if err != nil {
		t.Fatal(err)
	}

	pub := &ecdsa.PublicKey{
		Curve: elliptic.P256(),
		X:     new(big.Int).SetBytes(xBytes),
		Y:     new(big.Int).SetBytes(yBytes),
	}

	partes := strings.Split(token, ".")
	if len(partes) != 3 {
		t.Fatalf("la cookie de sesión no tiene formato JWT de 3 segmentos")
	}

	firma, err := base64.RawURLEncoding.DecodeString(partes[2])
	if err != nil || len(firma) != 64 {
		t.Fatalf("firma ES256 inválida en JWT")
	}

	r := new(big.Int).SetBytes(firma[:32])
	s := new(big.Int).SetBytes(firma[32:])
	resumen := sha256.Sum256([]byte(partes[0] + "." + partes[1]))

	if !ecdsa.Verify(pub, resumen[:], r, s) {
		t.Fatalf("la firma del JWT no verifica contra la clave pública publicada en /.well-known/jwks.json")
	}
}
