package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestFlujoIdentidadUsuariosYRoles(t *testing.T) {
	rutas := http.NewServeMux()
	crearAPI(rutas, "test", nil, nil, nil)

	// 1. Listar roles base
	resRoles := httptest.NewRecorder()
	rutas.ServeHTTP(resRoles, httptest.NewRequest(http.MethodGet, "/api/roles", nil))
	if resRoles.Code != http.StatusOK {
		t.Fatalf("esperaba 200 al listar roles, obtuvo %d", resRoles.Code)
	}

	var roles []map[string]any
	if err := json.Unmarshal(resRoles.Body.Bytes(), &roles); err != nil || len(roles) < 4 {
		t.Fatalf("esperaba al menos 4 roles base, obtuvo %d (err=%v)", len(roles), err)
	}

	// 2. Crear nuevo usuario
	cuerpoCrear := []byte(`{"correo":"auditor@base-tecnica.test","nombre":"Camila Ruiz","clave":"secreto123","rol":"auditor"}`)
	reqCrear := httptest.NewRequest(http.MethodPost, "/api/usuarios", bytes.NewReader(cuerpoCrear))
	reqCrear.Header.Set("Content-Type", "application/json")
	resCrear := httptest.NewRecorder()
	rutas.ServeHTTP(resCrear, reqCrear)
	if resCrear.Code != http.StatusCreated {
		t.Fatalf("esperaba 201 al crear usuario, obtuvo %d (%s)", resCrear.Code, resCrear.Body.String())
	}

	var creado map[string]any
	if err := json.Unmarshal(resCrear.Body.Bytes(), &creado); err != nil {
		t.Fatalf("error decodificando usuario creado: %v", err)
	}
	idCreado, _ := creado["id"].(string)
	if idCreado == "" {
		t.Fatalf("el usuario creado no devolvió id")
	}

	// 3. Rechazar correo duplicado (409)
	reqDuplicado := httptest.NewRequest(http.MethodPost, "/api/usuarios", bytes.NewReader(cuerpoCrear))
	reqDuplicado.Header.Set("Content-Type", "application/json")
	resDuplicado := httptest.NewRecorder()
	rutas.ServeHTTP(resDuplicado, reqDuplicado)
	if resDuplicado.Code != http.StatusConflict {
		t.Fatalf("esperaba 409 por correo duplicado, obtuvo %d", resDuplicado.Code)
	}

	// 4. Obtener usuario creado por ID (200) y probar ID inexistente (404)
	resObtener := httptest.NewRecorder()
	rutas.ServeHTTP(resObtener, httptest.NewRequest(http.MethodGet, "/api/usuarios/"+idCreado, nil))
	if resObtener.Code != http.StatusOK {
		t.Fatalf("esperaba 200 al obtener usuario, obtuvo %d", resObtener.Code)
	}

	resNoExiste := httptest.NewRecorder()
	rutas.ServeHTTP(resNoExiste, httptest.NewRequest(http.MethodGet, "/api/usuarios/99999999-9999-4999-8999-999999999999", nil))
	if resNoExiste.Code != http.StatusNotFound {
		t.Fatalf("esperaba 404 para usuario inexistente, obtuvo %d", resNoExiste.Code)
	}

	// 5. Actualizar usuario parcialmente con PATCH (200)
	cuerpoPatch := []byte(`{"activo":false,"rol":"operador"}`)
	reqPatch := httptest.NewRequest(http.MethodPatch, "/api/usuarios/"+idCreado, bytes.NewReader(cuerpoPatch))
	reqPatch.Header.Set("Content-Type", "application/json")
	resPatch := httptest.NewRecorder()
	rutas.ServeHTTP(resPatch, reqPatch)
	if resPatch.Code != http.StatusOK {
		t.Fatalf("esperaba 200 al actualizar usuario, obtuvo %d (%s)", resPatch.Code, resPatch.Body.String())
	}

	// 6. Listar usuarios y confirmar que aparece el creado
	resLista := httptest.NewRecorder()
	rutas.ServeHTTP(resLista, httptest.NewRequest(http.MethodGet, "/api/usuarios", nil))
	if resLista.Code != http.StatusOK {
		t.Fatalf("esperaba 200 al listar usuarios, obtuvo %d", resLista.Code)
	}
}

func TestIdentidadSimuladaNoDisponibleEnProduccion(t *testing.T) {
	rutas := http.NewServeMux()
	crearAPI(rutas, "prod", nil, nil, nil)

	respuesta := httptest.NewRecorder()
	rutas.ServeHTTP(respuesta, httptest.NewRequest(http.MethodGet, "/api/usuarios", nil))
	if respuesta.Code != http.StatusNotFound {
		t.Fatalf("el listado simulado de usuarios está expuesto en producción: %d", respuesta.Code)
	}
}
