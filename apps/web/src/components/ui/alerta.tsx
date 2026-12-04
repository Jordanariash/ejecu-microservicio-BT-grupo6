import type { HTMLAttributes } from "react"

export interface PropiedadesAlerta extends HTMLAttributes<HTMLDivElement> {
  variante?: "error" | "info"
}

export function Alerta({
  variante = "info",
  className = "",
  children,
  ...props
}: PropiedadesAlerta) {
  const claseVariante = variante === "error" ? "ui-alerta-error" : "ui-alerta-info"
  return (
    <div
      role={variante === "error" ? "alert" : "status"}
      className={`ui-alerta ${claseVariante} ${className}`.trim()}
      {...props}
    >
      {children}
    </div>
  )
}
