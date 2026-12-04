package store

import (
	"context"
	"errors"
	"fmt"

	"base-tecnica-grupo6/internal/repository"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
)

var (
	ErrRolNoEncontrado = errors.New("rol no encontrado")
	ErrCorreoDuplicado = errors.New("ya existe un usuario con ese correo")
)

// codigoValorDuplicado es el SQLSTATE de PostgreSQL para una restricción UNIQUE violada.
const codigoValorDuplicado = "23505"

const recursoUsuarios = "usuarios"

type NuevoUsuario struct {
	Correo    string
	Nombre    string
	ClaveHash string
	Rol       string
}

// CambiosUsuario lleva solo los campos que se modifican; nil deja el valor actual.
type CambiosUsuario struct {
	Nombre *string
	Rol    *string
	Activo *bool
}

// RegistroAuditoria indica quién hizo el cambio y qué datos se guardan como detalle.
type RegistroAuditoria struct {
	ActorID pgtype.UUID
	Accion  string
	Detalle []byte
}

func (b *BaseDatos) ListarUsuarios(ctx context.Context) ([]repository.ListarUsuariosRow, error) {
	return b.consultas.ListarUsuarios(ctx)
}

func (b *BaseDatos) BuscarUsuarioPorID(ctx context.Context, id pgtype.UUID) (repository.BuscarUsuarioPorIDRow, error) {
	return buscarUsuarioPorID(ctx, b.consultas, id)
}

func (b *BaseDatos) ListarRolesConPermisos(ctx context.Context) ([]repository.ListarRolesConPermisosRow, error) {
	return b.consultas.ListarRolesConPermisos(ctx)
}

func (b *BaseDatos) BuscarPermisosVigentes(ctx context.Context, id pgtype.UUID) (repository.BuscarPermisosVigentesRow, error) {
	permisos, err := b.consultas.BuscarPermisosVigentes(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return repository.BuscarPermisosVigentesRow{}, ErrUsuarioNoEncontrado
	}
	return permisos, err
}

// CrearUsuario inserta la cuenta y su registro de auditoría en una sola transacción:
// si la auditoría falla, la cuenta tampoco queda creada.
func (b *BaseDatos) CrearUsuario(ctx context.Context, nuevo NuevoUsuario, auditoria RegistroAuditoria) (repository.BuscarUsuarioPorIDRow, error) {
	var creado repository.BuscarUsuarioPorIDRow
	err := b.enTransaccion(ctx, func(consultas *repository.Queries) error {
		rolID, err := buscarRol(ctx, consultas, nuevo.Rol)
		if err != nil {
			return err
		}

		id, err := consultas.CrearUsuario(ctx, repository.CrearUsuarioParams{
			Correo:    nuevo.Correo,
			Nombre:    nuevo.Nombre,
			ClaveHash: nuevo.ClaveHash,
			RolID:     rolID,
		})
		var errPostgres *pgconn.PgError
		if errors.As(err, &errPostgres) && errPostgres.Code == codigoValorDuplicado {
			return ErrCorreoDuplicado
		}
		if err != nil {
			return fmt.Errorf("insertar usuario: %w", err)
		}

		err = registrarAuditoria(ctx, consultas, id, auditoria)
		if err != nil {
			return err
		}

		creado, err = buscarUsuarioPorID(ctx, consultas, id)
		return err
	})
	return creado, err
}

// ActualizarUsuario aplica los cambios y su registro de auditoría en una sola transacción.
func (b *BaseDatos) ActualizarUsuario(ctx context.Context, id pgtype.UUID, cambios CambiosUsuario, auditoria RegistroAuditoria) (repository.BuscarUsuarioPorIDRow, error) {
	var actualizado repository.BuscarUsuarioPorIDRow
	err := b.enTransaccion(ctx, func(consultas *repository.Queries) error {
		parametros := repository.ActualizarUsuarioParams{ID: id}
		if cambios.Nombre != nil {
			parametros.Nombre = pgtype.Text{String: *cambios.Nombre, Valid: true}
		}
		if cambios.Activo != nil {
			parametros.Activo = pgtype.Bool{Bool: *cambios.Activo, Valid: true}
		}
		if cambios.Rol != nil {
			rolID, err := buscarRol(ctx, consultas, *cambios.Rol)
			if err != nil {
				return err
			}
			parametros.RolID = rolID
		}

		_, err := consultas.ActualizarUsuario(ctx, parametros)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrUsuarioNoEncontrado
		}
		if err != nil {
			return fmt.Errorf("actualizar usuario: %w", err)
		}

		err = registrarAuditoria(ctx, consultas, id, auditoria)
		if err != nil {
			return err
		}

		actualizado, err = buscarUsuarioPorID(ctx, consultas, id)
		return err
	})
	return actualizado, err
}

func (b *BaseDatos) enTransaccion(ctx context.Context, operacion func(*repository.Queries) error) error {
	transaccion, err := b.conexiones.Begin(ctx)
	if err != nil {
		return fmt.Errorf("abrir transacción: %w", err)
	}
	// Después de Commit no tiene efecto; ante cualquier error deshace todo.
	defer transaccion.Rollback(ctx)

	err = operacion(b.consultas.WithTx(transaccion))
	if err != nil {
		return err
	}
	return transaccion.Commit(ctx)
}

func buscarRol(ctx context.Context, consultas *repository.Queries, nombre string) (pgtype.UUID, error) {
	rolID, err := consultas.BuscarRolPorNombre(ctx, nombre)
	if errors.Is(err, pgx.ErrNoRows) {
		return pgtype.UUID{}, ErrRolNoEncontrado
	}
	if err != nil {
		return pgtype.UUID{}, fmt.Errorf("buscar rol: %w", err)
	}
	return rolID, nil
}

func buscarUsuarioPorID(ctx context.Context, consultas *repository.Queries, id pgtype.UUID) (repository.BuscarUsuarioPorIDRow, error) {
	usuario, err := consultas.BuscarUsuarioPorID(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return repository.BuscarUsuarioPorIDRow{}, ErrUsuarioNoEncontrado
	}
	return usuario, err
}

func registrarAuditoria(ctx context.Context, consultas *repository.Queries, usuarioID pgtype.UUID, auditoria RegistroAuditoria) error {
	err := consultas.RegistrarAuditoria(ctx, repository.RegistrarAuditoriaParams{
		UsuarioID: auditoria.ActorID,
		Accion:    auditoria.Accion,
		Recurso:   recursoUsuarios,
		RecursoID: pgtype.Text{String: usuarioID.String(), Valid: true},
		Detalle:   auditoria.Detalle,
	})
	if err != nil {
		return fmt.Errorf("registrar auditoría: %w", err)
	}
	return nil
}
