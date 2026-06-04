// Single-page app (no frameworks). UI is injected via JavaScript.
// index.html is minimal; all markup is generated here.

import { api } from "./api.js";
import { wsClient } from "./ws.js";

/* ---------------- UI injection ---------------- */

const TEMPLATE = `
  <header class="topbar">
    <div class="brand">
      <div class="logo">RT</div>
      <h1>Real-Time Forum</h1>
    </div>
    <div class="top-actions">
      <span id="wsStatus" class="pill pill-off">WS: disconnected</span>
      <span id="meBadge" class="pill hidden"></span>
      <button id="btnLogout" class="btn hidden">Logout</button>
    </div>
  </header>

  <main class="container">
    <!-- AUTH VIEW -->
    <section id="viewAuth" class="view">
      <div class="auth-tabs">
        <button id="tabLogin" class="btn btn-primary" type="button">Login</button>
        <button id="tabRegister" class="btn" type="button">Register</button>
      </div>

      <div class="auth-grid">
        <div class="card" id="cardLogin">
          <h2>Login</h2>
          <form id="loginForm" autocomplete="on">
            <label>Nickname or Email
              <input name="login" required />
            </label>
            <label>Password
              <input name="password" type="password" required />
            </label>
            <button class="btn btn-primary" type="submit">Login</button>
            <p class="muted">Use your nickname or email + password.</p>
          </form>
        </div>

        <div class="card hidden" id="cardRegister">
          <h2>Register</h2>
          <form id="registerForm" autocomplete="on">
            <label>Nickname
              <input name="nickname" minlength="2" required />
            </label>

            <div class="grid2">
              <label>Age
                <input name="age" type="number" min="1" max="120" required />
              </label>
              <label>Gender
                <select name="gender" required>
                  <option value="">Select</option>
                  <option>Male</option>
                  <option>Female</option>
                  <option>Other</option>
                </select>
              </label>
            </div>

            <div class="grid2">
              <label>First Name
                <input name="firstName" minlength="2" required />
              </label>
              <label>Last Name
                <input name="lastName" minlength="2" required />
              </label>
            </div>

            <label>Email
              <input name="email" type="email" required />
            </label>

            <label>Password
              <input name="password" type="password" minlength="6" required />
            </label>

            <button class="btn btn-primary" type="submit">Create account</button>
            <p class="muted">Password must be at least 6 characters.</p>
          </form>
        </div>
      </div>

      <div id="authError" class="toast hidden"></div>
    </section>

    <!-- APP VIEW -->
    <section id="viewApp" class="view hidden">
      <div class="app-grid">
        <!-- LEFT: forum -->
        <section class="panel">
          <div class="panel-head">
            <h2>Posts</h2>
            <div class="panel-actions">
              <select id="categoryFilter" class="select">
                <option value="">All categories</option>
              </select>
              <button id="btnNewPost" class="btn btn-primary">New Post</button>
            </div>
          </div>

          <div class="panel-body">
            <div id="postFeed" class="feed"></div>
          </div>
        </section>

        <!-- MIDDLE: post detail -->
        <section class="panel">
          <div class="panel-head">
            <h2 id="postTitle">Open a post</h2>
          </div>
          <div class="panel-body">
            <div id="postMeta" class="muted"></div>
            <div id="postBody" class="post-body"></div>

            <hr class="sep" />

            <div id="commentsWrap" class="comments hidden">
              <h3>Comments</h3>
              <div id="commentList" class="comment-list"></div>

              <form id="commentForm" class="comment-form">
                <textarea name="content" rows="3" placeholder="Write a comment..." required></textarea>
                <button class="btn btn-primary" type="submit">Comment</button>
              </form>
            </div>
          </div>
        </section>

        <!-- RIGHT: private chat -->
        <section class="panel chat-panel">
          <div class="panel-head">
            <h2>Private Messages</h2>
          </div>

          <div class="panel-body chat-grid">
            <aside class="chat-users">
              <div class="muted small">Online / Offline</div>
              <div id="chatUsers" class="user-list"></div>
            </aside>

            <section class="chat-main">
              <div class="chat-head">
                <div>
                  <div class="muted small">Chatting with</div>
                  <div id="chatWith" class="chat-with">-</div>
                </div>
                <div id="chatStatus" class="pill pill-off">no chat selected</div>
              </div>

              <div id="chatMessages" class="chat-messages"></div>

              <form id="chatForm" class="chat-form">
                <input name="content" placeholder="Type a message..." autocomplete="off" required />
                <button class="btn btn-primary" type="submit">Send</button>
              </form>
            </section>
          </div>
        </section>
      </div>
    </section>

    <!-- MODALS -->
    <div id="modalBackdrop" class="backdrop hidden"></div>

    <section id="modalPost" class="modal hidden" role="dialog" aria-modal="true">
      <div class="modal-head">
        <h2>New Post</h2>
        <button id="btnClosePostModal" class="btn">Close</button>
      </div>
      <form id="postForm" class="modal-body">
        <label>Title
          <input name="title" minlength="3" required />
        </label>
        <label>Category
          <select name="category" id="postCategory" required></select>
        </label>
        <label>Content
          <textarea name="content" rows="6" required></textarea>
        </label>
        <button class="btn btn-primary" type="submit">Create</button>
      </form>
    </section>

    <div id="toast" class="toast hidden"></div>
  </main>
`;

