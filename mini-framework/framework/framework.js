import { currentRoute, connectRouterRender } from "./router.js"
import { listen } from "./store.js"

export function initializeFramework() {
  const root = document.getElementById("root")

  function renderApplication() {
    root.innerHTML = ""

    const page = currentRoute()
    root.appendChild(page())
  }

  connectRouterRender(renderApplication)

  listen(renderApplication)

  renderApplication()
}
