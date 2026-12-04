package e2e

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
)

const claveMatrizE2E = "clave-matriz-e2e"

// endpointProtegido describe una operación y el permiso que exige según el contrato.
type endpointProtegido struct {
	nombre  string
	permiso string
	metodo  string
	ruta    string
	// cuerpo recibe el nombre de la fila para que cada alta use un correo distinto.
	cuerpo func(fila string) string
}

// filaMatriz es quien hace la petición y el código esperado en cada endpoint, en el mismo orden.
type filaMatriz struct {
	nombre    string
	esperados []int
}

// TestMatrizDeAcceso prueba cada rol contra cada endpoint protegido con el binario real y PostgreSQL.
func TestMatrizDeAcceso(t *testing.T) {
	binario := os.Getenv("SERVICIO_BIN")
	if binario == "" {
		t.Skip("es una prueba e2e: se corre con pnpm test:e2e:api")
	}

	ctx := context.Background()
	baseDatos := levantarPostgres(t, ctx)
	urlBaseDatos, err := baseDatos.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		t.Fatal(err)
	}
	conexion := conectarBase(t, ctx, urlBaseDatos)
	aplicarMigraciones(t, ctx, conexion)
	idObjetivo := crearCuenta(t, ctx, conexion, "objetivo-matriz@base-tecnica.test", "invitado", claveMatrizE2E, true)
	_, direccion, _ := levantarServicio(t, binario, urlBaseDatos)

	rutaObjetivo := rutaUsuarios + "/" + idObjetivo
	endpoints := []endpointProtegido{
		{"listar usuarios", "usuarios:leer", http.MethodGet, rutaUsuarios, nil},
		{"obtener usuario", "usuarios:leer", http.MethodGet, rutaObjetivo, nil},
		{"crear usuario", "usuarios:crear", http.MethodPost, rutaUsuarios, func(fila string) string {
			return cuerpoNuevoUsuario("alta-"+fila+"@base-tecnica.test", "Alta "+fila, claveMatrizE2E, "invitado")
		}},
		{"actualizar usuario", "usuarios:editar", http.MethodPatch, rutaObjetivo, func(fila string) string {
			return fmt.Sprintf(`{"nombre":"Editado por %s"}`, fila)
		}},
		{"listar roles", "roles:leer", http.MethodGet, rutaRoles, nil},
	}

	const ok, creado, sinSesion, prohibido = http.StatusOK, http.StatusCreated, http.StatusUnauthorized, http.StatusForbidden
	matriz := []filaMatriz{
		{"administrador", []int{ok, ok, creado, ok, ok}},
		{"operador", []int{ok, ok, prohibido, prohibido, ok}},
		{"auditor", []int{ok, ok, prohibido, prohibido, ok}},
		{"invitado", []int{prohibido, prohibido, prohibido, prohibido, prohibido}},
		{"sin-sesion", []int{sinSesion, sinSesion, sinSesion, sinSesion, sinSesion}},
		{"token-alterado", []int{sinSesion, sinSesion, sinSesion, sinSesion, sinSesion}},
		{"administrador-desactivado", []int{sinSesion, sinSesion, sinSesion, sinSesion, sinSesion}},
	}

	clientes := prepararClientesMatriz(t, ctx, conexion, direccion)
	for _, fila := range matriz {
		cliente := clientes[fila.nombre]
		for i, endpoint := range endpoints {
			cuerpo := ""
			if endpoint.cuerpo != nil {
				cuerpo = endpoint.cuerpo(fila.nombre)
			}
			codigo, datos := cliente.enviar(endpoint.metodo, endpoint.ruta, cuerpo)
			if codigo != fila.esperados[i] {
				t.Errorf("%s en %s (%s): se esperaba %d y llegó %d %s",
					fila.nombre, endpoint.nombre, endpoint.permiso, fila.esperados[i], codigo, datos)
			}
		}
	}
}

// prepararClientesMatriz crea una cuenta por rol, inicia sus sesiones y arma los casos sin sesión válida.
func prepararClientesMatriz(t *testing.T, ctx context.Context, conexion *pgx.Conn, direccion string) map[string]*clienteE2E {
	t.Helper()
	clientes := map[string]*clienteE2E{}
	for _, rol := range []string{"administrador", "operador", "auditor", "invitado"} {
		correo := rol + "-matriz@base-tecnica.test"
		crearCuenta(t, ctx, conexion, correo, rol, claveMatrizE2E, true)
		clientes[rol] = sesionIniciada(t, direccion, correo)
	}

	clientes["sin-sesion"] = nuevoCliente(t, direccion)

	// Mismo token del administrador con el primer carácter de la firma cambiado.
	// No se toca el último: en base64url puede llevar bits de relleno que no cambian la firma.
	alterado := nuevoCliente(t, direccion)
	token := clientes["administrador"].sesion
	inicioFirma := strings.LastIndex(token, ".") + 1
	reemplazo := "A"
	if token[inicioFirma] == 'A' {
		reemplazo = "B"
	}
	alterado.sesion = token[:inicioFirma] + reemplazo + token[inicioFirma+1:]
	clientes["token-alterado"] = alterado

	// Inicia sesión y luego se desactiva: el token sigue firmado y vigente, la cuenta no.
	const correoDesactivado = "administrador-desactivado-matriz@base-tecnica.test"
	crearCuenta(t, ctx, conexion, correoDesactivado, "administrador", claveMatrizE2E, true)
	clientes["administrador-desactivado"] = sesionIniciada(t, direccion, correoDesactivado)
	if _, err := conexion.Exec(ctx, "UPDATE usuarios SET activo = false WHERE correo = $1", correoDesactivado); err != nil {
		t.Fatal(err)
	}
	return clientes
}

func sesionIniciada(t *testing.T, direccion, correo string) *clienteE2E {
	t.Helper()
	cliente := nuevoCliente(t, direccion)
	if codigo := cliente.iniciarSesion(correo, claveMatrizE2E); codigo != http.StatusOK {
		t.Fatalf("no se pudo iniciar sesión con %s: %d", correo, codigo)
	}
	return cliente
}
