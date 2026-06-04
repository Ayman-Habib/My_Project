# Mini Framework

This project is a small JavaScript framework built without React, Vue, Angular, jQuery, or any similar high-level library. It includes a TodoMVC application built with the framework.

## Features

- DOM abstraction using JavaScript objects
- State management with a shared store
- Routing system synchronized with the URL hash
- Event handling through framework `actions`
- Automatic re-rendering when state or route changes
- TodoMVC example application

## Folder Structure

```text
mini-framework/
  index.html
  README.md
  app/
    app.js
    styles/style.css
    views/todoPage.js
  framework/
    framework.js
    renderer.js
    router.js
    store.js
    events.js
```

## Running the Project

Open the project root with VSCode and run `index.html` with Live Server.

The TodoMVC routes are:

```text
#/
#/active
#/completed
```

Hash routes are used so refreshing the page on `#/active` or `#/completed` still loads `index.html` correctly in a static server.

## DOM Abstraction

The framework represents DOM elements as JavaScript objects. Instead of writing this HTML directly:

```html
<div class="message">Hello</div>
```

You write:

```js
import { h } from "./framework/renderer.js"

const element = h({
  tag: "div",
  attrs: {
    class: "message"
  },
  children: ["Hello"]
})
```

The `h` function creates the real DOM element. It reads the element tag, attributes, events, and children from the object.

## Creating an Element

```js
h({
  tag: "h1",
  children: ["My title"]
})
```

This creates:

```html
<h1>My title</h1>
```

## Adding Attributes

Attributes can be written with `attrs` or `props`.

```js
h({
  tag: "input",
  attrs: {
    id: "username",
    class: "field",
    type: "text",
    placeholder: "Username"
  }
})
```

This creates an input with the same `id`, `class`, `type`, and `placeholder` attributes.

## Nesting Elements

Children can be text or more element objects.

```js
h({
  tag: "section",
  attrs: {
    class: "panel"
  },
  children: [
    {
      tag: "h2",
      children: ["Profile"]
    },
    {
      tag: "p",
      children: ["Welcome back"]
    }
  ]
})
```

This lets the application describe a full DOM tree with JavaScript data.

## Event Handling

Events are written inside the `actions` object. The app developer does not call `addEventListener` in the application code.

```js
h({
  tag: "button",
  children: ["Save"],
  actions: {
    click: () => {
      console.log("Saved")
    }
  }
})
```

The framework reads `actions` and connects the event handlers while creating the real DOM element.

There is also a small helper in `framework/events.js`:

```js
import { attachEvent } from "./framework/events.js"

h({
  tag: "button",
  children: ["Click"],
  actions: attachEvent("click", () => console.log("Clicked"))
})
```

## State Management

The shared state lives in `framework/store.js`. Any component can read the current state with `getStore()` and update it with `updateStore()`.

```js
import { getStore, updateStore } from "./framework/store.js"

const state = getStore()

updateStore({
  todos: [...state.todos, { id: Date.now(), title: "Study", completed: false }]
})
```

When `updateStore` is called:

1. The old state is merged with the new data.
2. The state is saved in `localStorage`.
3. All subscribed render functions are called.
4. The UI updates automatically.

This means the application changes state, and the framework handles re-rendering.

## Routing

Routes are registered in `app/app.js`.

```js
import { registerRoute } from "../framework/router.js"
import { TodoPage } from "./views/todoPage.js"

registerRoute("/", TodoPage)
registerRoute("/active", TodoPage)
registerRoute("/completed", TodoPage)
```

Navigation uses `changeRoute`.

```js
import { changeRoute } from "../framework/router.js"

changeRoute("/completed")
```

The router stores the current route in `window.location.hash`. For example, `changeRoute("/completed")` changes the URL to:

```text
#/completed
```

The TodoMVC app reads the route and shows all, active, or completed todos based on the URL.

When a filter link is clicked, the app updates both the shared state and the URL:

```js
updateStore({ filter: "completed" })
changeRoute("/completed")
```

This satisfies the routing requirement because user actions change the URL and the displayed application state.

## How Rendering Works

The framework starts in `initializeFramework()`:

```js
initializeFramework()
```

It finds the root element, asks the router for the current page component, calls that component, and appends the returned DOM tree to the page.

When the store changes or the URL hash changes, the framework clears the root and renders the current page again.

This is inversion of control: the application describes what should appear, and the framework decides when to call the page and update the DOM.

## TodoMVC Implementation

The TodoMVC app is in `app/views/todoPage.js`. It includes the standard TodoMVC structure and class names:

- `todoapp`
- `header`
- `new-todo`
- `main`
- `toggle-all`
- `todo-list`
- `todo`
- `completed`
- `editing`
- `view`
- `toggle`
- `destroy`
- `edit`
- `footer`
- `todo-count`
- `filters`
- `selected`
- `clear-completed`
- `info`

Supported TodoMVC behavior:

- Add a todo with Enter
- Toggle one todo
- Toggle all todos
- Delete a todo
- Edit a todo by double-clicking it
- Save edit with Enter
- Cancel edit with Escape
- Clear completed todos
- Filter by All, Active, and Completed
- Update the URL when filters are clicked
- Keep todos in `localStorage`
- Update the remaining todo counter

## Why It Works This Way

The framework uses plain JavaScript objects because they are easier to create, inspect, and transform than manual DOM code. The application only describes the UI tree and state changes. The framework owns the rendering cycle, event binding, routing refresh, and state subscriptions.

This keeps app code smaller and makes the TodoMVC project easier to reason about than writing every `document.createElement`, attribute, event, and re-render manually.
