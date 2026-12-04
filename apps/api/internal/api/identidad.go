package api

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"base-tecnica-grupo6/internal/auth"
	"base-tecnica-grupo6/internal/service"
)

const (
	rutaUsuarios     = "/api/usuarios"
	rutaUsuarioPorID = "/api/usuarios/{id}"
	rutaRoles        = "/api/roles"

	// esquemaSesion es el nombre del esquema de seguridad publicado en el contrato.
	esquemaSesion = "sesion"
)

type Rol struct {
	ID          string   `json:"id" format:"uuid"`
	Nombre      string   `json:"nombre"`
	Descripcion string   `json:"descripcion"`
	Permisos    []string `json:"permisos" nullable:"false"`
}

type Usuario struct {
	ID            string    `json:"id" format:"uuid"`
	Correo        string    `json:"correo" format:"email"`
	Nombre        string    `json:"nombre"`
	Rol           string    `json:"rol"`
	Activo        bool      `json:"activo"`
	CreadoEn      time.Time `json:"creado_en"`
	ActualizadoEn time.Time `json:"actualizado_en"`
}

type EntradaCrearUsuario struct {
	Body struct {
		Correo string `json:"correo" format:"email" maxLength:"254" example:"nuevo@base-tecnica.test"`
		Nombre string `json:"nombre" minLength:"1" maxLength:"120" example:"Ana Pérez"`
		Clave  string `json:"clave" minLength:"4" maxLength:"128" example:"clave-segura"`
		Rol    string `json:"rol" minLength:"1" maxLength:"64" example:"operador"`
	}
}

type EntradaObtenerUsuario struct {
	ID string `path:"id" format:"uuid"`
}

type EntradaActualizarUsuario struct {
	ID   string `path:"id" format:"uuid"`
	Body struct {
		Nombre *string `json:"nombre,omitempty" minLength:"1" maxLength:"120"`
		Rol    *string `json:"rol,omitempty" minLength:"1" maxLength:"64"`
		Activo *bool   `json:"activo,omitempty"`
	}
}

type RespuestaListaUsuarios struct {
	Body []Usuario
}

type RespuestaUsuario struct {
	Body Usuario
}

type RespuestaListaRoles struct {
	Body []Rol
}

type manejadorUsuarios struct {
	usuarios *service.Usuarios
	emisor   *auth.EmisorJWT
}

// claveActor guarda en el contexto el id de quien hace la petición, ya autorizado.
type claveActor struct{}

func RegistrarRutasUsuarios(apiHuma huma.API, usuarios *service.Usuarios, emisor *auth.EmisorJWT) {
	m := &manejadorUsuarios{usuarios: usuarios, emisor: emisor}
	publicarEsquemaSesion(apiHuma)

	huma.Register(apiHuma, m.protegida(apiHuma, service.PermisoLeerUsuarios, huma.Operation{
		OperationID: "listar-usuarios",
		Method:      http.MethodGet,
		Path:        rutaUsuarios,
		Summary:     "Lista los usuarios registrados",
		Tags:        []string{"Usuarios"},
	}), m.listarUsuarios)

	huma.Register(apiHuma, m.protegida(apiHuma, service.PermisoCrearUsuarios, huma.Operation{
		OperationID:   "crear-usuario",
		Method:        http.MethodPost,
		Path:          rutaUsuarios,
		Summary:       "Registra un nuevo usuario",
		Tags:          []string{"Usuarios"},
		DefaultStatus: http.StatusCreated,
		Errors:        []int{http.StatusBadRequest, http.StatusConflict, http.StatusUnprocessableEntity},
	}), m.crearUsuario)

	huma.Register(apiHuma, m.protegida(apiHuma, service.PermisoLeerUsuarios, huma.Operation{
		OperationID: "obtener-usuario",
		Method:      http.MethodGet,
		Path:        rutaUsuarioPorID,
		Summary:     "Consulta un usuario por su identificador",
		Tags:        []string{"Usuarios"},
		Errors:      []int{http.StatusNotFound},
	}), m.obtenerUsuario)

	huma.Register(apiHuma, m.protegida(apiHuma, service.PermisoEditarUsuarios, huma.Operation{
		OperationID: "actualizar-usuario",
		Method:      http.MethodPatch,
		Path:        rutaUsuarioPorID,
		Summary:     "Actualiza parcialmente un usuario existente",
		Tags:        []string{"Usuarios"},
		Errors:      []int{http.StatusBadRequest, http.StatusNotFound, http.StatusUnprocessableEntity},
	}), m.actualizarUsuario)

	huma.Register(apiHuma, m.protegida(apiHuma, service.PermisoLeerRoles, huma.Operation{
		OperationID: "listar-roles",
		Method:      http.MethodGet,
		Path:        rutaRoles,
		Summary:     "Lista los roles disponibles y sus permisos asociados",
		Tags:        []string{"Roles"},
	}), m.listarRoles)
}

func publicarEsquemaSesion(apiHuma huma.API) {
	componentes := apiHuma.OpenAPI().Components
	if componentes.SecuritySchemes == nil {
		componentes.SecuritySchemes = map[string]*huma.SecurityScheme{}
	}
	componentes.SecuritySchemes[esquemaSesion] = &huma.SecurityScheme{
		Type:        "apiKey",
		In:          "cookie",
		Name:        "sesion",
		Description: "JWT de la sesión emitido por POST /api/sesiones. Cada operación indica el permiso que exige.",
	}
}

