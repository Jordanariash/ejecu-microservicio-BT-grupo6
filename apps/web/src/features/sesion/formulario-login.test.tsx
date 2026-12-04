import { cleanup, fireEvent, render, screen, waitFor } from "@testing-library/react"
import { afterAll, afterEach, beforeAll, describe, expect, test } from "vitest"
import { setupServer } from "msw/node"
import { manejadores } from "../../mocks/manejadores"
import { App } from "../../app"

const servidor = setupServer(...manejadores)

beforeAll(() => servidor.listen())
afterEach(() => {
  servidor.resetHandlers()
  cleanup()
})
afterAll(() => servidor.close())

describe("Flujo de inicio y cierre de sesión", () => {
  test("permite iniciar y cerrar sesión con credenciales válidas", async () => {
    render(<App />)

    // Credenciales que acepta el mock de MSW (src/mocks/manejadores.ts), no las del seed.
    const campoCorreo = await screen.findByLabelText(/correo electrónico/i)
    fireEvent.change(campoCorreo, { target: { value: "operador@base-tecnica.test" } })
    fireEvent.change(screen.getByLabelText(/contraseña/i), { target: { value: "demo" } })

    const botonIngresar = screen.getByRole("button", { name: /ingresar/i })
    fireEvent.click(botonIngresar)

    expect(await screen.findByText(/operador@base-tecnica.test/i)).toBeTruthy()
    expect(screen.getByText(/sesiones:leer/i)).toBeTruthy()

    const botonSalir = screen.getByRole("button", { name: /cerrar sesión/i })
    fireEvent.click(botonSalir)

    await waitFor(() => {
      expect(screen.getByRole("button", { name: /ingresar/i })).toBeTruthy()
    })
  })

  test("muestra alerta cuando las credenciales son incorrectas", async () => {
    render(<App />)

    const campoCorreo = await screen.findByLabelText(/correo electrónico/i)
    fireEvent.change(campoCorreo, { target: { value: "operador@base-tecnica.test" } })
    fireEvent.change(screen.getByLabelText(/contraseña/i), {
      target: { value: "clave-mala" },
    })

    const botonIngresar = screen.getByRole("button", { name: /ingresar/i })
    fireEvent.click(botonIngresar)

    const alerta = await screen.findByRole("alert")
    expect(alerta.textContent).toContain("El correo o la contraseña no son correctos.")
  })
})
