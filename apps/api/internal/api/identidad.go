package api

import (
	"context"
	"crypto/rand"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/danielgtaylor/huma/v2"
)

const (
	rutaUsuarios       = "/api/usuarios"
	rutaUsuarioPorID   = "/api/usuarios/{id}"
	rutaRoles          = "/api/roles"
	msgUsuarioNoExiste = "No se encontró el usuario solicitado"
	msgRolNoValido     = "El rol especificado no existe en el catálogo"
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

type almacenIdentidadSimulado struct {
	mu       sync.RWMutex
	roles    []Rol
	usuarios []Usuario
}

var almacenIdentidad = nuevoAlmacenIdentidadSimulado()

func nuevoAlmacenIdentidadSimulado() *almacenIdentidadSimulado {
	ahora := time.Date(2026, 11, 29, 0, 0, 0, 0, time.UTC)
	return &almacenIdentidadSimulado{
		roles: []Rol{
			{
				ID:          "11111111-1111-4111-8111-111111111111",
				Nombre:      "administrador",
				Descripcion: "Administración completa de identidad, cuentas, roles y auditoría",
				Permisos:    []string{"sesiones:leer", "usuarios:leer", "usuarios:crear", "usuarios:editar", "roles:leer", "auditoria:leer"},
			},
			{
				ID:          "22222222-2222-4222-8222-222222222222",
				Nombre:      "operador",
				Descripcion: "Operación estándar de la plataforma con visibilidad de usuarios y roles",
				Permisos:    []string{"sesiones:leer", "usuarios:leer", "roles:leer"},
			},
			{
				ID:          "33333333-3333-4333-8333-333333333333",
				Nombre:      "auditor",
				Descripcion: "Acceso de solo lectura para revisión de cuentas, roles y trazabilidad",
				Permisos:    []string{"sesiones:leer", "usuarios:leer", "roles:leer", "auditoria:leer"},
			},
			{
				ID:          "44444444-4444-4444-8444-444444444444",
				Nombre:      "invitado",
				Descripcion: "Cuenta autenticada básica sin acceso a administración del núcleo",
				Permisos:    []string{"sesiones:leer"},
			},
		},
		usuarios: []Usuario{
			{
				ID:            "4472ad91-292f-492b-8bba-99ebb11133b5",
				Correo:        "operador@base-tecnica.test",
				Nombre:        "Operador Base",
				Rol:           "operador",
				Activo:        true,
				CreadoEn:      ahora,
				ActualizadoEn: ahora,
			},
		},
	}
}

func RegistrarRutasIdentidad(apiHuma huma.API) {
	huma.Register(apiHuma, huma.Operation{
		OperationID: "listar-usuarios",
		Method:      http.MethodGet,
		Path:        rutaUsuarios,
		Summary:     "Lista los usuarios registrados",
		Tags:        []string{"Usuarios"},
	}, listarUsuarios)

	huma.Register(apiHuma, huma.Operation{
		OperationID:   "crear-usuario",
		Method:        http.MethodPost,
		Path:          rutaUsuarios,
		Summary:       "Registra un nuevo usuario",
		Tags:          []string{"Usuarios"},
		DefaultStatus: http.StatusCreated,
		Errors:        []int{http.StatusBadRequest, http.StatusConflict, http.StatusUnprocessableEntity},
	}, crearUsuario)

	huma.Register(apiHuma, huma.Operation{
		OperationID: "obtener-usuario",
		Method:      http.MethodGet,
		Path:        rutaUsuarioPorID,
		Summary:     "Consulta un usuario por su identificador",
		Tags:        []string{"Usuarios"},
		Errors:      []int{http.StatusNotFound},
	}, obtenerUsuario)

	huma.Register(apiHuma, huma.Operation{
		OperationID: "actualizar-usuario",
		Method:      http.MethodPatch,
		Path:        rutaUsuarioPorID,
		Summary:     "Actualiza parcialmente un usuario existente",
		Tags:        []string{"Usuarios"},
		Errors:      []int{http.StatusBadRequest, http.StatusNotFound, http.StatusUnprocessableEntity},
	}, actualizarUsuario)

	huma.Register(apiHuma, huma.Operation{
		OperationID: "listar-roles",
		Method:      http.MethodGet,
		Path:        rutaRoles,
		Summary:     "Lista los roles disponibles y sus permisos asociados",
		Tags:        []string{"Roles"},
	}, listarRoles)
}

func listarUsuarios(_ context.Context, _ *struct{}) (*RespuestaListaUsuarios, error) {
	almacenIdentidad.mu.RLock()
	defer almacenIdentidad.mu.RUnlock()

	copia := make([]Usuario, len(almacenIdentidad.usuarios))
	copy(copia, almacenIdentidad.usuarios)
	return &RespuestaListaUsuarios{Body: copia}, nil
}

func crearUsuario(_ context.Context, entrada *EntradaCrearUsuario) (*RespuestaUsuario, error) {
	almacenIdentidad.mu.Lock()
	defer almacenIdentidad.mu.Unlock()

	correoNormalizado := strings.ToLower(strings.TrimSpace(entrada.Body.Correo))
	if almacenIdentidad.existeCorreo(correoNormalizado) {
		return nil, huma.Error409Conflict("Ya existe un usuario registrado con ese correo")
	}

	if !almacenIdentidad.existeRol(entrada.Body.Rol) {
		return nil, huma.Error422UnprocessableEntity(msgRolNoValido)
	}

	id, err := generarUUIDv4()
	if err != nil {
		return nil, huma.Error500InternalServerError("No se pudo generar el identificador del usuario")
	}

	ahora := time.Now().UTC()
	nuevo := Usuario{
		ID:            id,
		Correo:        correoNormalizado,
		Nombre:        strings.TrimSpace(entrada.Body.Nombre),
		Rol:           entrada.Body.Rol,
		Activo:        true,
		CreadoEn:      ahora,
		ActualizadoEn: ahora,
	}
	almacenIdentidad.usuarios = append(almacenIdentidad.usuarios, nuevo)

	return &RespuestaUsuario{Body: nuevo}, nil
}

func obtenerUsuario(_ context.Context, entrada *EntradaObtenerUsuario) (*RespuestaUsuario, error) {
	almacenIdentidad.mu.RLock()
	defer almacenIdentidad.mu.RUnlock()

	indice := almacenIdentidad.buscarIndiceUsuario(entrada.ID)
	if indice == -1 {
		return nil, huma.Error404NotFound(msgUsuarioNoExiste)
	}

	return &RespuestaUsuario{Body: almacenIdentidad.usuarios[indice]}, nil
}

func actualizarUsuario(_ context.Context, entrada *EntradaActualizarUsuario) (*RespuestaUsuario, error) {
	almacenIdentidad.mu.Lock()
	defer almacenIdentidad.mu.Unlock()

	indice := almacenIdentidad.buscarIndiceUsuario(entrada.ID)
	if indice == -1 {
		return nil, huma.Error404NotFound(msgUsuarioNoExiste)
	}

	if entrada.Body.Rol != nil && !almacenIdentidad.existeRol(*entrada.Body.Rol) {
		return nil, huma.Error422UnprocessableEntity(msgRolNoValido)
	}

	usuario := almacenIdentidad.usuarios[indice]
	if entrada.Body.Nombre != nil {
		usuario.Nombre = strings.TrimSpace(*entrada.Body.Nombre)
	}
	if entrada.Body.Rol != nil {
		usuario.Rol = *entrada.Body.Rol
	}
	if entrada.Body.Activo != nil {
		usuario.Activo = *entrada.Body.Activo
	}
	usuario.ActualizadoEn = time.Now().UTC()
	almacenIdentidad.usuarios[indice] = usuario

	return &RespuestaUsuario{Body: usuario}, nil
}

func listarRoles(_ context.Context, _ *struct{}) (*RespuestaListaRoles, error) {
	almacenIdentidad.mu.RLock()
	defer almacenIdentidad.mu.RUnlock()

	copia := make([]Rol, len(almacenIdentidad.roles))
	copy(copia, almacenIdentidad.roles)
	return &RespuestaListaRoles{Body: copia}, nil
}

func (a *almacenIdentidadSimulado) existeCorreo(correoLower string) bool {
	for _, u := range a.usuarios {
		if strings.ToLower(u.Correo) == correoLower {
			return true
		}
	}
	return false
}

func (a *almacenIdentidadSimulado) existeRol(nombre string) bool {
	for _, r := range a.roles {
		if r.Nombre == nombre {
			return true
		}
	}
	return false
}

func (a *almacenIdentidadSimulado) buscarIndiceUsuario(id string) int {
	for i, u := range a.usuarios {
		if u.ID == id {
			return i
		}
	}
	return -1
}

func generarUUIDv4() (string, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%08x-%04x-%04x-%04x-%012x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16]), nil
}
