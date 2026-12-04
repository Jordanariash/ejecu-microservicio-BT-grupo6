import { useState, type FormEvent } from "react"
import { iniciarSesion, type Sesion } from "./sesion.api"

interface PropiedadesFormularioLogin {
  alIniciarSesion: (sesion: Sesion) => void
}

export function FormularioLogin({ alIniciarSesion }: PropiedadesFormularioLogin) {
  const [correo, setCorreo] = useState("operador@base-tecnica.test")
  const [clave, setClave] = useState("demo")
  const [error, setError] = useState<string | null>(null)
  const [cargando, setCargando] = useState(false)

  async function manejarEnvio(evento: FormEvent<HTMLFormElement>) {
    evento.preventDefault()
    setError(null)
    setCargando(true)

    try {
      const sesion = await iniciarSesion({ correo, clave })
      alIniciarSesion(sesion)
    } catch (err) {
      setError(err instanceof Error ? err.message : "Error inesperado al iniciar sesión.")
    } finally {
      setCargando(false)
    }
  }

  return (
    <section
      aria-label="Inicio de sesión"
      style={{ maxWidth: "380px", marginTop: "1.5rem" }}
    >
      <h2>Iniciar sesión</h2>
      <form onSubmit={manejarEnvio} style={{ display: "grid", gap: "0.75rem" }}>
        <label style={{ display: "grid", gap: "0.25rem" }}>
          <span>Correo electrónico</span>
          <input
            type="email"
            required
            value={correo}
            onChange={(e) => setCorreo(e.target.value)}
            placeholder="operador@base-tecnica.test"
          />
        </label>

        <label style={{ display: "grid", gap: "0.25rem" }}>
          <span>Contraseña</span>
          <input
            type="password"
            required
            value={clave}
            onChange={(e) => setClave(e.target.value)}
          />
        </label>

        {error && (
          <p role="alert" style={{ color: "#b91c1c", margin: 0 }}>
            {error}
          </p>
        )}

        <button type="submit" disabled={cargando}>
          {cargando ? "Ingresando..." : "Ingresar"}
        </button>
      </form>
    </section>
  )
}
