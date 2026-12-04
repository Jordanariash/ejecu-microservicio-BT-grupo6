import { useState, type FormEvent } from "react"
import { Alerta, Boton, CampoTexto, Tarjeta } from "../../components/ui"
import { iniciarSesion, type Sesion } from "./sesion.api"

interface PropiedadesFormularioLogin {
  alIniciarSesion: (sesion: Sesion) => void
}

export function FormularioLogin({ alIniciarSesion }: PropiedadesFormularioLogin) {
  // Sin valores precargados: la imagen publicada no debe sugerir credenciales.
  const [correo, setCorreo] = useState("")
  const [clave, setClave] = useState("")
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
    <Tarjeta
      aria-label="Inicio de sesión"
      titulo="Iniciar sesión"
      style={{ maxWidth: "400px", margin: "2rem auto" }}
    >
      <form onSubmit={manejarEnvio} style={{ display: "grid", gap: "1rem" }}>
        <CampoTexto
          etiqueta="Correo electrónico"
          type="email"
          required
          value={correo}
          onChange={(e) => setCorreo(e.target.value)}
          placeholder="operador@base-tecnica.test"
        />

        <CampoTexto
          etiqueta="Contraseña"
          type="password"
          required
          value={clave}
          onChange={(e) => setClave(e.target.value)}
        />

        {error && <Alerta variante="error">{error}</Alerta>}

        <Boton type="submit" disabled={cargando}>
          {cargando ? "Ingresando..." : "Ingresar"}
        </Boton>
      </form>
    </Tarjeta>
  )
}
