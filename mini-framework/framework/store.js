const defaultState = {
  todos: [],
  filter: "all",
  editingId: null
}

let appState = {
  ...defaultState,
  ...(JSON.parse(localStorage.getItem("framework-state")) || {})
}

const observers = []

export function getStore() {
  return appState
}

export function updateStore(newData) {
  appState = {
    ...appState,
    ...newData
  }

  localStorage.setItem("framework-state", JSON.stringify(appState))

  observers.forEach(observer => observer(appState))
}

export function listen(callback) {
  observers.push(callback)
}
