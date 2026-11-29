import type { components } from "../../tipos-api"

export type EntradaInicioSesion = components["schemas"]["EntradaInicioSesionBody"]
export type Sesion = components["schemas"]["Sesion"]
type ErrorApi = components["schemas"]["ErrorModel"]

export async function iniciarSesion(credenciales: EntradaInicioSesion): Promise<Sesion> {
  const respuesta = await fetch("/api/sesiones", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(credenciales),
  })

  if (!respuesta.ok) {
    const error = (await respuesta.json()) as ErrorApi
    throw new Error(error.detail ?? "No se pudo iniciar sesión.")
  }

  return (await respuesta.json()) as Sesion
}

export async function consultarSesionActual(): Promise<Sesion | null> {
  const respuesta = await fetch("/api/sesiones/actual")
  if (!respuesta.ok) {
    return null
  }
  return (await respuesta.json()) as Sesion
}

export async function cerrarSesion(): Promise<void> {
  await fetch("/api/sesiones", { method: "DELETE" })
}