function mountUI() {
  const host = document.getElementById("app") || document.body;
  host.innerHTML = TEMPLATE;
}

function showFatal(err) {
  const host = document.getElementById("app") || document.body;
  host.innerHTML = `
    <div style="max-width:720px;margin:48px auto;padding:16px;border:1px solid rgba(0,0,0,.12);border-radius:12px;background:#fff">
      <h2 style="margin:0 0 8px">JavaScript error</h2>
      <div style="font-family:ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, 'Liberation Mono', 'Courier New', monospace;white-space:pre-wrap">${escapeHtml(String(err && err.message ? err.message : err))}</div>
      <p style="margin:12px 0 0;opacity:.75">Open DevTools Console for details.</p>
    </div>
  `;
}

/* ---------------- App ---------------- */

const $ = (sel) => document.querySelector(sel);

let el = {};

const state = {
  me: null,
  categories: [],
  posts: [],
  activePost: null,
  chatUsers: [],
  // Store user IDs as strings to avoid number/string mismatches
  // across REST responses, WS payloads, and localStorage.
  unread: new Set(),
  activeChatUser: null,
  msgCursorBefore: null,
  msgCursorBeforeId: null,
  msgLoading: false,
  msgHasMore: true,
};

const uid = (v) => (v === null || v === undefined ? "" : String(v));

function unreadStorageKey() {
  return state.me ? `rtf_unread_${state.me.id}` : "rtf_unread";
}

function loadUnreadFromStorage() {
  try {
    const raw = localStorage.getItem(unreadStorageKey());
    const arr = raw ? JSON.parse(raw) : [];
    const normalized = Array.isArray(arr) ? arr.map(uid).filter(Boolean) : [];
    state.unread = new Set(normalized);
  } catch {
    state.unread = new Set();
  }
}

function saveUnreadToStorage() {
  try {
    localStorage.setItem(unreadStorageKey(), JSON.stringify(Array.from(state.unread || [])));
  } catch {
    // ignore
  }
}

function cacheEls() {
  el = {
    viewAuth: $("#viewAuth"),
    viewApp: $("#viewApp"),
    authError: $("#authError"),

    wsStatus: $("#wsStatus"),
    meBadge: $("#meBadge"),
    btnLogout: $("#btnLogout"),

    loginForm: $("#loginForm"),
    registerForm: $("#registerForm"),
    tabLogin: $("#tabLogin"),
    tabRegister: $("#tabRegister"),
    cardLogin: $("#cardLogin"),
    cardRegister: $("#cardRegister"),

    categoryFilter: $("#categoryFilter"),
    btnNewPost: $("#btnNewPost"),
    postFeed: $("#postFeed"),

    postTitle: $("#postTitle"),
    postMeta: $("#postMeta"),
    postBody: $("#postBody"),

    commentList: $("#commentList"),
    commentForm: $("#commentForm"),
    commentsWrap: $("#commentsWrap"),

    chatUsers: $("#chatUsers"),
    chatWith: $("#chatWith"),
    chatStatus: $("#chatStatus"),
    chatMessages: $("#chatMessages"),
    chatForm: $("#chatForm"),

    modalBackdrop: $("#modalBackdrop"),
    modalPost: $("#modalPost"),
    btnClosePostModal: $("#btnClosePostModal"),
    postForm: $("#postForm"),
    postCategory: $("#postCategory"),

    toast: $("#toast"),
  };
}

