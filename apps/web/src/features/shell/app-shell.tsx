import { useState } from "react"
import { Alerta, Insignia, Tarjeta } from "../../components/ui"
import type { Sesion } from "../sesion/sesion.api"
import { BarraLateral } from "./barra-lateral"
import { MODULOS_CURSO } from "./registro-modulos"

interface PropiedadesAppShell {
  sesion: Sesion
}

export function AppShell({ sesion }: PropiedadesAppShell) {
  const [moduloActivoId, setModuloActivoId] = useState<string>(MODULOS_CURSO[0].id)

  const moduloActivo =
    MODULOS_CURSO.find((modulo) => modulo.id === moduloActivoId) ?? MODULOS_CURSO[0]

  const tienePermiso =
    !moduloActivo.permisoRequerido ||
    sesion.permisos.includes(moduloActivo.permisoRequerido)

  return (
    <div style={{ display: "flex", flex: 1, minHeight: 0 }}>
      <BarraLateral
        modulos={MODULOS_CURSO}
        moduloActivoId={moduloActivo.id}
        alSeleccionar={setModuloActivoId}
      />

      <main style={{ flex: 1, padding: "2rem", maxWidth: "1000px" }}>
        {moduloActivo.id === "inicio" ? (
          <Tarjeta titulo="Panel general · Base técnica">
            <p style={{ marginTop: 0 }}>{moduloActivo.descripcion}</p>
            <div
              style={{
                display: "flex",
                gap: "0.5rem",
                flexWrap: "wrap",
                alignItems: "center",
              }}
            >
              <span style={{ color: "var(--color-texto-suave)", fontSize: "0.9rem" }}>
                Permisos activos:
              </span>
              {sesion.permisos.map((permiso) => (
                <Insignia key={permiso}>{permiso}</Insignia>
              ))}
            </div>
          </Tarjeta>
        ) : !tienePermiso ? (
          <Alerta variante="error">
            No cuentas con el permiso <strong>{moduloActivo.permisoRequerido}</strong>{" "}
            para acceder a este módulo.
          </Alerta>
        ) : moduloActivo.renderizar ? (
          moduloActivo.renderizar()
        ) : (
          <Tarjeta titulo={moduloActivo.nombre}>
            <div style={{ marginBottom: "1rem" }}>
              <Insignia>{moduloActivo.grupo}</Insignia>
            </div>
            <p style={{ marginTop: 0 }}>{moduloActivo.descripcion}</p>
            <Alerta variante="info">
              Contenedor listo para montar el microcomponente de este paquete en el Hito
              2.
            </Alerta>
          </Tarjeta>
        )}
      </main>
    </div>
  )
}
