import type { DefinicionModulo } from "./registro-modulos"

interface PropiedadesBarraLateral {
  modulos: DefinicionModulo[]
  moduloActivoId: string
  alSeleccionar: (id: string) => void
}

export function BarraLateral({
  modulos,
  moduloActivoId,
  alSeleccionar,
}: PropiedadesBarraLateral) {
  return (
    <aside
      aria-label="Navegación de módulos"
      style={{
        width: "260px",
        flexShrink: 0,
        backgroundColor: "var(--color-superficie)",
        borderRight: "1px solid var(--color-borde)",
        padding: "1.25rem 1rem",
      }}
    >
      <p
        style={{
          margin: "0 0 0.75rem 0.5rem",
          fontSize: "0.75rem",
          fontWeight: 700,
          textTransform: "uppercase",
          letterSpacing: "0.05em",
          color: "var(--color-texto-suave)",
        }}
      >
        Módulos del sistema
      </p>
      <nav>
        <ul
          style={{
            listStyle: "none",
            margin: 0,
            padding: 0,
            display: "grid",
            gap: "0.35rem",
          }}
        >
          {modulos.map((modulo) => {
            const activo = modulo.id === moduloActivoId
            return (
              <li key={modulo.id}>
                <button
                  type="button"
                  aria-current={activo ? "page" : undefined}
                  onClick={() => alSeleccionar(modulo.id)}
                  style={{
                    width: "100%",
                    textAlign: "left",
                    padding: "0.6rem 0.75rem",
                    borderRadius: "var(--radio-borde)",
                    border: "1px solid",
                    borderColor: activo ? "var(--color-primario)" : "transparent",
                    backgroundColor: activo ? "var(--color-secundario)" : "transparent",
                    color: "var(--color-texto)",
                    font: "inherit",
                    fontWeight: activo ? 600 : 400,
                    cursor: "pointer",
                  }}
                >
                  <div>{modulo.nombre}</div>
                  <div style={{ fontSize: "0.75rem", color: "var(--color-texto-suave)" }}>
                    {modulo.grupo}
                  </div>
                </button>
              </li>
            )
          })}
        </ul>
      </nav>
    </aside>
  )
}