function throttle(fn, wait = 250) {
  let last = 0;
  let timer = null;
  return (...args) => {
    const now = Date.now();
    const remaining = wait - (now - last);
    if (remaining <= 0) {
      last = now;
      fn(...args);
    } else {
      clearTimeout(timer);
      timer = setTimeout(() => {
        last = Date.now();
        fn(...args);
      }, remaining);
    }
  };
}

function showToast(msg, where = "global") {
  const t = where === "auth" ? el.authError : el.toast;
  if (!t) return;
  t.textContent = msg || "Something went wrong";
  t.classList.remove("hidden");
  setTimeout(() => t.classList.add("hidden"), 2600);
}

function formatTs(ts) {
  const d = new Date(ts * 1000);
  return d.toLocaleString();
}

function showAuth(which) {
  const isLogin = which === "login";
  el.cardLogin.classList.toggle("hidden", !isLogin);
  el.cardRegister.classList.toggle("hidden", isLogin);
  el.tabLogin.classList.toggle("btn-primary", isLogin);
  el.tabRegister.classList.toggle("btn-primary", !isLogin);
}

async function boot() {
  try {
    const meRes = await api.me();
    if (meRes.user) {
      state.me = meRes.user;
      await enterApp();
      return;
    }
  } catch {
    // ignore
  }
  enterAuth();
}

function enterAuth() {
  document.body.dataset.auth = "0";
  el.viewAuth.classList.remove("hidden");
  el.viewApp.classList.add("hidden");
  el.btnLogout.classList.add("hidden");
  el.meBadge.classList.add("hidden");
  showAuth("login");
}

async function enterApp() {
  document.body.dataset.auth = "1";
  el.viewAuth.classList.add("hidden");
  el.viewApp.classList.remove("hidden");
  el.btnLogout.classList.remove("hidden");
  el.meBadge.classList.remove("hidden");
  el.meBadge.textContent = `@${state.me.nickname}`;

  // restore unread indicators (useful if the auditor refreshes)
  loadUnreadFromStorage();

  await loadCategories();
  await loadPosts();
  if (el.commentsWrap) el.commentsWrap.classList.add("hidden");
  await loadChatUsers();
  hookChatScroll();
  connectWS();
}

function markUnread(userId) {
  const id = uid(userId);
  if (!id) return;
  if (!state.unread) state.unread = new Set();
  if (state.activeChatUser && uid(state.activeChatUser.id) === id) return;
  state.unread.add(id);
  saveUnreadToStorage();
  renderChatUsers();
}

function connectWS() {
  wsClient.setOnOpen(() => {
    el.wsStatus.textContent = "WS: connected";
    el.wsStatus.classList.add("pill-on");
    el.wsStatus.classList.remove("pill-off");
  });

  wsClient.setOnClose(() => {
    el.wsStatus.textContent = "WS: disconnected";
    el.wsStatus.classList.remove("pill-on");
    el.wsStatus.classList.add("pill-off");
  });

  wsClient.setOnStatus((on) => {
    el.wsStatus.classList.toggle("pill-on", on);
    el.wsStatus.classList.toggle("pill-off", !on);
  });

  wsClient.setOnMessage(handleWS);
  wsClient.connect();
}

