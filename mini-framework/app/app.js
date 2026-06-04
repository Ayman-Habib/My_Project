import { registerRoute } from "../framework/router.js"
import { initializeFramework } from "../framework/framework.js"
import { TodoPage } from "./views/todoPage.js"

registerRoute("/", TodoPage)
registerRoute("/active", TodoPage)
registerRoute("/completed", TodoPage)

initializeFramework()
