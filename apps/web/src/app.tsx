import { useEffect, useState } from "react"
import { Alerta, Boton, Insignia } from "./components/ui"
import {
  cerrarSesion,
  consultarSesionActual,
  type Sesion,
} from "./features/sesion/sesion.api"
import { FormularioLogin } from "./features/sesion/formulario-login"
import { AppShell } from "./features/shell/app-shell"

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
    <div style={{ minHeight: "100vh", display: "flex", flexDirection: "column" }}>
      <header
        style={{
          backgroundColor: "var(--color-superficie)",
          borderBottom: "1px solid var(--color-borde)",
          padding: "1rem 2rem",
          display: "flex",
          justifyContent: "space-between",
          alignItems: "center",
          flexWrap: "wrap",
          gap: "1rem",
        }}
      >
        <h1 style={{ margin: 0, fontSize: "1.25rem" }}>Base técnica · Grupo 6</h1>
        {sesion && (
          <div style={{ display: "flex", gap: "0.75rem", alignItems: "center" }}>
            <span>
              <strong>{sesion.correo}</strong>
            </span>
            <Insignia>{sesion.rol}</Insignia>
            <Boton variante="secundario" type="button" onClick={manejarCierreSesion}>
              Cerrar sesión
            </Boton>
          </div>
        )}
      </header>

      {verificando ? (
        <main style={{ flex: 1, padding: "2rem" }}>
          <Alerta variante="info">Verificando sesión...</Alerta>
        </main>
      ) : sesion ? (
        <AppShell sesion={sesion} />
      ) : (
        <main style={{ flex: 1, padding: "2rem" }}>
          <FormularioLogin alIniciarSesion={setSesion} />
        </main>
      )}
    </div>
  )
}
