// src/ui.js
export function createUI({ onTogglePause, onResume, onRestart } = {}) {
  const hud = {
    time: document.getElementById("time"),
    score: document.getElementById("score"),
    lives: document.getElementById("lives"),
    fps: document.getElementById("fps"),
    pauseBtn: document.getElementById("pauseBtn"),
  };

  const overlayEl = document.getElementById("overlay");
  const continueBtn = document.getElementById("continueBtn");
  const restartBtn = document.getElementById("restartBtn");

  let overlayMode = "paused"; // 'paused' | 'gameover' | 'win'

  function showOverlay(mode, title) {
    overlayMode = mode;
    overlayEl.hidden = false;
    overlayEl.querySelector("h2").textContent = title;
    continueBtn.style.display = mode === "paused" ? "" : "none";
  }

  function hideOverlay() {
    overlayEl.hidden = true;
  }

  function updateHUD(state, fpsValue) {
    hud.time.textContent = state.elapsed.toFixed(1);
    hud.score.textContent = state.score;
    hud.lives.textContent = state.lives;
    hud.fps.textContent = String(fpsValue ?? 0);
  }

  function isPausedOverlayVisible() {
    return !overlayEl.hidden && overlayMode === "paused";
  }

  // Button wiring
  hud.pauseBtn.addEventListener("click", () => onTogglePause?.());
  continueBtn.addEventListener("click", () => onResume?.());
  restartBtn.addEventListener("click", () => onRestart?.());

  return {
    showOverlay,
    hideOverlay,
    updateHUD,
    isPausedOverlayVisible,
  };
}
