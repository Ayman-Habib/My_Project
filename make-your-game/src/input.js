// src/input.js
export function createInput({ onTogglePause } = {}) {
  const keys = new Set();

  function onKeyDown(e) {
    // Prevent scrolling / browser actions for game keys
    if (["ArrowLeft", "ArrowRight", "Escape", "Space"].includes(e.code)) {
      e.preventDefault();
    }

    keys.add(e.code);

    if (e.code === "Escape" || e.code === "Space") {
      onTogglePause?.();
    }
  }

  function onKeyUp(e) {
    keys.delete(e.code);
  }

  window.addEventListener("keydown", onKeyDown);
  window.addEventListener("keyup", onKeyUp);

  return {
    keys,
    destroy() {
      window.removeEventListener("keydown", onKeyDown);
      window.removeEventListener("keyup", onKeyUp);
      keys.clear();
    },
  };
}
