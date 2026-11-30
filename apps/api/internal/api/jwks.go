package api

import (
	"context"
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	"base-tecnica-grupo6/internal/auth"
)

type RespuestaJWKS struct {
	Body auth.ConjuntoJWKS
}

func RegistrarRutasJWKS(apiHuma huma.API, emisor *auth.EmisorJWT) {
	huma.Register(apiHuma, huma.Operation{
		OperationID: "obtener-jwks",
		Method:      http.MethodGet,
		Path:        "/.well-known/jwks.json",
		Summary:     "Publica las claves públicas JWKS para validar tokens JWT de sesión",
		Tags:        []string{"Seguridad"},
	}, func(_ context.Context, _ *struct{}) (*RespuestaJWKS, error) {
		return &RespuestaJWKS{Body: emisor.JWKS()}, nil
	})
}
