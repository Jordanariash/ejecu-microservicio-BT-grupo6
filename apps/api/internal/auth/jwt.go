package auth

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const (
	EmisorToken    = "base-tecnica-grupo6"
	DuracionSesion = 8 * time.Hour
	AlgoritmoFirma = "EdDSA"
)

var (
	ErrTokenInvalido = errors.New("token JWT inválido o malformado")
	ErrTokenExpirado = errors.New("token JWT expirado")
)

type ClaimsSesion struct {
	Correo   string   `json:"correo"`
	Rol      string   `json:"rol"`
	Permisos []string `json:"permisos"`
	jwt.RegisteredClaims
}

type ClavePublicaJWK struct {
	Kty string `json:"kty"`
	Crv string `json:"crv"`
	Kid string `json:"kid"`
	Use string `json:"use"`
	Alg string `json:"alg"`
	X   string `json:"x"`
}

type ConjuntoJWKS struct {
	Keys []ClavePublicaJWK `json:"keys" nullable:"false"`
}

type EmisorJWT struct {
	clavePrivada ed25519.PrivateKey
	clavePublica ed25519.PublicKey
	kid          string
	jwks         ConjuntoJWKS
	ahora        func() time.Time
}

// NuevoEmisorJWT carga una clave privada Ed25519 en formato PKCS#8 PEM o genera una efímera si pemClave está vacío.
func NuevoEmisorJWT(pemClave string) (*EmisorJWT, error) {
	var privada ed25519.PrivateKey
	var publica ed25519.PublicKey

	if strings.TrimSpace(pemClave) == "" {
		var err error
		publica, privada, err = ed25519.GenerateKey(rand.Reader)
		if err != nil {
			return nil, fmt.Errorf("no se pudo generar clave Ed25519: %w", err)
		}
	} else {
		var err error
		privada, err = parsearClavePrivadaPEM(pemClave)
		if err != nil {
			return nil, err
		}
		publica = privada.Public().(ed25519.PublicKey)
	}

	jwk := construirJWK(publica)
	return &EmisorJWT{
		clavePrivada: privada,
		clavePublica: publica,
		kid:          jwk.Kid,
		jwks:         ConjuntoJWKS{Keys: []ClavePublicaJWK{jwk}},
		ahora:        time.Now,
	}, nil
}

func (e *EmisorJWT) JWKS() ConjuntoJWKS {
	return e.jwks
}

func (e *EmisorJWT) FirmarSesion(sujeto, correo, rol string, permisos []string) (string, error) {
	if permisos == nil {
		permisos = []string{}
	}

	instante := e.ahora().UTC()
	claims := ClaimsSesion{
		Correo:   correo,
		Rol:      rol,
		Permisos: permisos,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    EmisorToken,
			Subject:   sujeto,
			IssuedAt:  jwt.NewNumericDate(instante),
			ExpiresAt: jwt.NewNumericDate(instante.Add(DuracionSesion)),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodEdDSA, claims)
	token.Header["kid"] = e.kid
	return token.SignedString(e.clavePrivada)
}

func (e *EmisorJWT) VerificarSesion(tokenCadena string) (ClaimsSesion, error) {
	var claims ClaimsSesion
	token, err := jwt.ParseWithClaims(
		tokenCadena,
		&claims,
		func(t *jwt.Token) (any, error) {
			if t.Method.Alg() != AlgoritmoFirma {
				return nil, ErrTokenInvalido
			}
			return e.clavePublica, nil
		},
		jwt.WithIssuer(EmisorToken),
		jwt.WithValidMethods([]string{AlgoritmoFirma}),
		jwt.WithTimeFunc(e.ahora),
	)
	if err != nil {
		if errors.Is(err, jwt.ErrTokenExpired) {
			return ClaimsSesion{}, ErrTokenExpirado
		}
		return ClaimsSesion{}, ErrTokenInvalido
	}
	if !token.Valid || claims.Subject == "" {
		return ClaimsSesion{}, ErrTokenInvalido
	}
	if claims.Permisos == nil {
		claims.Permisos = []string{}
	}

	return claims, nil
}

func construirJWK(pub ed25519.PublicKey) ClavePublicaJWK {
	huella := sha256.Sum256(pub)
	kid := base64.RawURLEncoding.EncodeToString(huella[:16])

	return ClavePublicaJWK{
		Kty: "OKP",
		Crv: "Ed25519",
		Kid: kid,
		Use: "sig",
		Alg: AlgoritmoFirma,
		X:   base64.RawURLEncoding.EncodeToString(pub),
	}
}

func parsearClavePrivadaPEM(pemContenido string) (ed25519.PrivateKey, error) {
	bloque, _ := pem.Decode([]byte(pemContenido))
	if bloque == nil {
		return nil, errors.New("no se encontró un bloque PEM válido en JWT_PRIVATE_KEY")
	}

	clavePKCS8, err := x509.ParsePKCS8PrivateKey(bloque.Bytes)
	if err != nil {
		return nil, fmt.Errorf("no se pudo parsear la clave privada PKCS#8 PEM: %w", err)
	}

	claveEd, ok := clavePKCS8.(ed25519.PrivateKey)
	if !ok {
		return nil, errors.New("la clave PKCS#8 debe ser de tipo Ed25519")
	}
	return claveEd, nil
}
