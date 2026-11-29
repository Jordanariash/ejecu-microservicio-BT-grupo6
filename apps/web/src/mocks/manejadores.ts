import { http, HttpResponse } from "msw"
import type { components } from "../tipos-api"

type EntradaLogin = components["schemas"]["EntradaInicioSesionBody"]
type Sesion = components["schemas"]["Sesion"]

const sesionDemo: Sesion = {
  id: "11111111-1111-1111-1111-111111111111",
  correo: "operador@base-tecnica.test",
  rol: "operador",
  permisos: ["sesiones:leer", "usuarios:leer"],
}

let sesionActiva: Sesion | null = null

export const manejadores = [
  http.post("/api/sesiones", async ({ request }) => {
    const datos = (await request.json()) as EntradaLogin

    if (datos.correo === "operador@base-tecnica.test" && datos.clave === "demo") {
      sesionActiva = sesionDemo
      return HttpResponse.json(sesionActiva, { status: 200 })
    }

    return HttpResponse.json(
      {
        title: "Credenciales inválidas",
        status: 401,
        detail: "El correo o la contraseña no son correctos.",
      },
      { status: 401 },
    )
  }),

  http.get("/api/sesiones/actual", () => {
    if (!sesionActiva) {
      return HttpResponse.json(
        {
          title: "No autenticado",
          status: 401,
          detail: "No hay una sesión activa.",
        },
        { status: 401 },
      )
    }
    return HttpResponse.json(sesionActiva, { status: 200 })
  }),

  http.delete("/api/sesiones", () => {
    sesionActiva = null
    return new HttpResponse(null, { status: 204 })
  }),
]
