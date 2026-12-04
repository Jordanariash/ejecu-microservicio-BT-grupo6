import type { HTMLAttributes } from "react"

export function Insignia({
  className = "",
  children,
  ...props
}: HTMLAttributes<HTMLSpanElement>) {
  return (
    <span className={`ui-insignia ${className}`.trim()} {...props}>
      {children}
    </span>
  )
}
