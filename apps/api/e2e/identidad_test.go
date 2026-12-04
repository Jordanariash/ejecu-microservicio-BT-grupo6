package e2e

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"golang.org/x/crypto/bcrypt"
)

const (
	correoAdminE2E = "admin-e2e@base-tecnica.test"
	claveAdminE2E  = "clave-admin-e2e"
	claveNuevaE2E  = "clave-cuenta-nueva-e2e"
	rutaUsuarios   = "/api/usuarios"
	rutaRoles      = "/api/roles"
	idInexistente  = "99999999-9999-4999-8999-999999999999"
)

// clienteE2E envía peticiones con la cookie de sesión que se le asigne.
type clienteE2E struct {
	t         *testing.T
	direccion string
	sesion    string
	http      http.Client
}

func nuevoCliente(t *testing.T, direccion string) *clienteE2E {
	return &clienteE2E{t: t, direccion: direccion, http: http.Client{Timeout: 10 * time.Second}}
}

func (c *clienteE2E) enviar(metodo, ruta, cuerpo string) (int, []byte) {
	c.t.Helper()
	peticion, err := http.NewRequest(metodo, c.direccion+ruta, strings.NewReader(cuerpo))
	if err != nil {
		c.t.Fatal(err)
	}
	if cuerpo != "" {
		peticion.Header.Set("Content-Type", "application/json")
	}
	if c.sesion != "" {
		peticion.AddCookie(&http.Cookie{Name: "sesion", Value: c.sesion})
	}

	respuesta, err := c.http.Do(peticion)
	if err != nil {
		c.t.Fatal(err)
	}
	defer respuesta.Body.Close()
	datos, err := io.ReadAll(respuesta.Body)
	if err != nil {
		c.t.Fatal(err)
	}
	return respuesta.StatusCode, datos
}

// iniciarSesion devuelve el código de la respuesta y, si fue 200, deja la cookie en el cliente.
func (c *clienteE2E) iniciarSesion(correo, clave string) int {
	c.t.Helper()
	cuerpo := fmt.Sprintf(`{"correo":%q,"clave":%q}`, correo, clave)
	peticion, err := http.NewRequest(http.MethodPost, c.direccion+"/api/sesiones", strings.NewReader(cuerpo))
	if err != nil {
		c.t.Fatal(err)
	}
	peticion.Header.Set("Content-Type", "application/json")

	respuesta, err := c.http.Do(peticion)
	if err != nil {
		c.t.Fatal(err)
	}
	defer respuesta.Body.Close()
	for _, cookie := range respuesta.Cookies() {
		if cookie.Name == "sesion" && respuesta.StatusCode == http.StatusOK {
			c.sesion = cookie.Value
		}
	}
	return respuesta.StatusCode
}

type usuarioE2E struct {
	ID     string `json:"id"`
	Correo string `json:"correo"`
	Nombre string `json:"nombre"`
	Rol    string `json:"rol"`
	Activo bool   `json:"activo"`
}

func leerUsuario(t *testing.T, datos []byte) usuarioE2E {
	t.Helper()
	var usuario usuarioE2E
	if err := json.Unmarshal(datos, &usuario); err != nil || usuario.ID == "" {
		t.Fatalf("respuesta de usuario inválida: %v %s", err, datos)
	}
	return usuario
}

func cuerpoNuevoUsuario(correo, nombre, clave, rol string) string {
	return fmt.Sprintf(`{"correo":%q,"nombre":%q,"clave":%q,"rol":%q}`, correo, nombre, clave, rol)
}