function handleWS(msg) {
  if (!msg || !msg.type) return;

  if (msg.type === "pm_new") {
    // server sends: { with: <userID>, at: <ts> }
    // Refresh the users list so it stays sorted by last message time.
    // Unread badge is driven by the actual "pm" event (which includes sender/receiver).
    loadChatUsers();
    return;
  }

  if (msg.type === "pm") {
    const d = msg.data;
    if (!d) return;

    const meId = uid(state.me && state.me.id);
    const senderId = uid(d.senderId);
    const receiverId = uid(d.receiverId);
    const otherId = senderId === meId ? receiverId : senderId;
    const isOpen = state.activeChatUser && uid(state.activeChatUser.id) === otherId;

    if (isOpen) {
      appendMessage({
        id: d.id,
        senderId: d.senderId,
        senderName: d.senderName,
        receiverId: d.receiverId,
        content: d.content,
        createdAt: d.createdAt,
      }, { prepend: false });
      scrollChatToBottom();
    } else {
      // only mark unread for incoming messages
      if (senderId !== meId) markUnread(otherId);
      loadChatUsers();
    }
    return;
  }

  if (msg.type === "presence") {
    loadChatUsers().then(() => {
      if (state.activeChatUser) {
        const u = state.chatUsers.find(x => uid(x.id) === uid(state.activeChatUser.id));
        if (u) {
          state.activeChatUser = u;
          el.chatStatus.textContent = u.online ? "online" : "offline";
          el.chatStatus.classList.toggle("pill-on", !!u.online);
          el.chatStatus.classList.toggle("pill-off", !u.online);
          setChatSendEnabled(!!u.online);
        }
      }
    });
  }
}

async function loadCategories() {
  const res = await api.categories();
  state.categories = res.categories || [];
  el.categoryFilter.innerHTML = `<option value="">All categories</option>`;
  el.postCategory.innerHTML = "";
  for (const c of state.categories) {
    const opt1 = document.createElement("option");
    opt1.value = c;
    opt1.textContent = c;
    el.categoryFilter.appendChild(opt1);

    const opt2 = document.createElement("option");
    opt2.value = c;
    opt2.textContent = c;
    el.postCategory.appendChild(opt2);
  }
}

async function loadPosts() {
  const res = await api.posts();
  state.posts = res.posts || [];
  renderPosts();
}

function renderPosts() {
  el.postFeed.innerHTML = "";
  for (const p of state.posts) {
    const div = document.createElement("div");
    div.className = "feed-item";
    div.innerHTML = `
      <div class="feed-title">${escapeHtml(p.title)}</div>
      <div class="muted small">${escapeHtml(p.category)} • by @${escapeHtml(p.nickname)} • ${formatTs(p.createdAt)}</div>
      <div class="small">${escapeHtml((p.content || "").slice(0, 140))}${(p.content || "").length > 140 ? "…" : ""}</div>
    `;
    div.addEventListener("click", () => openPost(p.id));
    el.postFeed.appendChild(div);
  }
}

async function openPost(postId) {
  const res = await api.post(postId);
  state.activePost = res.post;
  renderPostDetail();
  if (el.commentsWrap) el.commentsWrap.classList.remove('hidden');
  await loadComments(postId);
}

function renderPostDetail() {
  const p = state.activePost;
  if (!p) return;
  el.postTitle.textContent = p.title;
  el.postMeta.textContent = `${p.category} • by @${p.nickname} • ${formatTs(p.createdAt)}`;
  el.postBody.textContent = p.content || "";
}

async function loadComments(postId) {
  const res = await api.comments(postId);
  const comments = res.comments || [];
  el.commentList.innerHTML = "";
  for (const c of comments) {
    const div = document.createElement("div");
    div.className = "comment";
    div.innerHTML = `
      <div class="muted small">@${escapeHtml(c.nickname)} • ${formatTs(c.createdAt)}</div>
      <div>${escapeHtml(c.content)}</div>
    `;
    el.commentList.appendChild(div);
  }
}

async function loadChatUsers() {
  const res = await api.chatUsers();
  state.chatUsers = res.users || [];
  renderChatUsers();
}

