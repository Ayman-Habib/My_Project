import { h } from "../../framework/renderer.js"
import { changeRoute } from "../../framework/router.js"
import { getStore, updateStore } from "../../framework/store.js"

export function TodoPage() {
  const state = getStore()
  const routeFilter = getFilterFromRoute()

  function getFilterFromRoute() {
    const path = window.location.hash.slice(1) || "/"

    if (path === "/active") {
      return "active"
    }

    if (path === "/completed") {
      return "completed"
    }

    return "all"
  }

  function createTodo() {
    const input = document.getElementById("new-todo")

    if (!input.value.trim()) return

    const newTodo = {
      id: Date.now(),
      title: input.value,
      completed: false
    }

    updateStore({
      todos: [...state.todos, newTodo]
    })

    input.value = ""
  }

  function removeTodo(id) {
    updateStore({
      todos: state.todos.filter(todo => todo.id !== id)
    })
  }

  function toggleTodo(id) {
    updateStore({
      todos: state.todos.map(todo =>
        todo.id === id
          ? { ...todo, completed: !todo.completed }
          : todo
      )
    })
  }

  function startEditing(id) {
    updateStore({ editingId: id })
    setTimeout(() => {
      const input = document.getElementById(`edit-${id}`)

      if (input) {
        input.focus()
        input.select()
      }
    })
  }

  function finishEditing(id, value) {
    const updatedText = value.trim()

    if (!updatedText) {
      removeTodo(id)
      updateStore({ editingId: null })
      return
    }

    updateStore({
      todos: state.todos.map(todo =>
        todo.id === id
          ? { ...todo, title: updatedText }
          : todo
      ),
      editingId: null
    })
  }

  function cancelEditing() {
    updateStore({ editingId: null })
  }

  function clearDone() {
    updateStore({
      todos: state.todos.filter(todo => !todo.completed)
    })
  }

  function toggleEverything() {
    const allDone = state.todos.every(todo => todo.completed)

    updateStore({
      todos: state.todos.map(todo => ({
        ...todo,
        completed: !allDone
      }))
    })
  }

  function setVisibility(filterName, path) {
    updateStore({ filter: filterName })
    changeRoute(path)
  }

  function visibleTodos() {
    if (routeFilter === "active") {
      return state.todos.filter(todo => !todo.completed)
    }

    if (routeFilter === "completed") {
      return state.todos.filter(todo => todo.completed)
    }

    return state.todos
  }

  const remaining = state.todos.filter(todo => !todo.completed).length
  const completedCount = state.todos.length - remaining
  const allDone = state.todos.length > 0 && state.todos.every(todo => todo.completed)
  const mainAndFooterClass = state.todos.length === 0 ? "hidden" : ""
  const clearCompletedClass = completedCount === 0 ? "clear-completed hidden" : "clear-completed"

  return h({
    tag: "div",
    props: {
      class: "todo-page"
    },
    children: [
      {
        tag: "section",
        props: {
          class: "todoapp"
        },
        children: [
          {
            tag: "header",
            props: {
              class: "header"
            },
            children: [
              {
                tag: "h1",
                children: ["todos"]
              },

              {
                tag: "input",
                props: {
                  id: "new-todo",
                  class: "new-todo",
                  placeholder: "What needs to be done?",
                  autofocus: ""
                },
                actions: {
                  keydown: event => {
                    if (event.key === "Enter") {
                      createTodo()
                    }
                  }
                }
              }
            ]
          },

          {
            tag: "section",
            props: {
              class: `main ${mainAndFooterClass}`
            },
            children: [
              {
                tag: "input",
                props: {
                  id: "toggle-all",
                  class: "toggle-all",
                  type: "checkbox",
                  ...(allDone ? { checked: "" } : {})
                },
                actions: {
                  click: toggleEverything
                }
              },

              {
                tag: "label",
                props: {
                  for: "toggle-all"
                },
                children: ["Mark all as complete"]
              },

              {
                tag: "ul",
                props: {
                  class: "todo-list"
                },
                children: visibleTodos().map(todo => {
                  const todoClasses = [
                    "todo",
                    todo.completed ? "completed" : "",
                    state.editingId === todo.id ? "editing" : ""
                  ].filter(Boolean).join(" ")

                  return {
                    tag: "li",
                    props: {
                      class: todoClasses
                    },
                    children: [
                      {
                        tag: "div",
                        props: {
                          class: "view"
                        },
                        children: [
                          {
                            tag: "input",
                            props: {
                              class: "toggle",
                              type: "checkbox",
                              ...(todo.completed ? { checked: "" } : {})
                            },
                            actions: {
                              click: () => toggleTodo(todo.id)
                            }
                          },

                          {
                            tag: "label",
                            children: [todo.title],
                            actions: {
                              dblclick: () => startEditing(todo.id)
                            }
                          },

                          {
                            tag: "button",
                            props: {
                              class: "destroy"
                            },
                            actions: {
                              click: () => removeTodo(todo.id)
                            }
                          }
                        ]
                      },

                      {
                        tag: "input",
                        props: {
                          id: `edit-${todo.id}`,
                          class: "edit",
                          value: todo.title,
                          ...(state.editingId === todo.id ? { autofocus: "" } : {})
                        },
                        actions: {
                          keydown: event => {
                            if (event.key === "Enter") {
                              finishEditing(todo.id, event.target.value)
                            }

                            if (event.key === "Escape") {
                              event.target.dataset.cancelEditing = "true"
                              cancelEditing()
                            }
                          },
                          blur: event => {
                            if (event.target.dataset.cancelEditing === "true") {
                              return
                            }

                            if (state.editingId === todo.id) {
                              finishEditing(todo.id, event.target.value)
                            }
                          }
                        }
                      }
                    ]
                  }
                })
              }
            ]
          },

          {
            tag: "footer",
            props: {
              class: `footer ${mainAndFooterClass}`
            },
            children: [
              {
                tag: "span",
                props: {
                  class: "todo-count"
                },
                children: [
                  {
                    tag: "strong",
                    children: [`${remaining}`]
                  },
                  ` ${remaining === 1 ? "item" : "items"} left`
                ]
              },

              {
                tag: "ul",
                props: {
                  class: "filters"
                },
                children: [
                  {
                    tag: "li",
                    children: [
                      {
                        tag: "a",
                        props: {
                          class: routeFilter === "all" ? "selected" : "",
                          href: "#/"
                        },
                        children: ["All"],
                        actions: {
                          click: event => {
                            event.preventDefault()
                            setVisibility("all", "/")
                          }
                        }
                      }
                    ]
                  },

                  {
                    tag: "li",
                    children: [
                      {
                        tag: "a",
                        props: {
                          class: routeFilter === "active" ? "selected" : "",
                          href: "#/active"
                        },
                        children: ["Active"],
                        actions: {
                          click: event => {
                            event.preventDefault()
                            setVisibility("active", "/active")
                          }
                        }
                      }
                    ]
                  },

                  {
                    tag: "li",
                    children: [
                      {
                        tag: "a",
                        props: {
                          class: routeFilter === "completed" ? "selected" : "",
                          href: "#/completed"
                        },
                        children: ["Completed"],
                        actions: {
                          click: event => {
                            event.preventDefault()
                            setVisibility("completed", "/completed")
                          }
                        }
                      }
                    ]
                  }
                ]
              },

              {
                tag: "button",
                props: {
                  class: clearCompletedClass
                },
                children: ["Clear completed"],
                actions: {
                  click: clearDone
                }
              }
            ]
          }
        ]
      }
    ]
  })
}
