import { useEffect, useState } from "react"
import {
  cerrarSesion,
  consultarSesionActual,
  type Sesion,
} from "./features/sesion/sesion.api"
import { FormularioLogin } from "./features/sesion/formulario-login"

export function App() {
  const [sesion, setSesion] = useState<Sesion | null>(null)
  const [verificando, setVerificando] = useState(true)

  useEffect(() => {
    void consultarSesionActual()
      .then((datos) => setSesion(datos))
      .finally(() => setVerificando(false))
  }, [])

  async function manejarCierreSesion() {
    await cerrarSesion()
    setSesion(null)
  }

  return (
    <main style={{ fontFamily: "system-ui, sans-serif", padding: "2rem" }}>
      <header style={{ borderBottom: "1px solid #e5e7eb", paddingBottom: "1rem" }}>
        <h1>Base técnica · Grupo 6</h1>
        {sesion && (
          <div style={{ display: "flex", gap: "1rem", alignItems: "center" }}>
            <span>
              Conectado como <strong>{sesion.correo}</strong> ({sesion.rol})
            </span>
            <button type="button" onClick={manejarCierreSesion}>
              Cerrar sesión
            </button>
          </div>
        )}
      </header>

      {verificando ? (
        <p>Verificando sesión...</p>
      ) : sesion ? (
        <section style={{ marginTop: "1.5rem" }}>
          <p>Aquí se van a montar los microcomponentes de los paquetes del curso.</p>
          <p>Permisos activos: {sesion.permisos.join(", ")}</p>
        </section>
      ) : (
        <FormularioLogin alIniciarSesion={setSesion} />
      )}
    </main>
  )
}
