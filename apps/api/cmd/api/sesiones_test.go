package main

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"encoding/pem"
	"net/http"
	"net/http/httptest"
	"testing"

	"base-tecnica-grupo6/internal/auth"
)

func TestSesionesSimuladasNoDisponiblesEnProduccion(t *testing.T) {
	rutas := http.NewServeMux()
	crearAPI(rutas, "prod", nil, nil)

	respuesta := httptest.NewRecorder()
	rutas.ServeHTTP(respuesta, httptest.NewRequest(http.MethodPost, "/api/sesiones", nil))
	if respuesta.Code != http.StatusNotFound {
		t.Fatalf("el inicio de sesión simulado está expuesto en producción: %d", respuesta.Code)
	}

	resJWKS := httptest.NewRecorder()
	rutas.ServeHTTP(resJWKS, httptest.NewRequest(http.MethodGet, "/.well-known/jwks.json", nil))
	if resJWKS.Code != http.StatusOK {
		t.Fatalf("el endpoint JWKS debe estar disponible en producción: %d", resJWKS.Code)
	}
}

func TestEmisorJWTConClavePEM(t *testing.T) {
	clave, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	der, err := x509.MarshalECPrivateKey(clave)
	if err != nil {
		t.Fatal(err)
	}
	bloquePEM := pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: der})

	emisor, err := auth.NuevoEmisorJWT(string(bloquePEM))
	if err != nil {
		t.Fatalf("error cargando clave PEM válida: %v", err)
	}

	token, err := emisor.FirmarSesion("id-1", "a@b.cl", "operador", nil)
	if err != nil {
		t.Fatal(err)
	}

	claims, err := emisor.VerificarSesion(token)
	if err != nil || claims.Sujeto != "id-1" {
		t.Fatalf("falló la verificación del token: %v", err)
	}

	if _, err := emisor.VerificarSesion(token + "alterado"); err == nil {
		t.Fatalf("se aceptó un token con firma alterada")
	}

	if _, err := auth.NuevoEmisorJWT("no-es-pem"); err == nil {
		t.Fatalf("se aceptó un PEM inválido")
	}
}
