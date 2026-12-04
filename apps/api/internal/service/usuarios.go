package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"base-tecnica-grupo6/internal/auth"
	"base-tecnica-grupo6/internal/repository"
	"base-tecnica-grupo6/internal/store"
)

// Permisos que exige cada operación de gestión de usuarios.
const (
	PermisoLeerUsuarios   = "usuarios:leer"
	PermisoCrearUsuarios  = "usuarios:crear"
	PermisoEditarUsuarios = "usuarios:editar"
	PermisoLeerRoles      = "roles:leer"
)

var (
	// ErrSesionNoVigente: la cuenta del token ya no existe o fue desactivada.
	ErrSesionNoVigente = errors.New("la cuenta de la sesión no está vigente")
	ErrSinPermiso      = errors.New("la cuenta no tiene el permiso requerido")
	ErrUsuarioNoExiste = errors.New("usuario no encontrado")
	ErrRolNoValido     = errors.New("el rol no existe en el catálogo")
	ErrCorreoDuplicado = errors.New("ya existe un usuario con ese correo")
	ErrNombreVacio     = errors.New("el nombre está vacío")
	ErrClaveMuyLarga   = errors.New("la clave supera el límite de bcrypt")
	// ErrCambioPropio: nadie puede desactivar su propia cuenta ni cambiar su rol. Así quien
	// administra no se queda sin acceso y siempre queda al menos un administrador activo.
	ErrCambioPropio = errors.New("no se puede desactivar ni cambiar el rol de la propia cuenta")
)

// DatosUsuarios son las operaciones de PostgreSQL que usa la gestión de usuarios. *store.BaseDatos las cumple.
type DatosUsuarios interface {
	BuscarPermisosVigentes(ctx context.Context, id pgtype.UUID) (repository.BuscarPermisosVigentesRow, error)
	ListarUsuarios(ctx context.Context) ([]repository.ListarUsuariosRow, error)
	BuscarUsuarioPorID(ctx context.Context, id pgtype.UUID) (repository.BuscarUsuarioPorIDRow, error)
	ListarRolesConPermisos(ctx context.Context) ([]repository.ListarRolesConPermisosRow, error)
	CrearUsuario(ctx context.Context, nuevo store.NuevoUsuario, auditoria store.RegistroAuditoria) (repository.BuscarUsuarioPorIDRow, error)
	ActualizarUsuario(ctx context.Context, id pgtype.UUID, cambios store.CambiosUsuario, auditoria store.RegistroAuditoria) (repository.BuscarUsuarioPorIDRow, error)
}

type Usuarios struct {
	datos DatosUsuarios
}

type Usuario struct {
	ID            string
	Correo        string
	Nombre        string
	Rol           string
	Activo        bool
	CreadoEn      time.Time
	ActualizadoEn time.Time
}

type Rol struct {
	ID          string
	Nombre      string
	Descripcion string
	Permisos    []string
}

type DatosNuevoUsuario struct {
	Correo string
	Nombre string
	Clave  string
	Rol    string
}

type CambiosUsuario struct {
	Nombre *string
	Rol    *string
	Activo *bool
}

func NuevosUsuarios(datos DatosUsuarios) *Usuarios {
	return &Usuarios{datos: datos}
}

// Autorizar revisa el permiso contra el estado actual de la cuenta en PostgreSQL y no contra
// el token: desactivar una cuenta o cambiarle el rol se aplica en la siguiente petición.
func (u *Usuarios) Autorizar(ctx context.Context, actorID, permiso string) error {
	id, err := convertirID(actorID)
	if err != nil {
		return ErrSesionNoVigente
	}

	vigentes, err := u.datos.BuscarPermisosVigentes(ctx, id)
	if errors.Is(err, store.ErrUsuarioNoEncontrado) {
		return ErrSesionNoVigente
	}
	if err != nil {
		return fmt.Errorf("buscar permisos vigentes: %w", err)
	}
	if !vigentes.Activo {
		return ErrSesionNoVigente
	}
	if !slices.Contains(vigentes.Permisos, permiso) {
		return ErrSinPermiso
	}
	return nil
}

func (u *Usuarios) Listar(ctx context.Context) ([]Usuario, error) {
	filas, err := u.datos.ListarUsuarios(ctx)
	if err != nil {
		return nil, fmt.Errorf("listar usuarios: %w", err)
	}

	usuarios := make([]Usuario, 0, len(filas))
	for _, fila := range filas {
		usuarios = append(usuarios, convertirUsuario(repository.BuscarUsuarioPorIDRow(fila)))
	}
	return usuarios, nil
}

func (u *Usuarios) Obtener(ctx context.Context, id string) (Usuario, error) {
	idUsuario, err := convertirID(id)
	if err != nil {
		return Usuario{}, ErrUsuarioNoExiste
	}

	fila, err := u.datos.BuscarUsuarioPorID(ctx, idUsuario)
	return traducirResultado(fila, err)
}

