package auth

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"math/big"
	"strings"
	"time"
)

const (
	EmisorToken     = "base-tecnica-grupo6"
	DuracionSesion  = 8 * time.Hour
	AlgoritmoFirma  = "ES256"
	tamanoCoordP256 = 32
)

var (
	ErrTokenInvalido = errors.New("token JWT inválido o malformado")
	ErrTokenExpirado = errors.New("token JWT expirado")
)

type ClaimsSesion struct {
	Emisor    string   `json:"iss"`
	Sujeto    string   `json:"sub"`
	Correo    string   `json:"correo"`
	Rol       string   `json:"rol"`
	Permisos  []string `json:"permisos"`
	EmitidoEn int64    `json:"iat"`
	ExpiraEn  int64    `json:"exp"`
}

type ClavePublicaJWK struct {
	Kty string `json:"kty"`
	Crv string `json:"crv"`
	Kid string `json:"kid"`
	Use string `json:"use"`
	Alg string `json:"alg"`
	X   string `json:"x"`
	Y   string `json:"y"`
}

type ConjuntoJWKS struct {
	Keys []ClavePublicaJWK `json:"keys" nullable:"false"`
}

type EmisorJWT struct {
	clavePrivada *ecdsa.PrivateKey
	kid          string
	jwks         ConjuntoJWKS
	ahora        func() time.Time
}

// NuevoEmisorJWT carga una clave privada ECDSA P-256 en formato PEM o genera una efímera si pemClave está vacío.
func NuevoEmisorJWT(pemClave string) (*EmisorJWT, error) {
	var privada *ecdsa.PrivateKey
	var err error

	if strings.TrimSpace(pemClave) == "" {
		privada, err = ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
		if err != nil {
			return nil, fmt.Errorf("no se pudo generar clave ECDSA P-256: %w", err)
		}
	} else {
		privada, err = parsearClavePrivadaPEM(pemClave)
		if err != nil {
			return nil, err
		}
	}

	jwk := construirJWK(&privada.PublicKey)
	return &EmisorJWT{
		clavePrivada: privada,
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
		Emisor:    EmisorToken,
		Sujeto:    sujeto,
		Correo:    correo,
		Rol:       rol,
		Permisos:  permisos,
		EmitidoEn: instante.Unix(),
		ExpiraEn:  instante.Add(DuracionSesion).Unix(),
	}

	encabezadoJSON, err := json.Marshal(map[string]string{
		"alg": AlgoritmoFirma,
		"typ": "JWT",
		"kid": e.kid,
	})
	if err != nil {
		return "", err
	}

	cuerpoJSON, err := json.Marshal(claims)
	if err != nil {
		return "", err
	}

	parteEncabezado := base64.RawURLEncoding.EncodeToString(encabezadoJSON)
	parteCuerpo := base64.RawURLEncoding.EncodeToString(cuerpoJSON)
	mensaje := parteEncabezado + "." + parteCuerpo

	resumen := sha256.Sum256([]byte(mensaje))
	r, s, err := ecdsa.Sign(rand.Reader, e.clavePrivada, resumen[:])
	if err != nil {
		return "", err
	}

	firmaBytes := make([]byte, tamanoCoordP256*2)
	r.FillBytes(firmaBytes[:tamanoCoordP256])
	s.FillBytes(firmaBytes[tamanoCoordP256:])

	return mensaje + "." + base64.RawURLEncoding.EncodeToString(firmaBytes), nil
}

func (e *EmisorJWT) VerificarSesion(token string) (ClaimsSesion, error) {
	partes := strings.Split(token, ".")
	if len(partes) != 3 {
		return ClaimsSesion{}, ErrTokenInvalido
	}

	encabezadoBytes, err := base64.RawURLEncoding.DecodeString(partes[0])
	if err != nil {
		return ClaimsSesion{}, ErrTokenInvalido
	}
	var encabezado struct {
		Alg string `json:"alg"`
		Kid string `json:"kid"`
	}
	if err := json.Unmarshal(encabezadoBytes, &encabezado); err != nil || encabezado.Alg != AlgoritmoFirma {
		return ClaimsSesion{}, ErrTokenInvalido
	}

	firmaBytes, err := base64.RawURLEncoding.DecodeString(partes[2])
	if err != nil || len(firmaBytes) != tamanoCoordP256*2 {
		return ClaimsSesion{}, ErrTokenInvalido
	}

	r := new(big.Int).SetBytes(firmaBytes[:tamanoCoordP256])
	s := new(big.Int).SetBytes(firmaBytes[tamanoCoordP256:])
	resumen := sha256.Sum256([]byte(partes[0] + "." + partes[1]))

	if !ecdsa.Verify(&e.clavePrivada.PublicKey, resumen[:], r, s) {
		return ClaimsSesion{}, ErrTokenInvalido
	}

	cuerpoBytes, err := base64.RawURLEncoding.DecodeString(partes[1])
	if err != nil {
		return ClaimsSesion{}, ErrTokenInvalido
	}

	var claims ClaimsSesion
	if err := json.Unmarshal(cuerpoBytes, &claims); err != nil {
		return ClaimsSesion{}, ErrTokenInvalido
	}
	if claims.Emisor != EmisorToken || claims.Sujeto == "" {
		return ClaimsSesion{}, ErrTokenInvalido
	}
	if e.ahora().UTC().Unix() >= claims.ExpiraEn {
		return ClaimsSesion{}, ErrTokenExpirado
	}
	if claims.Permisos == nil {
		claims.Permisos = []string{}
	}

	return claims, nil
}

func construirJWK(pub *ecdsa.PublicKey) ClavePublicaJWK {
	xBytes := make([]byte, tamanoCoordP256)
	yBytes := make([]byte, tamanoCoordP256)
	pub.X.FillBytes(xBytes)
	pub.Y.FillBytes(yBytes)

	huella := sha256.Sum256(append(xBytes, yBytes...))
	kid := base64.RawURLEncoding.EncodeToString(huella[:16])

	return ClavePublicaJWK{
		Kty: "EC",
		Crv: "P-256",
		Kid: kid,
		Use: "sig",
		Alg: AlgoritmoFirma,
		X:   base64.RawURLEncoding.EncodeToString(xBytes),
		Y:   base64.RawURLEncoding.EncodeToString(yBytes),
	}
}

func parsearClavePrivadaPEM(pemContenido string) (*ecdsa.PrivateKey, error) {
	bloque, _ := pem.Decode([]byte(pemContenido))
	if bloque == nil {
		return nil, errors.New("no se encontró un bloque PEM válido en JWT_PRIVATE_KEY")
	}

	if claveEC, err := x509.ParseECPrivateKey(bloque.Bytes); err == nil {
		if claveEC.Curve != elliptic.P256() {
			return nil, errors.New("la clave ECDSA debe usar la curva P-256")
		}
		return claveEC, nil
	}

	clavePKCS8, err := x509.ParsePKCS8PrivateKey(bloque.Bytes)
	if err != nil {
		return nil, fmt.Errorf("no se pudo parsear la clave privada PEM: %w", err)
	}
	claveEC, ok := clavePKCS8.(*ecdsa.PrivateKey)
	if !ok || claveEC.Curve != elliptic.P256() {
		return nil, errors.New("la clave PKCS#8 debe ser ECDSA P-256")
	}
	return claveEC, nil
}
