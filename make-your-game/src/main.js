// src/main.js
import { makeState, resetBall, makeLevel } from "./game.js";
import { createInput } from "./input.js";
import { createUI } from "./ui.js";
import { createRenderer } from "./renderer.js";
import { step } from "./logic.js";

const gameEl = document.getElementById("game");

let state = makeState();
makeLevel(state);
resetBall(state);

const renderer = createRenderer(gameEl);
renderer.renderBricks(state);

const ui = createUI({
  onTogglePause: togglePause,
  onResume: resume,
  onRestart: restartGame,
});

const input = createInput({ onTogglePause: togglePause });

// --- pause / resume ---
function pause() {
  state.paused = true;
  ui.showOverlay("paused", "Paused");
}

function resume() {
  state.paused = false;
  ui.hideOverlay();
}

function togglePause() {
  if (ui.isPausedOverlayVisible()) {
    resume();
  } else if (state.running) {
    pause();
  }
}

function restartGame() {
  state = makeState();
  makeLevel(state);
  resetBall(state);
  renderer.renderBricks(state);
  resume();
}

// --- main loop + fps ---
let last = performance.now();
let fpsLast = performance.now();
let frames = 0;
let fpsValue = 0;

function loop(now) {
  const dt = Math.min(1 / 30, (now - last) / 1000);
  last = now;

  frames++;
  if (now - fpsLast >= 1000) {
    fpsValue = frames;
    frames = 0;
    fpsLast = now;
  }

  if (!state.paused && state.running) {
    state.elapsed = (now - state.startTime) / 1000;

    step(state, dt, input.keys, {
      onBrickRemoved: (i) => renderer.removeBrickAt(i),
      onGameOver: () => ui.showOverlay("gameover", "Game Over"),
      onWin: () => ui.showOverlay("win", "You Win!"),
    });

    renderer.draw(state);
  }

  ui.updateHUD(state, fpsValue);
  requestAnimationFrame(loop);
}

requestAnimationFrame(loop);