func probarIdentidad(t *testing.T, ctx context.Context, conexion *pgx.Conn, direccion string, reporte *strings.Builder) {
	t.Helper()
	idAdmin := crearCuenta(t, ctx, conexion, correoAdminE2E, "administrador", claveAdminE2E, true)

	paso := func(nombre string, codigo int) {
		anotar(reporte, nombre, strconv.Itoa(codigo))
	}

	anonimo := nuevoCliente(t, direccion)
	codigo, _ := anonimo.enviar(http.MethodGet, rutaRoles, "")
	paso("Listar roles sin sesión", codigo)

	admin := nuevoCliente(t, direccion)
	paso("Inicio de sesión del administrador", admin.iniciarSesion(correoAdminE2E, claveAdminE2E))

	codigo, datos := admin.enviar(http.MethodGet, rutaRoles, "")
	paso("Listar roles con sus permisos", codigo)
	verificarRolesDesdeBase(t, datos)

	codigo, _ = admin.enviar(http.MethodGet, rutaUsuarios, "")
	paso("Listar usuarios", codigo)

	// Correo con mayúsculas y espacios: se guarda normalizado.
	codigo, datos = admin.enviar(http.MethodPost, rutaUsuarios, cuerpoNuevoUsuario("  Nueva.Cuenta@Base-Tecnica.test ", " Nueva Cuenta ", claveNuevaE2E, "operador"))
	paso("Crear usuario válido", codigo)
	creado := leerUsuario(t, datos)
	if creado.Correo != "nueva.cuenta@base-tecnica.test" || creado.Nombre != "Nueva Cuenta" || creado.Rol != "operador" || !creado.Activo {
		t.Fatalf("el usuario creado no quedó normalizado: %+v", creado)
	}
	verificarHashGuardado(t, ctx, conexion, creado.ID, reporte)

	nueva := nuevoCliente(t, direccion)
	paso("Inicio de sesión con la cuenta creada", nueva.iniciarSesion(creado.Correo, claveNuevaE2E))
	codigo, _ = nueva.enviar(http.MethodGet, rutaUsuarios, "")
	paso("La cuenta creada (operador) lista usuarios", codigo)
	codigo, _ = nueva.enviar(http.MethodPost, rutaUsuarios, cuerpoNuevoUsuario("intruso@base-tecnica.test", "Intruso", claveNuevaE2E, "administrador"))
	paso("La cuenta creada (operador) intenta crear un administrador", codigo)

	codigo, _ = admin.enviar(http.MethodPost, rutaUsuarios, cuerpoNuevoUsuario("NUEVA.CUENTA@base-tecnica.test", "Copia", claveNuevaE2E, "operador"))
	paso("Crear usuario con el mismo correo en mayúsculas", codigo)
	codigo, _ = admin.enviar(http.MethodPost, rutaUsuarios, cuerpoNuevoUsuario("otro@base-tecnica.test", "Otro", claveNuevaE2E, "superadmin"))
	paso("Crear usuario con rol inexistente", codigo)
	codigo, _ = admin.enviar(http.MethodPost, rutaUsuarios, cuerpoNuevoUsuario("otro@base-tecnica.test", "   ", claveNuevaE2E, "operador"))
	paso("Crear usuario con nombre en blanco", codigo)
	codigo, _ = admin.enviar(http.MethodPost, rutaUsuarios, cuerpoNuevoUsuario("otro@base-tecnica.test", "Otro", strings.Repeat("c", 73), "operador"))
	paso("Crear usuario con clave de 73 bytes", codigo)

	rutaCreado := rutaUsuarios + "/" + creado.ID
	codigo, _ = admin.enviar(http.MethodGet, rutaCreado, "")
	paso("Consultar usuario creado", codigo)
	codigo, _ = admin.enviar(http.MethodGet, rutaUsuarios+"/"+idInexistente, "")
	paso("Consultar usuario inexistente", codigo)

	codigo, _ = admin.enviar(http.MethodPatch, rutaCreado, `{"nombre":"Cuenta Renombrada"}`)
	paso("Renombrar usuario", codigo)
	codigo, _ = admin.enviar(http.MethodPatch, rutaCreado, `{"rol":"superadmin"}`)
	paso("Actualizar usuario con rol inexistente", codigo)
	codigo, _ = admin.enviar(http.MethodPatch, rutaUsuarios+"/"+idInexistente, `{"nombre":"Nadie"}`)
	paso("Actualizar usuario inexistente", codigo)

	codigo, datos = admin.enviar(http.MethodPatch, rutaCreado, `{"activo":false}`)
	paso("Desactivar usuario", codigo)
	desactivado := leerUsuario(t, datos)
	if desactivado.Activo || desactivado.Nombre != "Cuenta Renombrada" || desactivado.Rol != "operador" {
		t.Fatalf("desactivar cambió más campos de los pedidos: %+v", desactivado)
	}

	// El token de la cuenta sigue firmado y vigente, pero la cuenta ya no.
	codigo, _ = nueva.enviar(http.MethodGet, rutaUsuarios, "")
	paso("La sesión previa de la cuenta desactivada lista usuarios", codigo)
	paso("Inicio de sesión con la cuenta desactivada", nuevoCliente(t, direccion).iniciarSesion(creado.Correo, claveNuevaE2E))

	// Quien administra no puede dejarse sin acceso a sí mismo.
	rutaAdmin := rutaUsuarios + "/" + idAdmin
	codigo, _ = admin.enviar(http.MethodPatch, rutaAdmin, `{"activo":false}`)
	paso("El administrador intenta desactivar su propia cuenta", codigo)
	codigo, _ = admin.enviar(http.MethodPatch, rutaAdmin, `{"rol":"invitado"}`)
	paso("El administrador intenta quitarse el rol", codigo)
	codigo, _ = admin.enviar(http.MethodGet, rutaUsuarios, "")
	paso("El administrador sigue listando usuarios", codigo)

	probarAltasSimultaneas(t, ctx, conexion, admin, reporte)
	verificarAuditoria(t, ctx, conexion, idAdmin, reporte)
}

