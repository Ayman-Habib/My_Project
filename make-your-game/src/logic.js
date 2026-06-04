// src/logic.js
import { GAME_W, GAME_H, resetBall, aabbOverlap } from "./game.js";

export function step(state, dt, keys, callbacks = {}) {
  const p = state.paddle;

  if (keys.has("ArrowLeft")) p.x -= p.speed * dt;
  if (keys.has("ArrowRight")) p.x += p.speed * dt;

  // clamp paddle inside bounds
  p.x = Math.max(0, Math.min(GAME_W - p.w, p.x));

  const b = state.ball;
  b.x += b.vx * dt;
  b.y += b.vy * dt;

  // wall bounces
  if (b.x <= 0) { b.x = 0; b.vx = Math.abs(b.vx); }
  if (b.x + b.w >= GAME_W) { b.x = GAME_W - b.w; b.vx = -Math.abs(b.vx); }
  if (b.y <= 0) { b.y = 0; b.vy = Math.abs(b.vy); }

  // fall below bottom
  if (b.y > GAME_H) {
    state.lives -= 1;
    if (state.lives <= 0) {
      state.running = false;
      callbacks.onGameOver?.();
      return;
    }
    resetBall(state);
  }

  // paddle bounce
  const paddleBox = { x: p.x, y: p.y, w: p.w, h: p.h };
  const ballBox = { x: b.x, y: b.y, w: b.w, h: b.h };

  if (aabbOverlap(ballBox, paddleBox) && b.vy > 0) {
    b.y = p.y - b.h;
    b.vy = -Math.abs(b.vy);

    const centerDiff = (b.x + b.w / 2) - (p.x + p.w / 2);
    b.vx += centerDiff * 4;

    // clamp horizontal speed
    b.vx = Math.max(-480, Math.min(480, b.vx));
  }

  // brick collision (remove only one per frame)
  for (let i = 0; i < state.bricks.length; i++) {
    const br = state.bricks[i];
    const box = { x: br.x, y: br.y, w: br.w, h: br.h };
    const ballBox2 = { x: b.x, y: b.y, w: b.w, h: b.h };

    if (!aabbOverlap(ballBox2, box)) continue;

    // compute penetration
    const overlapLeft = (b.x + b.w) - br.x;
    const overlapRight = (br.x + br.w) - b.x;
    const overlapTop = (b.y + b.h) - br.y;
    const overlapBottom = (br.y + br.h) - b.y;

    const minX = Math.min(overlapLeft, overlapRight);
    const minY = Math.min(overlapTop, overlapBottom);

    if (minX < minY) {
      b.vx = -b.vx;
      b.x = (overlapLeft < overlapRight) ? (br.x - b.w - 0.1) : (br.x + br.w + 0.1);
    } else {
      b.vy = -b.vy;
      b.y = (overlapTop < overlapBottom) ? (br.y - b.h - 0.1) : (br.y + br.h + 0.1);
    }

    state.score += 10;

    // remove brick from state + tell renderer to remove its DOM
    state.bricks.splice(i, 1);
    callbacks.onBrickRemoved?.(i);
    break;
  }

  if (state.bricks.length === 0) {
    state.running = false;
    callbacks.onWin?.();
  }
}
