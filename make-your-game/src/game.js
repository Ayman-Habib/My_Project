// Game constants
export const GAME_W = 800;
export const GAME_H = 500;

export function makeState() {
  return {
    running: true,
    paused: false,
    score: 0,
    lives: 3,
    startTime: performance.now(),
    elapsed: 0,

    paddle: { x: GAME_W / 2 - 50, y: GAME_H - 36, w: 100, h: 14, speed: 460 },
    ball: { x: GAME_W / 2 - 10, y: GAME_H - 60, w: 20, h: 20, vx: 240, vy: -300 },

    bricks: [],
  };
}

export function resetBall(state) {
  state.ball.x = state.paddle.x + state.paddle.w / 2 - state.ball.w / 2;
  state.ball.y = state.paddle.y - state.ball.h - 2;
  // randomize initial angle slightly
  const speed = 360;
  const dir = Math.random() < 0.5 ? -1 : 1;
  state.ball.vx = dir * speed * 0.6;
  state.ball.vy = -speed;
}

export function makeLevel(state) {
  const cols = 10;
  const rows = 5;
  const marginTop = 10;
  const gap = 4;
  const brickW = 64;
  const brickH = 20;

  const totalW = cols * brickW + (cols - 1) * gap;
  const startX = (GAME_W - totalW) / 2;

  state.bricks = [];
  for (let r = 0; r < rows; r++) {
    for (let c = 0; c < cols; c++) {
      state.bricks.push({
        x: startX + c * (brickW + gap),
        y: marginTop + r * (brickH + gap),
        w: brickW, h: brickH,
        hp: 1,
        color: (r + c) % 2 === 0 ? 1 : 2
      });
    }
  }
}

export function aabbOverlap(a, b) {
  return (
    a.x < b.x + b.w &&
    a.x + a.w > b.x &&
    a.y < b.y + b.h &&
    a.y + a.h > b.y
  );
}
