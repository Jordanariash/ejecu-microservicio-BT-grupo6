package service

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"base-tecnica-grupo6/internal/auth"
	"base-tecnica-grupo6/internal/repository"
)

const claveDePrueba = "clave-de-prueba"

type consultasFalsas struct {
	usuarios       map[string]repository.BuscarUsuarioParaLoginRow
	permisos       []string
	errBusqueda    error
	errPermisos    error
	correoRecibido string
}

func (c *consultasFalsas) BuscarUsuarioParaLogin(_ context.Context, correo string) (repository.BuscarUsuarioParaLoginRow, error) {
	c.correoRecibido = correo
	if c.errBusqueda != nil {
		return repository.BuscarUsuarioParaLoginRow{}, c.errBusqueda
	}
	// Igual que la consulta real: lower(correo) = lower($1)
	usuario, ok := c.usuarios[strings.ToLower(correo)]
	if !ok {
		return repository.BuscarUsuarioParaLoginRow{}, pgx.ErrNoRows
	}
	return usuario, nil
}

func (c *consultasFalsas) ListarPermisosDelRol(_ context.Context, _ pgtype.UUID) ([]string, error) {
	return c.permisos, c.errPermisos
}

func nuevasConsultas(t *testing.T) *consultasFalsas {
	t.Helper()
	hash, err := auth.GenerarHashClave(claveDePrueba)
	if err != nil {
		t.Fatal(err)
	}
	id := pgtype.UUID{Bytes: [16]byte{0x44, 0x72, 0xad, 0x91}, Valid: true}
	return &consultasFalsas{
		usuarios: map[string]repository.BuscarUsuarioParaLoginRow{
			"admin@base-tecnica.test": {ID: id, Correo: "admin@base-tecnica.test", ClaveHash: hash, Activo: true, Rol: "administrador"},
			"baja@base-tecnica.test":  {ID: id, Correo: "baja@base-tecnica.test", ClaveHash: hash, Activo: false, Rol: "operador"},
		},
		permisos: []string{"roles:leer", "usuarios:crear"},
	}
}

func TestIniciarSesionConCredencialesValidas(t *testing.T) {
	consultas := nuevasConsultas(t)
	usuario, err := NuevaIdentidad(consultas).IniciarSesion(context.Background(), "  ADMIN@base-tecnica.test ", claveDePrueba)
	if err != nil {
		t.Fatalf("login válido rechazado: %v", err)
	}
	if consultas.correoRecibido != "ADMIN@base-tecnica.test" {
		t.Fatalf("el correo no se recortó antes de consultar: %q", consultas.correoRecibido)
	}
	if usuario.Correo != "admin@base-tecnica.test" || usuario.Rol != "administrador" {
		t.Fatalf("datos de sesión inesperados: %+v", usuario)
	}
	if usuario.ID != "4472ad91-0000-0000-0000-000000000000" {
		t.Fatalf("UUID mal convertido: %s", usuario.ID)
	}
	if !slices.Equal(usuario.Permisos, []string{"roles:leer", "usuarios:crear"}) {
		t.Fatalf("permisos inesperados: %v", usuario.Permisos)
	}
}

func TestIniciarSesionRechazaCredencialesInvalidas(t *testing.T) {
	casos := map[string]struct{ correo, clave string }{
		"correo inexistente":          {"nadie@base-tecnica.test", claveDePrueba},
		"clave incorrecta":            {"admin@base-tecnica.test", "otra-clave"},
		"cuenta inactiva":             {"baja@base-tecnica.test", claveDePrueba},
		"clave sobre límite bcrypt":   {"admin@base-tecnica.test", claveDePrueba + strings.Repeat("x", auth.MaxBytesClave)},
		"inexistente con clave larga": {"nadie@base-tecnica.test", strings.Repeat("x", auth.MaxBytesClave+10)},
	}
	for nombre, caso := range casos {
		t.Run(nombre, func(t *testing.T) {
			_, err := NuevaIdentidad(nuevasConsultas(t)).IniciarSesion(context.Background(), caso.correo, caso.clave)
			if !errors.Is(err, ErrCredencialesInvalidas) {
				t.Fatalf("se esperaba ErrCredencialesInvalidas, llegó %v", err)
			}
		})
	}
}

func TestIniciarSesionDistingueFallosDeBaseDeDatos(t *testing.T) {
	fallo := errors.New("conexión rechazada")

	consultas := nuevasConsultas(t)
	consultas.errBusqueda = fallo
	_, err := NuevaIdentidad(consultas).IniciarSesion(context.Background(), "admin@base-tecnica.test", claveDePrueba)
	if !errors.Is(err, fallo) || errors.Is(err, ErrCredencialesInvalidas) {
		t.Fatalf("un fallo al buscar no debe parecer credenciales inválidas: %v", err)
	}

	consultas = nuevasConsultas(t)
	consultas.errPermisos = fallo
	_, err = NuevaIdentidad(consultas).IniciarSesion(context.Background(), "admin@base-tecnica.test", claveDePrueba)
	if !errors.Is(err, fallo) {
		t.Fatalf("un fallo al listar permisos debe propagarse: %v", err)
	}
}

func TestIniciarSesionConRolSinPermisos(t *testing.T) {
	consultas := nuevasConsultas(t)
	consultas.permisos = nil
	usuario, err := NuevaIdentidad(consultas).IniciarSesion(context.Background(), "admin@base-tecnica.test", claveDePrueba)
	if err != nil {
		t.Fatal(err)
	}
	if usuario.Permisos == nil || len(usuario.Permisos) != 0 {
		t.Fatalf("se esperaba una lista vacía y no nula: %#v", usuario.Permisos)
	}
}
