export function h(node) {
  if (typeof node === "string") {
    return document.createTextNode(node)
  }

  const element = document.createElement(node.tag)

  const attributes = {
    ...(node.attrs || {}),
    ...(node.props || {})
  }

  // attributes
  Object.entries(attributes).forEach(([key, value]) => {
    if (value !== false && value !== null && value !== undefined) {
      element.setAttribute(key, value)
    }
  })

  // events
  if (node.actions) {
    Object.entries(node.actions).forEach(([event, handler]) => {
      element.addEventListener(event, handler)
    })
  }

  // children
  if (node.children) {
    node.children.forEach(child => {
      element.appendChild(h(child))
    })
  }

  return element
}
