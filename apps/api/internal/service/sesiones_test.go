package service

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"base-tecnica-grupo6/internal/auth"
	"base-tecnica-grupo6/internal/repository"
	"base-tecnica-grupo6/internal/store"
)

const claveDePrueba = "clave-de-prueba"

type datosFalsos struct {
	usuarios       map[string]repository.BuscarUsuarioParaLoginRow
	permisos       []string
	errBusqueda    error
	errPermisos    error
	correoRecibido string
}

func (d *datosFalsos) BuscarUsuarioParaLogin(_ context.Context, correo string) (repository.BuscarUsuarioParaLoginRow, error) {
	d.correoRecibido = correo
	if d.errBusqueda != nil {
		return repository.BuscarUsuarioParaLoginRow{}, d.errBusqueda
	}
	// Igual que la consulta real: lower(correo) = lower($1)
	usuario, ok := d.usuarios[strings.ToLower(correo)]
	if !ok {
		return repository.BuscarUsuarioParaLoginRow{}, store.ErrUsuarioNoEncontrado
	}
	return usuario, nil
}

func (d *datosFalsos) ListarPermisosDelRol(_ context.Context, _ pgtype.UUID) ([]string, error) {
	return d.permisos, d.errPermisos
}

func nuevosDatos(t *testing.T, clave string) *datosFalsos {
	t.Helper()
	hash, err := auth.GenerarHashClave(clave)
	if err != nil {
		t.Fatal(err)
	}
	id := pgtype.UUID{Bytes: [16]byte{0x44, 0x72, 0xad, 0x91}, Valid: true}
	return &datosFalsos{
		usuarios: map[string]repository.BuscarUsuarioParaLoginRow{
			"admin@base-tecnica.test": {ID: id, Correo: "admin@base-tecnica.test", ClaveHash: hash, Activo: true, Rol: "administrador"},
			"baja@base-tecnica.test":  {ID: id, Correo: "baja@base-tecnica.test", ClaveHash: hash, Activo: false, Rol: "operador"},
		},
		permisos: []string{"roles:leer", "usuarios:crear"},
	}
}

func nuevoEmisor(t *testing.T) *auth.EmisorJWT {
	t.Helper()
	emisor, err := auth.NuevoEmisorJWT("")
	if err != nil {
		t.Fatal(err)
	}
	return emisor
}

func TestIniciarSesionConCredencialesValidas(t *testing.T) {
	datos := nuevosDatos(t, claveDePrueba)
	emisor := nuevoEmisor(t)
	sesion, err := NuevasSesiones(datos, emisor).Iniciar(context.Background(), "  ADMIN@base-tecnica.test ", claveDePrueba)
	if err != nil {
		t.Fatalf("login válido rechazado: %v", err)
	}
	if datos.correoRecibido != "ADMIN@base-tecnica.test" {
		t.Fatalf("el correo no se recortó antes de consultar: %q", datos.correoRecibido)
	}
	if sesion.ID != "4472ad91-0000-0000-0000-000000000000" || sesion.Correo != "admin@base-tecnica.test" || sesion.Rol != "administrador" {
		t.Fatalf("datos de sesión inesperados: %+v", sesion)
	}
	if !slices.Equal(sesion.Permisos, []string{"roles:leer", "usuarios:crear"}) {
		t.Fatalf("permisos inesperados: %v", sesion.Permisos)
	}
	claims, err := emisor.VerificarSesion(sesion.Token)
	if err != nil || claims.Subject != sesion.ID || claims.Rol != "administrador" {
		t.Fatalf("el token no refleja la sesión: %+v (%v)", claims, err)
	}
}

func TestIniciarSesionRechazaCredencialesInvalidas(t *testing.T) {
	casos := map[string]struct{ correo, clave string }{
		"correo inexistente":          {"nadie@base-tecnica.test", claveDePrueba},
		"clave incorrecta":            {"admin@base-tecnica.test", "otra-clave"},
		"cuenta inactiva":             {"baja@base-tecnica.test", claveDePrueba},
		"inexistente con clave larga": {"nadie@base-tecnica.test", strings.Repeat("x", auth.MaxBytesClave+10)},
	}
	for nombre, caso := range casos {
		t.Run(nombre, func(t *testing.T) {
			_, err := NuevasSesiones(nuevosDatos(t, claveDePrueba), nuevoEmisor(t)).Iniciar(context.Background(), caso.correo, caso.clave)
			if !errors.Is(err, ErrCredencialesInvalidas) {
				t.Fatalf("se esperaba ErrCredencialesInvalidas, llegó %v", err)
			}
		})
	}
}

// bcrypt solo considera 72 bytes: sin el control, cualquier sufijo sería aceptado.
func TestIniciarSesionRechazaSufijoSobreElLimite(t *testing.T) {
	claveDe72 := strings.Repeat("a", auth.MaxBytesClave)
	datos := nuevosDatos(t, claveDe72)
	sesiones := NuevasSesiones(datos, nuevoEmisor(t))

	if _, err := sesiones.Iniciar(context.Background(), "admin@base-tecnica.test", claveDe72); err != nil {
		t.Fatalf("la clave de 72 bytes exactos debe funcionar: %v", err)
	}
	_, err := sesiones.Iniciar(context.Background(), "admin@base-tecnica.test", claveDe72+"sufijo")
	if !errors.Is(err, ErrCredencialesInvalidas) {
		t.Fatalf("se aceptó una clave distinta que solo coincide en los primeros 72 bytes: %v", err)
	}
}

func TestIniciarSesionDistingueFallosDeBaseDeDatos(t *testing.T) {
	fallo := errors.New("conexión rechazada")

	datos := nuevosDatos(t, claveDePrueba)
	datos.errBusqueda = fallo
	_, err := NuevasSesiones(datos, nuevoEmisor(t)).Iniciar(context.Background(), "admin@base-tecnica.test", claveDePrueba)
	if !errors.Is(err, fallo) || errors.Is(err, ErrCredencialesInvalidas) {
		t.Fatalf("un fallo al buscar no debe parecer credenciales inválidas: %v", err)
	}

	datos = nuevosDatos(t, claveDePrueba)
	datos.errPermisos = fallo
	_, err = NuevasSesiones(datos, nuevoEmisor(t)).Iniciar(context.Background(), "admin@base-tecnica.test", claveDePrueba)
	if !errors.Is(err, fallo) {
		t.Fatalf("un fallo al listar permisos debe propagarse: %v", err)
	}
}

func TestIniciarSesionConRolSinPermisos(t *testing.T) {
	datos := nuevosDatos(t, claveDePrueba)
	datos.permisos = nil
	sesion, err := NuevasSesiones(datos, nuevoEmisor(t)).Iniciar(context.Background(), "admin@base-tecnica.test", claveDePrueba)
	if err != nil {
		t.Fatal(err)
	}
	if sesion.Permisos == nil || len(sesion.Permisos) != 0 {
		t.Fatalf("se esperaba una lista vacía y no nula: %#v", sesion.Permisos)
	}
}
