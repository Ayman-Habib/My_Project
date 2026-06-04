// src/renderer.js
export function createRenderer(gameEl) {
  const paddleEl = document.createElement("div");
  paddleEl.className = "entity paddle";

  const ballEl = document.createElement("div");
  ballEl.className = "entity ball";

  gameEl.appendChild(paddleEl);
  gameEl.appendChild(ballEl);

  let brickEls = [];

  function setPos(el, x, y) {
    el.style.transform = `translate(${x}px, ${y}px)`;
  }

  function renderBricks(state) {
    // remove old
    for (const el of brickEls) gameEl.removeChild(el);
    brickEls = [];

    // create new
    for (const br of state.bricks) {
      const el = document.createElement("div");
      el.className = `entity brick color${br.color}`;
      el.style.width = br.w + "px";
      el.style.height = br.h + "px";
      setPos(el, br.x, br.y);
      brickEls.push(el);
      gameEl.appendChild(el);
    }
  }

  function removeBrickAt(index) {
    const el = brickEls[index];
    if (!el) return;
    gameEl.removeChild(el);
    brickEls.splice(index, 1);
  }

  function draw(state) {
    setPos(paddleEl, state.paddle.x, state.paddle.y);
    setPos(ballEl, state.ball.x, state.ball.y);
  }

  return {
    renderBricks,
    removeBrickAt,
    draw,
  };
}
