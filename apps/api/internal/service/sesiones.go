package service

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5/pgtype"

	"base-tecnica-grupo6/internal/auth"
	"base-tecnica-grupo6/internal/repository"
	"base-tecnica-grupo6/internal/store"
)

// ErrCredencialesInvalidas cubre correo inexistente, clave incorrecta y cuenta inactiva
// por igual, para no revelar cuál de los tres casos ocurrió.
var ErrCredencialesInvalidas = errors.New("correo o clave incorrectos")

// DatosSesiones son las lecturas que necesita el inicio de sesión. *store.BaseDatos las cumple.
type DatosSesiones interface {
	BuscarUsuarioParaLogin(ctx context.Context, correo string) (repository.BuscarUsuarioParaLoginRow, error)
	ListarPermisosDelRol(ctx context.Context, rolID pgtype.UUID) ([]string, error)
}

type Sesiones struct {
	datos  DatosSesiones
	emisor *auth.EmisorJWT
}

type SesionIniciada struct {
	ID       string
	Correo   string
	Rol      string
	Permisos []string
	Token    string
}

func NuevasSesiones(datos DatosSesiones, emisor *auth.EmisorJWT) *Sesiones {
	return &Sesiones{datos: datos, emisor: emisor}
}

func (s *Sesiones) Iniciar(ctx context.Context, correo, clave string) (SesionIniciada, error) {
	usuario, err := s.datos.BuscarUsuarioParaLogin(ctx, strings.TrimSpace(correo))
	if errors.Is(err, store.ErrUsuarioNoEncontrado) {
		// Mismo costo que una comparación real: el tiempo no revela qué correos existen.
		auth.GastarTiempoDeComparacion(clave)
		return SesionIniciada{}, ErrCredencialesInvalidas
	}
	if err != nil {
		return SesionIniciada{}, fmt.Errorf("buscar usuario para iniciar sesión: %w", err)
	}

	// La clave se compara antes de mirar el estado, así una cuenta inactiva tarda lo mismo.
	claveCorrecta := auth.CompararClave(usuario.ClaveHash, clave)
	if !claveCorrecta || !usuario.Activo {
		return SesionIniciada{}, ErrCredencialesInvalidas
	}

	permisos, err := s.datos.ListarPermisosDelRol(ctx, usuario.RolID)
	if err != nil {
		return SesionIniciada{}, fmt.Errorf("listar permisos para iniciar sesión: %w", err)
	}
	if permisos == nil {
		permisos = []string{}
	}

	id := usuario.ID.String()
	token, err := s.emisor.FirmarSesion(id, usuario.Correo, usuario.Rol, permisos)
	if err != nil {
		return SesionIniciada{}, fmt.Errorf("firmar token de sesión: %w", err)
	}

	return SesionIniciada{ID: id, Correo: usuario.Correo, Rol: usuario.Rol, Permisos: permisos, Token: token}, nil
}