function renderChatUsers() {
  el.chatUsers.innerHTML = "";
  for (const u of state.chatUsers) {
    if (state.me && uid(u.id) === uid(state.me.id)) continue;

    const row = document.createElement("div");
    row.className = "user-row";
    if (state.activeChatUser && uid(state.activeChatUser.id) === uid(u.id)) row.classList.add("active");

    const status = u.online ? "online" : "offline";
    const isUnread = state.unread && state.unread.has(uid(u.id));
    const lastLine = isUnread
      ? `<div class="unread-text small">New message!</div>`
      : `<div class="muted small">${u.lastMessageAt ? formatTs(u.lastMessageAt) : "No messages yet"}</div>`;
    row.innerHTML = `
      <div class="dot ${status}"></div>
      <div class="user-main">
        <div class="user-name">@${escapeHtml(u.nickname)}${isUnread ? ' <span class="badge">NEW</span>' : ''}</div>
        ${lastLine}
      </div>
    `;
    row.addEventListener("click", () => openChat(u));
    el.chatUsers.appendChild(row);
  }
}

async function openChat(user) {
  state.activeChatUser = user;
  if (state.unread) {
    state.unread.delete(uid(user.id));
    saveUnreadToStorage();
  }
  el.chatWith.textContent = `@${user.nickname}`;
  el.chatStatus.textContent = user.online ? "online" : "offline";
  el.chatStatus.classList.toggle("pill-on", !!user.online);
  el.chatStatus.classList.toggle("pill-off", !user.online);

  setChatSendEnabled(!!user.online);

  el.chatMessages.innerHTML = "";
  state.msgCursorBefore = null;
  state.msgCursorBeforeId = null;
  state.msgHasMore = true;
  await loadMoreMessages({ initial: true });
  renderChatUsers();
  scrollChatToBottom();
}

async function loadMoreMessages({ initial = false } = {}) {
  if (!state.activeChatUser) return;
  if (state.msgLoading) return;
  if (!state.msgHasMore) return;

  state.msgLoading = true;
  try {
    const res = await api.messages(state.activeChatUser.id, {
      limit: 10,
      before: state.msgCursorBefore,
      beforeId: state.msgCursorBeforeId,
    });
    const msgs = res.messages || [];
    if (msgs.length === 0) {
      state.msgHasMore = false;
      return;
    }

    // Backend already returns messages in chronological order (oldest -> newest).
    // Keep rendering consistent across refresh and realtime.
    if (initial) {
      for (const m of msgs) appendMessage(m, { prepend: false });
    } else {
      const frag = document.createDocumentFragment();
      for (const m of msgs) frag.appendChild(buildMessageEl(m));
      el.chatMessages.insertBefore(frag, el.chatMessages.firstChild);
    }

    // Cursor should move to the oldest message we have.
    state.msgCursorBefore = msgs[0].createdAt;
    state.msgCursorBeforeId = msgs[0].id;
  } catch (err) {
    showToast(err.message);
  } finally {
    state.msgLoading = false;
  }
}

function buildMessageEl(m) {
  const div = document.createElement("div");
  div.className = "msg";

  const who = m.senderName || m.fromNickname || "unknown";
  div.innerHTML = `
    <div class="muted small">@${escapeHtml(who)} • ${formatTs(m.createdAt)}</div>
    <div>${escapeHtml(m.content)}</div>
  `;
  return div;
}

function appendMessage(m, { prepend } = { prepend: false }) {
  const div = buildMessageEl(m);
  if (prepend) el.chatMessages.prepend(div);
  else el.chatMessages.appendChild(div);
}


function hookChatScroll() {
  const onScroll = throttle(async () => {
    if (!state.activeChatUser) return;
    if (el.chatMessages.scrollTop <= 40) {
      const prevHeight = el.chatMessages.scrollHeight;
      await loadMoreMessages();
      const newHeight = el.chatMessages.scrollHeight;
      el.chatMessages.scrollTop = newHeight - prevHeight + el.chatMessages.scrollTop;
    }
  }, 300);

  el.chatMessages.addEventListener("scroll", onScroll);
}

function scrollChatToBottom() {
  el.chatMessages.scrollTop = el.chatMessages.scrollHeight;
}

