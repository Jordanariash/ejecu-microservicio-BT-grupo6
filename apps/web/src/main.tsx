import { StrictMode } from "react"
import { createRoot } from "react-dom/client"
import "./styles/tema.css"
import { App } from "./app"

async function iniciarApp() {
  if (import.meta.env.DEV) {
    const { trabajadorMsw } = await import("./mocks/navegador")
    await trabajadorMsw.start()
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
