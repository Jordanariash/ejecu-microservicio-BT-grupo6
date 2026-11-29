import { cleanup, fireEvent, render, screen } from "@testing-library/react"
import { afterEach, describe, expect, test } from "vitest"
import type { Sesion } from "../sesion/sesion.api"
import { AppShell } from "./app-shell"

afterEach(() => {
  cleanup()
})

const sesionConPermisos: Sesion = {
  id: "11111111-1111-1111-1111-111111111111",
  correo: "operador@base-tecnica.test",
  rol: "operador",
  permisos: ["sesiones:leer", "usuarios:leer"],
}

describe("AppShell de composición", () => {
  test("permite navegar entre los módulos registrados en la barra lateral", () => {
    render(<AppShell sesion={sesionConPermisos} />)

    expect(screen.getByRole("heading", { name: /panel general/i })).toBeTruthy()

    const botonModulo = screen.getByRole("button", { name: /módulo académico/i })
    fireEvent.click(botonModulo)

    expect(screen.getByRole("heading", { name: /módulo académico/i })).toBeTruthy()
    expect(screen.getByText(/contenedor listo para montar/i)).toBeTruthy()
  })

  test("bloquea el acceso si el usuario no tiene el permiso requerido", () => {
    const sesionLimitada: Sesion = { ...sesionConPermisos, permisos: ["sesiones:leer"] }
    render(<AppShell sesion={sesionLimitada} />)

    const botonUsuarios = screen.getByRole("button", { name: /usuarios y roles/i })
    fireEvent.click(botonUsuarios)

    const alerta = screen.getByRole("alert")
    expect(alerta.textContent).toContain("usuarios:leer")
  })
})