// protegida declara en el contrato el permiso que exige la operación y lo revisa antes
// de leer la entrada: sin sesión válida responde 401 y sin el permiso, 403.
func (m *manejadorUsuarios) protegida(apiHuma huma.API, permiso string, operacion huma.Operation) huma.Operation {
	operacion.Security = []map[string][]string{{esquemaSesion: {permiso}}}
	operacion.Description = "Requiere el permiso `" + permiso + "`."
	operacion.Errors = append([]int{http.StatusUnauthorized, http.StatusForbidden}, operacion.Errors...)
	operacion.Middlewares = huma.Middlewares{func(ctx huma.Context, siguiente func(huma.Context)) {
		actorID, err := m.autorizar(ctx, permiso)
		if err != nil {
			_ = huma.WriteErr(apiHuma, ctx, err.GetStatus(), err.Error())
			return
		}
		siguiente(huma.WithValue(ctx, claveActor{}, actorID))
	}}
	return operacion
}

func (m *manejadorUsuarios) autorizar(ctx huma.Context, permiso string) (string, huma.StatusError) {
	valorCookie := ""
	if cookie, err := huma.ReadCookie(ctx, "sesion"); err == nil {
		valorCookie = cookie.Value
	}

	claims, errSesion := verificarCookieSesion(m.emisor, valorCookie)
	if errSesion != nil {
		return "", errSesion
	}

	err := m.usuarios.Autorizar(ctx.Context(), claims.Subject, permiso)
	switch {
	case errors.Is(err, service.ErrSesionNoVigente):
		return "", huma.Error401Unauthorized("La cuenta de la sesión ya no está vigente")
	case errors.Is(err, service.ErrSinPermiso):
		return "", huma.Error403Forbidden("La cuenta no tiene permiso para esta operación")
	case err != nil:
		slog.ErrorContext(ctx.Context(), "no se pudo revisar el permiso", "permiso", permiso, "error", err)
		return "", huma.Error500InternalServerError("No se pudo revisar el permiso")
	}
	return claims.Subject, nil
}

func actorDe(ctx context.Context) string {
	actorID, _ := ctx.Value(claveActor{}).(string)
	return actorID
}

func (m *manejadorUsuarios) listarUsuarios(ctx context.Context, _ *struct{}) (*RespuestaListaUsuarios, error) {
	usuarios, err := m.usuarios.Listar(ctx)
	if err != nil {
		return nil, errorDeUsuarios(ctx, err)
	}

	respuesta := &RespuestaListaUsuarios{Body: make([]Usuario, 0, len(usuarios))}
	for _, usuario := range usuarios {
		respuesta.Body = append(respuesta.Body, Usuario(usuario))
	}
	return respuesta, nil
}

func (m *manejadorUsuarios) crearUsuario(ctx context.Context, entrada *EntradaCrearUsuario) (*RespuestaUsuario, error) {
	usuario, err := m.usuarios.Crear(ctx, actorDe(ctx), service.DatosNuevoUsuario(entrada.Body))
	if err != nil {
		return nil, errorDeUsuarios(ctx, err)
	}
	return &RespuestaUsuario{Body: Usuario(usuario)}, nil
}

func (m *manejadorUsuarios) obtenerUsuario(ctx context.Context, entrada *EntradaObtenerUsuario) (*RespuestaUsuario, error) {
	usuario, err := m.usuarios.Obtener(ctx, entrada.ID)
	if err != nil {
		return nil, errorDeUsuarios(ctx, err)
	}
	return &RespuestaUsuario{Body: Usuario(usuario)}, nil
}

func (m *manejadorUsuarios) actualizarUsuario(ctx context.Context, entrada *EntradaActualizarUsuario) (*RespuestaUsuario, error) {
	usuario, err := m.usuarios.Actualizar(ctx, actorDe(ctx), entrada.ID, service.CambiosUsuario(entrada.Body))
	if err != nil {
		return nil, errorDeUsuarios(ctx, err)
	}
	return &RespuestaUsuario{Body: Usuario(usuario)}, nil
}

func (m *manejadorUsuarios) listarRoles(ctx context.Context, _ *struct{}) (*RespuestaListaRoles, error) {
	roles, err := m.usuarios.ListarRoles(ctx)
	if err != nil {
		return nil, errorDeUsuarios(ctx, err)
	}

	respuesta := &RespuestaListaRoles{Body: make([]Rol, 0, len(roles))}
	for _, rol := range roles {
		respuesta.Body = append(respuesta.Body, Rol(rol))
	}
	return respuesta, nil
}

// errorDeUsuarios traduce los errores del servicio a RFC 9457 sin exponer detalles internos.
func errorDeUsuarios(ctx context.Context, err error) error {
	switch {
	case errors.Is(err, service.ErrUsuarioNoExiste):
		return huma.Error404NotFound("No se encontró el usuario solicitado")
	case errors.Is(err, service.ErrCorreoDuplicado):
		return huma.Error409Conflict("Ya existe un usuario registrado con ese correo")
	case errors.Is(err, service.ErrRolNoValido):
		return huma.Error422UnprocessableEntity("El rol especificado no existe en el catálogo")
	case errors.Is(err, service.ErrNombreVacio):
		return huma.Error422UnprocessableEntity("El nombre no puede quedar vacío")
	case errors.Is(err, service.ErrClaveMuyLarga):
		return huma.Error422UnprocessableEntity("La clave no puede superar 72 bytes")
	case errors.Is(err, service.ErrCambioPropio):
		return huma.Error422UnprocessableEntity("No puedes desactivar tu propia cuenta ni cambiar tu rol")
	case errors.Is(err, service.ErrSesionNoVigente):
		return huma.Error401Unauthorized("La cuenta de la sesión ya no está vigente")
	}
	// Solo la causa técnica: sin claves ni datos personales en el log.
	slog.ErrorContext(ctx, "falló la gestión de usuarios", "error", err)
	return huma.Error500InternalServerError("No se pudo completar la operación")
}
