import type { ButtonHTMLAttributes } from "react"

export interface PropiedadesBoton extends ButtonHTMLAttributes<HTMLButtonElement> {
  variante?: "primario" | "secundario"
}

export function Boton({
  variante = "primario",
  className = "",
  children,
  ...props
}: PropiedadesBoton) {
  const claseVariante = variante === "secundario" ? "ui-boton-secundario" : "ui-boton-primario"
  return (
    <button className={`ui-boton ${claseVariante} ${className}`.trim()} {...props}>
      {children}
    </button>
  )
}
