package service

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"base-tecnica-grupo6/internal/auth"
	"base-tecnica-grupo6/internal/repository"
)

// ErrCredencialesInvalidas cubre correo inexistente, clave incorrecta y cuenta inactiva
// por igual, para no revelar cuál de los tres casos ocurrió.
var ErrCredencialesInvalidas = errors.New("credenciales inválidas")

// ConsultasIdentidad son las consultas sqlc que usa el servicio. *repository.Queries las cumple.
type ConsultasIdentidad interface {
	BuscarUsuarioParaLogin(ctx context.Context, correo string) (repository.BuscarUsuarioParaLoginRow, error)
	ListarPermisosDelRol(ctx context.Context, rolID pgtype.UUID) ([]string, error)
}

type UsuarioAutenticado struct {
	ID       string
	Correo   string
	Rol      string
	Permisos []string
}

type Identidad struct {
	consultas ConsultasIdentidad
}

func NuevaIdentidad(consultas ConsultasIdentidad) *Identidad {
	return &Identidad{consultas: consultas}
}

// IniciarSesion valida las credenciales contra PostgreSQL y devuelve los datos para el JWT.
func (s *Identidad) IniciarSesion(ctx context.Context, correo, clave string) (UsuarioAutenticado, error) {
	usuario, err := s.consultas.BuscarUsuarioParaLogin(ctx, strings.TrimSpace(correo))
	if errors.Is(err, pgx.ErrNoRows) {
		auth.GastarTiempoDeComparacion(clave)
		return UsuarioAutenticado{}, ErrCredencialesInvalidas
	}
	if err != nil {
		return UsuarioAutenticado{}, fmt.Errorf("buscar usuario para login: %w", err)
	}

	// La clave se compara antes de mirar el estado, así una cuenta inactiva tarda lo mismo.
	if !auth.CompararClave(usuario.ClaveHash, clave) || !usuario.Activo {
		return UsuarioAutenticado{}, ErrCredencialesInvalidas
	}

	permisos, err := s.consultas.ListarPermisosDelRol(ctx, usuario.RolID)
	if err != nil {
		return UsuarioAutenticado{}, fmt.Errorf("listar permisos del rol: %w", err)
	}
	if permisos == nil {
		permisos = []string{}
	}

	return UsuarioAutenticado{
		ID:       usuario.ID.String(),
		Correo:   usuario.Correo,
		Rol:      usuario.Rol,
		Permisos: permisos,
	}, nil
}
