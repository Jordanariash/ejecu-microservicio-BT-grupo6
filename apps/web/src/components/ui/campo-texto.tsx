import type { InputHTMLAttributes } from "react"

export interface PropiedadesCampoTexto extends InputHTMLAttributes<HTMLInputElement> {
  etiqueta: string
}

export function CampoTexto({ etiqueta, className = "", ...props }: PropiedadesCampoTexto) {
  return (
    <label className="ui-campo">
      <span className="ui-etiqueta">{etiqueta}</span>
      <input className={`ui-input ${className}`.trim()} {...props} />
    </label>
  )
}
