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
	emisor    *auth.EmisorJWT
	identidad *service.Identidad
}

func RegistrarRutasSesiones(apiHuma huma.API, emisor *auth.EmisorJWT, identidad *service.Identidad) {
	m := &manejadorSesiones{emisor: emisor, identidad: identidad}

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
	usuario, err := m.identidad.IniciarSesion(ctx, entrada.Body.Correo, entrada.Body.Clave)
	if errors.Is(err, service.ErrCredencialesInvalidas) {
		return nil, huma.Error401Unauthorized("Correo o clave incorrectos")
	}
	if err != nil {
		// Sin correo ni clave en el log: solo la causa técnica.
		slog.ErrorContext(ctx, "no se pudo iniciar sesión", "error", err)
		return nil, huma.Error500InternalServerError("No se pudo iniciar sesión")
	}

	token, err := m.emisor.FirmarSesion(usuario.ID, usuario.Correo, usuario.Rol, usuario.Permisos)
	if err != nil {
		return nil, huma.Error500InternalServerError("No se pudo firmar el token de sesión")
	}

	return &RespuestaInicioSesion{
		Cookie: cookieSesion(token, int(auth.DuracionSesion.Seconds())),
		Body: Sesion{
			ID:       usuario.ID,
			Correo:   usuario.Correo,
			Rol:      usuario.Rol,
			Permisos: usuario.Permisos,
		},
	}, nil
}

func (m *manejadorSesiones) consultarSesionActual(_ context.Context, entrada *EntradaSesionActual) (*RespuestaSesionActual, error) {
	if entrada.ValorCookie == "" {
		return nil, huma.Error401Unauthorized("No hay una sesión activa")
	}

	claims, err := m.emisor.VerificarSesion(entrada.ValorCookie)
	if err != nil {
		return nil, huma.Error401Unauthorized("La sesión no es válida o expiró")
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