function setChatSendEnabled(enabled) {
  const input = el.chatForm ? el.chatForm.querySelector('input[name="content"]') : null;
  const btn = el.chatForm ? el.chatForm.querySelector('button[type="submit"]') : null;
  if (input) {
    input.disabled = !enabled;
    input.placeholder = enabled ? "Type a message..." : "User is offline";
  }
  if (btn) btn.disabled = !enabled;
  if (el.chatForm) el.chatForm.classList.toggle('is-disabled', !enabled);
}

function openModal(modal) {
  el.modalBackdrop.classList.remove("hidden");
  modal.classList.remove("hidden");
}

function closeModal(modal) {
  el.modalBackdrop.classList.add("hidden");
  modal.classList.add("hidden");
}

function escapeHtml(s) {
  return String(s ?? "")
    .replaceAll("&", "&amp;")
    .replaceAll("<", "&lt;")
    .replaceAll(">", "&gt;")
    .replaceAll('"', "&quot;")
    .replaceAll("'", "&#39;");
}

function bindEvents() {
  el.tabLogin.addEventListener("click", () => showAuth("login"));
  el.tabRegister.addEventListener("click", () => showAuth("register"));

  el.loginForm.addEventListener("submit", async (e) => {
    e.preventDefault();
    const fd = new FormData(el.loginForm);
    try {
      const res = await api.login({
        login: fd.get("login"),
        password: fd.get("password"),
      });
      state.me = res.user;
      el.loginForm.reset();
      await enterApp();
    } catch (err) {
      showToast(err.message, "auth");
    }
  });

  el.registerForm.addEventListener("submit", async (e) => {
    e.preventDefault();
    const fd = new FormData(el.registerForm);
    const body = {
      nickname: fd.get("nickname"),
      age: Number(fd.get("age")),
      gender: fd.get("gender"),
      firstName: fd.get("firstName"),
      lastName: fd.get("lastName"),
      email: fd.get("email"),
      password: fd.get("password"),
    };
    try {
      const res = await api.register(body);
      state.me = res.user;
      el.registerForm.reset();
      await enterApp();
    } catch (err) {
      showToast(err.message, "auth");
    }
  });

  el.btnLogout.addEventListener("click", async () => {
    try { await api.logout(); } catch {}

    const key = unreadStorageKey();
    state.me = null;
    state.unread = new Set();
    try { localStorage.removeItem(key); } catch {}
    enterAuth();
  });

  el.btnNewPost.addEventListener("click", () => openModal(el.modalPost));
  el.btnClosePostModal.addEventListener("click", () => closeModal(el.modalPost));
  el.modalBackdrop.addEventListener("click", () => closeModal(el.modalPost));

  el.postForm.addEventListener("submit", async (e) => {
    e.preventDefault();
    const fd = new FormData(el.postForm);
    try {
      await api.createPost({
        title: fd.get("title"),
        category: fd.get("category"),
        content: fd.get("content"),
      });
      el.postForm.reset();
      closeModal(el.modalPost);
      await loadPosts();
    } catch (err) {
      showToast(err.message);
    }
  });

  el.commentForm.addEventListener("submit", async (e) => {
    e.preventDefault();
    if (!state.activePost) return;
    const fd = new FormData(el.commentForm);
    try {
      await api.createComment(state.activePost.id, { content: fd.get("content") });
      el.commentForm.reset();
      await loadComments(state.activePost.id);
    } catch (err) {
      showToast(err.message);
    }
  });

  el.chatForm.addEventListener("submit", async (e) => {
    e.preventDefault();
    if (!state.activeChatUser) return;

    if (!state.activeChatUser.online) {
      showToast("User is offline. You can't send messages.");
      return;
    }

    const fd = new FormData(el.chatForm);
    const content = String(fd.get("content") || "").trim();
    if (!content) return;

    el.chatForm.reset();
    wsClient.send("pm", { to: state.activeChatUser.id, content });
  });
}

/* ---------------- start ---------------- */

try {
  mountUI();
  cacheEls();
  bindEvents();
  boot();
} catch (err) {
  console.error(err);
  showFatal(err);
}

window.addEventListener("error", (e) => {
  console.error(e.error || e.message);
  showFatal(e.error || e.message);
});

