import type { ReactNode } from "react"

export interface DefinicionModulo {
  id: string
  nombre: string
  grupo: string
  descripcion: string
  permisoRequerido?: string
  renderizar?: () => ReactNode
}

export const MODULOS_CURSO: DefinicionModulo[] = [
  {
    id: "inicio",
    nombre: "Panel general",
    grupo: "Grupo 6 · Base técnica",
    descripcion:
      "Estado de la sesión activa, permisos asignados y disponibilidad de módulos.",
  },
  {
    id: "identidad",
    nombre: "Usuarios y roles",
    grupo: "Grupo 6 · Base técnica",
    descripcion: "Administración centralizada de cuentas, roles y permisos del sistema.",
    permisoRequerido: "usuarios:leer",
  },
  {
    id: "paquete-1",
    nombre: "Módulo académico",
    grupo: "Paquete externo · Pendiente de montaje",
    descripcion: "Espacio reservado para el microcomponente de gestión académica.",
  },
  {
    id: "paquete-2",
    nombre: "Módulo operativo",
    grupo: "Paquete externo · Pendiente de montaje",
    descripcion: "Espacio reservado para el microcomponente de operaciones del curso.",
  },
]
