import { StrictMode } from "react"
import { createRoot } from "react-dom/client"
import { App } from "./app"

async function iniciarApp() {
  if (import.meta.env.DEV) {
    const { trabajadorMsw } = await import("./mocks/navegador")
    await trabajadorMsw.start({ onUnhandledRequest: "bypass" })
  }

  const raiz = document.getElementById("raiz")
  if (raiz) {
    createRoot(raiz).render(
      <StrictMode>
        <App />
      </StrictMode>,
    )
  }
}

void iniciarApp()
