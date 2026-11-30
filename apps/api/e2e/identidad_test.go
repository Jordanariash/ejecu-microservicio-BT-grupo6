package e2e

import (
	"encoding/json"
	"io"
	"net/http"
	"strconv"
	"strings"
	"testing"
	"time"
)

func probarIdentidad(t *testing.T, direccion string, reporte *strings.Builder) {
	t.Helper()

	cliente := http.Client{Timeout: 5 * time.Second}
	pedir := func(paso, metodo, ruta, cuerpo string) (int, []byte) {
		t.Helper()
		peticion, err := http.NewRequest(metodo, direccion+ruta, strings.NewReader(cuerpo))
		if err != nil {
			t.Fatal(err)
		}
		if cuerpo != "" {
			peticion.Header.Set("Content-Type", "application/json")
		}
		respuesta, err := cliente.Do(peticion)
		if err != nil {
			t.Fatal(err)
		}
		defer respuesta.Body.Close()

		datos, err := io.ReadAll(respuesta.Body)
		if err != nil {
			t.Fatal(err)
		}
		anotar(reporte, paso, strconv.Itoa(respuesta.StatusCode))
		return respuesta.StatusCode, datos
	}

	const rutaUsuarios = "/api/usuarios"
	const idInexistente = "/api/usuarios/99999999-9999-4999-8999-999999999999"

	pedir("Listar roles base", http.MethodGet, "/api/roles", "")
	pedir("Listar usuarios iniciales", http.MethodGet, rutaUsuarios, "")

	const nuevoUsuario = `{"correo":"auditor@base-tecnica.test","nombre":"Camila Ruiz","clave":"secreto123","rol":"auditor"}`
	_, cuerpoCreado := pedir("Crear usuario válido", http.MethodPost, rutaUsuarios, nuevoUsuario)
	pedir("Crear usuario con correo duplicado", http.MethodPost, rutaUsuarios, nuevoUsuario)
	pedir("Crear usuario con rol inexistente", http.MethodPost, rutaUsuarios, `{"correo":"otro@base-tecnica.test","nombre":"Otro","clave":"secreto123","rol":"superadmin"}`)

	var creado struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(cuerpoCreado, &creado); err != nil || creado.ID == "" {
		t.Fatalf("no se pudo obtener el id del usuario creado: %v", err)
	}

	rutaCreado := rutaUsuarios + "/" + creado.ID
	pedir("Consultar usuario creado", http.MethodGet, rutaCreado, "")
	pedir("Consultar usuario inexistente", http.MethodGet, idInexistente, "")
	pedir("Actualizar usuario existente", http.MethodPatch, rutaCreado, `{"nombre":"Camila R.","rol":"operador","activo":false}`)
	pedir("Actualizar usuario con rol inválido", http.MethodPatch, rutaCreado, `{"rol":"inexistente"}`)
	pedir("Actualizar usuario inexistente", http.MethodPatch, idInexistente, `{"activo":true}`)
}
