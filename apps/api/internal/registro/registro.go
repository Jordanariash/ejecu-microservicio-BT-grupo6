// Package registro arma los logs estructurados del servicio y la correlación por petición.
package registro

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"log/slog"
	"net/http"
	"regexp"
	"strings"
	"time"
)

// CabeceraIDPeticion es la cabecera con la que el gateway y los servicios correlacionan una petición.
const CabeceraIDPeticion = "X-Request-Id"

// Un id recibido se acepta solo con caracteres seguros y largo acotado. Así no se puede
// inyectar texto arbitrario en los logs ni inflarlos con una cabecera enorme.
var idPeticionValido = regexp.MustCompile(`^[A-Za-z0-9._:-]{1,128}$`)

type claveIDPeticion struct{}

// ConIDPeticion devuelve un contexto que lleva el id de la petición.
func ConIDPeticion(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, claveIDPeticion{}, id)
}

// IDPeticion devuelve el id de la petición guardado en el contexto, o "" si no hay.
func IDPeticion(ctx context.Context) string {
	id, _ := ctx.Value(claveIDPeticion{}).(string)
	return id
}

// NuevoLogger escribe JSON en el destino e incluye request_id en todo log que reciba
// el contexto de una petición (slog.InfoContext, slog.ErrorContext, etc.).
func NuevoLogger(manejador slog.Handler) *slog.Logger {
	return slog.New(manejadorConPeticion{manejador})
}

type manejadorConPeticion struct {
	slog.Handler
}

func (m manejadorConPeticion) Handle(ctx context.Context, registro slog.Record) error {
	if id := IDPeticion(ctx); id != "" {
		registro.AddAttrs(slog.String("request_id", id))
	}
	return m.Handler.Handle(ctx, registro)
}

func (m manejadorConPeticion) WithAttrs(atributos []slog.Attr) slog.Handler {
	return manejadorConPeticion{m.Handler.WithAttrs(atributos)}
}

func (m manejadorConPeticion) WithGroup(nombre string) slog.Handler {
	return manejadorConPeticion{m.Handler.WithGroup(nombre)}
}

// Peticiones asigna un id a cada petición, lo devuelve en X-Request-Id y escribe un log
// al terminar con método, ruta, estado y duración. Nunca registra la consulta, las
// cabeceras, las cookies ni el cuerpo: ahí viajan claves y tokens.
func Peticiones(siguiente http.Handler) http.Handler {
	return http.HandlerFunc(func(respuesta http.ResponseWriter, peticion *http.Request) {
		inicio := time.Now()

		id := peticion.Header.Get(CabeceraIDPeticion)
		if !idPeticionValido.MatchString(id) {
			id = nuevoIDPeticion()
		}
		respuesta.Header().Set(CabeceraIDPeticion, id)

		peticion = peticion.WithContext(ConIDPeticion(peticion.Context(), id))
		registro := &respuestaRegistrada{ResponseWriter: respuesta, estado: http.StatusOK}
		siguiente.ServeHTTP(registro, peticion)

		nivel := slog.LevelInfo
		if registro.estado >= http.StatusInternalServerError {
			nivel = slog.LevelError
		}
		slog.LogAttrs(peticion.Context(), nivel, "petición atendida",
			slog.String("metodo", peticion.Method),
			slog.String("ruta", rutaRegistrada(peticion)),
			slog.Int("estado", registro.estado),
			slog.Float64("duracion_ms", float64(time.Since(inicio).Microseconds())/1000),
		)
	})
}

// rutaRegistrada usa el patrón de la ruta (/api/usuarios/{id}) cuando el enrutador lo
// conoce, para agrupar los logs sin depender de los ids de cada petición.
func rutaRegistrada(peticion *http.Request) string {
	if peticion.Pattern == "" {
		return peticion.URL.Path
	}
	// El patrón puede venir con el método delante: "GET /api/usuarios/{id}".
	_, ruta, conMetodo := strings.Cut(peticion.Pattern, " ")
	if conMetodo {
		return ruta
	}
	return peticion.Pattern
}

func nuevoIDPeticion() string {
	var bytes [16]byte
	// rand.Read no falla en las plataformas soportadas (Go 1.24+).
	_, _ = rand.Read(bytes[:])
	return hex.EncodeToString(bytes[:])
}

// respuestaRegistrada recuerda el estado HTTP que escribió el handler.
type respuestaRegistrada struct {
	http.ResponseWriter
	estado     int
	escribioYa bool
}

func (r *respuestaRegistrada) WriteHeader(estado int) {
	if !r.escribioYa {
		r.estado = estado
		r.escribioYa = true
	}
	r.ResponseWriter.WriteHeader(estado)
}

func (r *respuestaRegistrada) Write(datos []byte) (int, error) {
	r.escribioYa = true
	return r.ResponseWriter.Write(datos)
}

// Unwrap permite que http.ResponseController llegue a la respuesta original.
func (r *respuestaRegistrada) Unwrap() http.ResponseWriter {
	return r.ResponseWriter
}