func (u *Usuarios) ListarRoles(ctx context.Context) ([]Rol, error) {
	filas, err := u.datos.ListarRolesConPermisos(ctx)
	if err != nil {
		return nil, fmt.Errorf("listar roles: %w", err)
	}

	roles := make([]Rol, 0, len(filas))
	for _, fila := range filas {
		roles = append(roles, Rol{ID: fila.ID.String(), Nombre: fila.Nombre, Descripcion: fila.Descripcion, Permisos: fila.Permisos})
	}
	return roles, nil
}

func (u *Usuarios) Crear(ctx context.Context, actorID string, datos DatosNuevoUsuario) (Usuario, error) {
	correo := strings.ToLower(strings.TrimSpace(datos.Correo))
	nombre := strings.TrimSpace(datos.Nombre)
	if nombre == "" {
		return Usuario{}, ErrNombreVacio
	}

	// El hash se calcula fuera de la transacción para no retenerla mientras trabaja bcrypt.
	hash, err := auth.GenerarHashClave(datos.Clave)
	if errors.Is(err, auth.ErrClaveDemasiadoLarga) {
		return Usuario{}, ErrClaveMuyLarga
	}
	if err != nil {
		return Usuario{}, fmt.Errorf("generar hash de la clave: %w", err)
	}

	// El detalle de auditoría nunca incluye la clave ni su hash.
	auditoria, err := nuevaAuditoria(actorID, "usuarios.crear", map[string]any{"correo": correo, "rol": datos.Rol})
	if err != nil {
		return Usuario{}, err
	}

	fila, err := u.datos.CrearUsuario(ctx, store.NuevoUsuario{Correo: correo, Nombre: nombre, ClaveHash: hash, Rol: datos.Rol}, auditoria)
	return traducirResultado(fila, err)
}

func (u *Usuarios) Actualizar(ctx context.Context, actorID, id string, cambios CambiosUsuario) (Usuario, error) {
	idUsuario, err := convertirID(id)
	if err != nil {
		return Usuario{}, ErrUsuarioNoExiste
	}

	idActor, err := convertirID(actorID)
	if err != nil {
		return Usuario{}, ErrSesionNoVigente
	}
	desactiva := cambios.Activo != nil && !*cambios.Activo
	if idActor == idUsuario && (desactiva || cambios.Rol != nil) {
		return Usuario{}, ErrCambioPropio
	}

	detalle := map[string]any{}
	if cambios.Nombre != nil {
		nombre := strings.TrimSpace(*cambios.Nombre)
		if nombre == "" {
			return Usuario{}, ErrNombreVacio
		}
		cambios.Nombre = &nombre
		detalle["nombre"] = nombre
	}
	if cambios.Rol != nil {
		detalle["rol"] = *cambios.Rol
	}
	if cambios.Activo != nil {
		detalle["activo"] = *cambios.Activo
	}

	auditoria, err := nuevaAuditoria(actorID, "usuarios.actualizar", detalle)
	if err != nil {
		return Usuario{}, err
	}

	fila, err := u.datos.ActualizarUsuario(ctx, idUsuario, store.CambiosUsuario(cambios), auditoria)
	return traducirResultado(fila, err)
}

func nuevaAuditoria(actorID, accion string, detalle map[string]any) (store.RegistroAuditoria, error) {
	actor, err := convertirID(actorID)
	if err != nil {
		return store.RegistroAuditoria{}, ErrSesionNoVigente
	}

	datos, err := json.Marshal(detalle)
	if err != nil {
		return store.RegistroAuditoria{}, fmt.Errorf("armar detalle de auditoría: %w", err)
	}
	return store.RegistroAuditoria{ActorID: actor, Accion: accion, Detalle: datos}, nil
}

// traducirResultado convierte los errores del store a los del servicio que entiende el handler.
func traducirResultado(fila repository.BuscarUsuarioPorIDRow, err error) (Usuario, error) {
	switch {
	case errors.Is(err, store.ErrUsuarioNoEncontrado):
		return Usuario{}, ErrUsuarioNoExiste
	case errors.Is(err, store.ErrRolNoEncontrado):
		return Usuario{}, ErrRolNoValido
	case errors.Is(err, store.ErrCorreoDuplicado):
		return Usuario{}, ErrCorreoDuplicado
	case err != nil:
		return Usuario{}, err
	}
	return convertirUsuario(fila), nil
}

func convertirUsuario(fila repository.BuscarUsuarioPorIDRow) Usuario {
	return Usuario{
		ID:            fila.ID.String(),
		Correo:        fila.Correo,
		Nombre:        fila.Nombre,
		Rol:           fila.Rol,
		Activo:        fila.Activo,
		CreadoEn:      fila.CreadoEn.Time.UTC(),
		ActualizadoEn: fila.ActualizadoEn.Time.UTC(),
	}
}

func convertirID(texto string) (pgtype.UUID, error) {
	var id pgtype.UUID
	err := id.Scan(texto)
	return id, err
}
