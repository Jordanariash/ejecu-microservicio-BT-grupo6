package api

import (
	"context"
	"errors"
	"log/slog"
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	"base-tecnica-grupo6/internal/auth"
	"base-tecnica-grupo6/internal/service"
)

type EntradaInicioSesion struct {
	Body struct {
		Correo string `json:"correo" format:"email" maxLength:"254" example:"operador@base-tecnica.test"`
		Clave  string `json:"clave" minLength:"1" maxLength:"128" example:"demo"`
	}
}

type EntradaSesionActual struct {
	ValorCookie string `cookie:"sesion"`
}

type Sesion struct {
	ID       string   `json:"id" format:"uuid"`
	Correo   string   `json:"correo" format:"email"`
	Rol      string   `json:"rol"`
	Permisos []string `json:"permisos" nullable:"false"`
}

type RespuestaInicioSesion struct {
	Cookie string `header:"Set-Cookie"`
	Body   Sesion
}

type RespuestaSesionActual struct {
	Body Sesion
}

type RespuestaCierreSesion struct {
	Cookie string `header:"Set-Cookie"`
}

type manejadorSesiones struct {
	sesiones *service.Sesiones
	emisor   *auth.EmisorJWT
}

func RegistrarRutasSesiones(apiHuma huma.API, sesiones *service.Sesiones, emisor *auth.EmisorJWT) {
	m := &manejadorSesiones{sesiones: sesiones, emisor: emisor}

	huma.Register(apiHuma, huma.Operation{
		OperationID: "iniciar-sesion",
		Method:      http.MethodPost,
		Path:        "/api/sesiones",
		Summary:     "Inicia una sesión",
		Tags:        []string{"Sesiones"},
		Errors:      []int{http.StatusBadRequest, http.StatusUnauthorized},
	}, m.iniciarSesion)

	huma.Register(apiHuma, huma.Operation{
		OperationID: "consultar-sesion-actual",
		Method:      http.MethodGet,
		Path:        "/api/sesiones/actual",
		Summary:     "Consulta la sesión actual",
		Tags:        []string{"Sesiones"},
		Errors:      []int{http.StatusUnauthorized},
	}, m.consultarSesionActual)

	huma.Register(apiHuma, huma.Operation{
		OperationID:   "cerrar-sesion",
		Method:        http.MethodDelete,
		Path:          "/api/sesiones",
		Summary:       "Cierra la sesión",
		Tags:          []string{"Sesiones"},
		DefaultStatus: http.StatusNoContent,
	}, cerrarSesion)
}

func (m *manejadorSesiones) iniciarSesion(ctx context.Context, entrada *EntradaInicioSesion) (*RespuestaInicioSesion, error) {
	sesion, err := m.sesiones.Iniciar(ctx, entrada.Body.Correo, entrada.Body.Clave)
	if errors.Is(err, service.ErrCredencialesInvalidas) {
		return nil, huma.Error401Unauthorized("Correo o clave incorrectos")
	}
	if err != nil {
		// Solo la causa técnica: sin correo ni clave en el log.
		slog.ErrorContext(ctx, "no se pudo iniciar la sesión", "error", err)
		return nil, huma.Error500InternalServerError("No se pudo iniciar la sesión")
	}

	return &RespuestaInicioSesion{
		Cookie: cookieSesion(sesion.Token, int(auth.DuracionSesion.Seconds())),
		Body: Sesion{
			ID:       sesion.ID,
			Correo:   sesion.Correo,
			Rol:      sesion.Rol,
			Permisos: sesion.Permisos,
		},
	}, nil
}

func (m *manejadorSesiones) consultarSesionActual(_ context.Context, entrada *EntradaSesionActual) (*RespuestaSesionActual, error) {
	claims, err := verificarCookieSesion(m.emisor, entrada.ValorCookie)
	if err != nil {
		return nil, err
	}

	return &RespuestaSesionActual{
		Body: Sesion{
			ID:       claims.Subject,
			Correo:   claims.Correo,
			Rol:      claims.Rol,
			Permisos: claims.Permisos,
		},
	}, nil
}

// verificarCookieSesion valida firma y vigencia del JWT de la cookie y responde 401 si no sirve.
func verificarCookieSesion(emisor *auth.EmisorJWT, valorCookie string) (auth.ClaimsSesion, huma.StatusError) {
	if valorCookie == "" {
		return auth.ClaimsSesion{}, huma.Error401Unauthorized("No hay una sesión activa")
	}

	claims, err := emisor.VerificarSesion(valorCookie)
	if err != nil {
		return auth.ClaimsSesion{}, huma.Error401Unauthorized("La sesión no es válida o expiró")
	}
	return claims, nil
}

func cerrarSesion(_ context.Context, _ *struct{}) (*RespuestaCierreSesion, error) {
	// MaxAge negativo indica al navegador que elimine la cookie.
	return &RespuestaCierreSesion{Cookie: cookieSesion("", -1)}, nil
}

func cookieSesion(valor string, maxEdad int) string {
	cookie := http.Cookie{
		Name:     "sesion",
		Value:    valor,
		Path:     "/",
		MaxAge:   maxEdad,
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteLaxMode,
	}
	return cookie.String()
}
