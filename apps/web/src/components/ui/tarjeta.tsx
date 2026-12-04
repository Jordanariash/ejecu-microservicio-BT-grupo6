import type { HTMLAttributes } from "react"

export interface PropiedadesTarjeta extends HTMLAttributes<HTMLElement> {
  titulo?: string
}

export function Tarjeta({ titulo, className = "", children, ...props }: PropiedadesTarjeta) {
  return (
    <section className={`ui-tarjeta ${className}`.trim()} {...props}>
      {titulo && <h2 className="ui-tarjeta-titulo">{titulo}</h2>}
      {children}
    </section>
  )
}