// verificarRolesDesdeBase confirma que el catálogo sale de PostgreSQL y no de datos fijos.
func verificarRolesDesdeBase(t *testing.T, datos []byte) {
	t.Helper()
	var roles []struct {
		Nombre   string   `json:"nombre"`
		Permisos []string `json:"permisos"`
	}
	if err := json.Unmarshal(datos, &roles); err != nil {
		t.Fatal(err)
	}
	permisos := map[string][]string{}
	for _, rol := range roles {
		permisos[rol.Nombre] = rol.Permisos
	}

	esperados := map[string][]string{
		"administrador": {"auditoria:leer", "roles:leer", "sesiones:leer", "usuarios:crear", "usuarios:editar", "usuarios:leer"},
		"auditor":       {"auditoria:leer", "roles:leer", "sesiones:leer", "usuarios:leer"},
		"invitado":      {"sesiones:leer"},
		"operador":      {"roles:leer", "sesiones:leer", "usuarios:leer"},
	}
	if len(permisos) != len(esperados) {
		t.Fatalf("catálogo de roles inesperado: %v", permisos)
	}
	for rol, esperado := range esperados {
		if !slices.Equal(permisos[rol], esperado) {
			t.Fatalf("permisos de %s: se esperaba %v y llegó %v", rol, esperado, permisos[rol])
		}
	}
}

// verificarHashGuardado revisa en la tabla que la clave quedó como hash bcrypt con el costo del servicio.
func verificarHashGuardado(t *testing.T, ctx context.Context, conexion *pgx.Conn, id string, reporte *strings.Builder) {
	t.Helper()
	var hash string
	if err := conexion.QueryRow(ctx, "SELECT clave_hash FROM usuarios WHERE id = $1", id).Scan(&hash); err != nil {
		t.Fatal(err)
	}
	costo, err := bcrypt.Cost([]byte(hash))
	if err != nil {
		t.Fatalf("la clave no quedó guardada como hash bcrypt: %v", err)
	}
	if bcrypt.CompareHashAndPassword([]byte(hash), []byte(claveNuevaE2E)) != nil {
		t.Fatal("el hash guardado no corresponde a la clave enviada")
	}
	anotar(reporte, "Costo bcrypt del hash guardado en PostgreSQL", strconv.Itoa(costo))
}

// probarAltasSimultaneas envía a la vez dos altas con el mismo correo en distinta capitalización:
// el índice único sobre lower(correo) debe dejar pasar solo una.
func probarAltasSimultaneas(t *testing.T, ctx context.Context, conexion *pgx.Conn, admin *clienteE2E, reporte *strings.Builder) {
	t.Helper()
	correos := []string{"carrera@base-tecnica.test", "CARRERA@base-tecnica.test"}

	codigos := make([]int, len(correos))
	partida := make(chan struct{})
	var grupo sync.WaitGroup
	for i, correo := range correos {
		grupo.Go(func() {
			<-partida
			codigos[i], _ = admin.enviar(http.MethodPost, rutaUsuarios, cuerpoNuevoUsuario(correo, "Carrera", claveNuevaE2E, "invitado"))
		})
	}
	close(partida)
	grupo.Wait()

	slices.Sort(codigos)
	var filas int
	if err := conexion.QueryRow(ctx, "SELECT count(*) FROM usuarios WHERE lower(correo) = 'carrera@base-tecnica.test'").Scan(&filas); err != nil {
		t.Fatal(err)
	}
	anotar(reporte, "Dos altas simultáneas con el mismo correo", fmt.Sprintf("%v, %d fila en PostgreSQL", codigos, filas))
}

// verificarAuditoria lista lo que quedó registrado a nombre del administrador. Las operaciones
// rechazadas no dejan registro, porque la auditoría va en la misma transacción que el cambio.
func verificarAuditoria(t *testing.T, ctx context.Context, conexion *pgx.Conn, idAdmin string, reporte *strings.Builder) {
	t.Helper()
	filas, err := conexion.Query(ctx, `
		SELECT a.accion, a.recurso, a.detalle::text, u.id IS NOT NULL
		FROM auditoria a
		LEFT JOIN usuarios u ON u.id::text = a.recurso_id
		WHERE a.usuario_id = $1
		ORDER BY a.creado_en, a.id`, idAdmin)
	if err != nil {
		t.Fatal(err)
	}
	defer filas.Close()

	reporte.WriteString("- Auditoría registrada a nombre del administrador:\n")
	for filas.Next() {
		var accion, recurso, detalle string
		var recursoExiste bool
		if err := filas.Scan(&accion, &recurso, &detalle, &recursoExiste); err != nil {
			t.Fatal(err)
		}
		if !recursoExiste {
			t.Fatalf("el registro %s no apunta a un usuario existente", accion)
		}
		if strings.Contains(detalle, "clave") || strings.Contains(detalle, "$2") {
			t.Fatalf("la auditoría guardó datos de la clave: %s", detalle)
		}
		fmt.Fprintf(reporte, "  - %s %s %s\n", accion, recurso, detalle)
	}
	if err := filas.Err(); err != nil {
		t.Fatal(err)
	}
}
