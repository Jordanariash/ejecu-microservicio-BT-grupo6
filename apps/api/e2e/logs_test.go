package e2e

import (
	"bufio"
	"encoding/json"
	"fmt"
	"net/http"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"
)

const (
	idSaludE2E    = "e2e-salud-1"
	idLoginE2E    = "e2e-login-1"
	idSinBaseE2E  = "e2e-sin-base-1"
	cabeceraIDE2E = "X-Request-Id"
)

var idGenerado = regexp.MustCompile(`^[0-9a-f]{32}$`)

// pedirConID envía la petición con el X-Request-Id indicado ("" para no enviarlo) y devuelve
// la respuesta ya leída. El cuerpo se cierra antes de volver.
func pedirConID(t *testing.T, metodo, url, cuerpo, idPeticion string) *http.Response {
	t.Helper()
	peticion, err := http.NewRequest(metodo, url, strings.NewReader(cuerpo))
	if err != nil {
		t.Fatal(err)
	}
	if cuerpo != "" {
		peticion.Header.Set("Content-Type", "application/json")
	}
	if idPeticion != "" {
		peticion.Header.Set(cabeceraIDE2E, idPeticion)
	}

	cliente := http.Client{Timeout: 5 * time.Second}
	respuesta, err := cliente.Do(peticion)
	if err != nil {
		t.Fatal(err)
	}
	respuesta.Body.Close()
	return respuesta
}

// describirID resume el X-Request-Id devuelto sin poner en el reporte un valor aleatorio.
func describirID(enviado, devuelto string) string {
	switch {
	case devuelto == "":
		return "sin cabecera"
	case devuelto == enviado:
		return "se devuelve el mismo"
	case idGenerado.MatchString(devuelto):
		return "se genera uno de 32 caracteres hexadecimales"
	default:
		return "valor inesperado " + devuelto
	}
}

// probarCorrelacion revisa cómo se asigna el X-Request-Id y devuelve el token de una sesión
// iniciada con un id conocido, para buscarlo luego en los logs.
func probarCorrelacion(t *testing.T, direccion string, reporte *strings.Builder) string {
	t.Helper()
	casos := []struct{ paso, id string }{
		{"X-Request-Id enviado por el cliente", idSaludE2E},
		{"X-Request-Id ausente", ""},
		{"X-Request-Id con espacios", "id con espacios"},
		{"X-Request-Id de 129 caracteres", strings.Repeat("a", 129)},
	}
	for _, caso := range casos {
		respuesta := pedirConID(t, http.MethodGet, direccion+"/healthz", "", caso.id)
		anotar(reporte, caso.paso, describirID(caso.id, respuesta.Header.Get(cabeceraIDE2E)))
	}

	cuerpo := fmt.Sprintf(`{"correo":%q,"clave":%q}`, correoSesionE2E, claveSesionE2E)
	respuesta := pedirConID(t, http.MethodPost, direccion+"/api/sesiones", cuerpo, idLoginE2E)
	for _, cookie := range respuesta.Cookies() {
		if cookie.Name == "sesion" && cookie.Value != "" {
			return cookie.Value
		}
	}
	t.Fatalf("el inicio de sesión con %s no devolvió la cookie: %d", idLoginE2E, respuesta.StatusCode)
	return ""
}

type lineaLog struct {
	Mensaje    string   `json:"msg"`
	Nivel      string   `json:"level"`
	Servicio   string   `json:"servicio"`
	Version    string   `json:"version"`
	IDPeticion string   `json:"request_id"`
	Metodo     string   `json:"metodo"`
	Ruta       string   `json:"ruta"`
	Estado     int      `json:"estado"`
	DuracionMS *float64 `json:"duracion_ms"`
}

// verificarLogs lee lo que escribió el servicio. Se llama después del apagado, cuando el
// proceso ya no escribe.
func verificarLogs(t *testing.T, salida, token string, reporte *strings.Builder) {
	t.Helper()
	var lineas []lineaLog
	escaner := bufio.NewScanner(strings.NewReader(salida))
	for escaner.Scan() {
		var linea lineaLog
		if err := json.Unmarshal(escaner.Bytes(), &linea); err != nil {
			t.Fatalf("línea de log que no es JSON: %s", escaner.Text())
		}
		if linea.Servicio == "" || linea.Version == "" {
			t.Fatalf("línea de log sin servicio o version: %s", escaner.Text())
		}
		lineas = append(lineas, linea)
	}
	anotar(reporte, "Logs del servicio", "todas las líneas son JSON con servicio y version")

	anotar(reporte, "Log de la petición "+idLoginE2E, describirPeticion(lineas, idLoginE2E))
	anotar(reporte, "Logs de la petición "+idSinBaseE2E, strings.Join(mensajesDe(lineas, idSinBaseE2E), " + "))

	rutasUsuario := 0
	for _, linea := range lineas {
		if linea.Mensaje == "petición atendida" && strings.HasPrefix(linea.Ruta, rutaUsuarios+"/") {
			if linea.Ruta != rutaUsuarios+"/{id}" {
				t.Fatalf("la ruta registrada incluye el id: %s", linea.Ruta)
			}
			rutasUsuario++
		}
	}
	anotar(reporte, "Rutas con id en los logs", fmt.Sprintf("se registran como %s/{id} (%d peticiones)", rutaUsuarios, rutasUsuario))

	sensibles := map[string]string{
		"clave de sesión":        claveSesionE2E,
		"clave de 72 bytes":      claveDe72BytesE2E,
		"clave de administrador": claveAdminE2E,
		"clave de cuenta nueva":  claveNuevaE2E,
		"token de sesión":        token,
		"hash bcrypt":            "$2a$",
		"cookie":                 "sesion=",
	}
	var encontrados []string
	for nombre, valor := range sensibles {
		if strings.Contains(salida, valor) {
			encontrados = append(encontrados, nombre)
		}
	}
	slices.Sort(encontrados)
	resultado := "ninguno"
	if len(encontrados) > 0 {
		resultado = strings.Join(encontrados, ", ")
	}
	anotar(reporte, "Claves, hashes, tokens o cookies en los logs", resultado)
}

// describirPeticion resume el log de acceso de una petición sin la duración exacta.
func describirPeticion(lineas []lineaLog, idPeticion string) string {
	for _, linea := range lineas {
		if linea.IDPeticion != idPeticion || linea.Mensaje != "petición atendida" {
			continue
		}
		duracion := "sin duracion_ms"
		if linea.DuracionMS != nil && *linea.DuracionMS >= 0 {
			duracion = "con duracion_ms"
		}
		return fmt.Sprintf("%s metodo=%s ruta=%s estado=%d %s", linea.Nivel, linea.Metodo, linea.Ruta, linea.Estado, duracion)
	}
	return "sin log de acceso"
}

// mensajesDe lista, en orden, los mensajes que llevan el request_id indicado.
func mensajesDe(lineas []lineaLog, idPeticion string) []string {
	var mensajes []string
	for _, linea := range lineas {
		if linea.IDPeticion == idPeticion {
			mensaje := linea.Nivel + " " + linea.Mensaje
			if linea.Estado != 0 {
				mensaje += fmt.Sprintf(" estado=%d", linea.Estado)
			}
			mensajes = append(mensajes, mensaje)
		}
	}
	if len(mensajes) == 0 {
		return []string{"ninguno"}
	}
	return mensajes
}
