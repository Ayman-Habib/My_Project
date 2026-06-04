const pages = {}

export function registerRoute(path, component) {
  pages[path] = component
}

export function changeRoute(path) {
  if (window.location.hash.slice(1) === path) {
    refreshPage()
    return
  }

  window.location.hash = path
}

export function currentRoute() {
  const path = window.location.hash.slice(1) || "/"
  return pages[path] || pages["/"]
}

let refreshPage = () => {}

export function connectRouterRender(renderFunction) {
  refreshPage = renderFunction
}

window.addEventListener("hashchange", () => {
  refreshPage()
})
