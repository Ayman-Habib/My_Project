// API helper (no frameworks)
async function apiFetch(path, opts = {}) {
  const res = await fetch(path, {
    credentials: "include",
    headers: { "Content-Type": "application/json", ...(opts.headers || {}) },
    ...opts,
  })
  const data = await res.json().catch(() => ({}))
  if (!res.ok) {
    const msg = data && data.error ? data.error : `Request failed (${res.status})`
    throw new Error(msg)
  }
  return data
}

export const api = {
  me: () => apiFetch("/api/me"),
  register: (body) => apiFetch("/api/register", { method: "POST", body: JSON.stringify(body) }),
  login: (body) => apiFetch("/api/login", { method: "POST", body: JSON.stringify(body) }),
  logout: () => apiFetch("/api/logout", { method: "POST" }),
  categories: () => apiFetch("/api/categories"),
  posts: ({ category = "" } = {}) => {
    const qs = category ? `?category=${encodeURIComponent(category)}` : ""
    return apiFetch(`/api/posts${qs}`)
  },
  createPost: (body) => apiFetch("/api/posts", { method: "POST", body: JSON.stringify(body) }),
  post: (id) => apiFetch(`/api/posts/${id}`),
  comments: (postId) => apiFetch(`/api/posts/${postId}/comments`),
  createComment: (postId, body) => apiFetch(`/api/posts/${postId}/comments`, { method: "POST", body: JSON.stringify(body) }),
  chatUsers: () => apiFetch("/api/chat/users"),
  messages: (otherUserId, { before, beforeId, limit = 10 } = {}) => {
    const qs = new URLSearchParams()
    if (before) qs.set("before", String(before))
    if (beforeId) qs.set("beforeId", String(beforeId))
    qs.set("limit", String(limit))
    return apiFetch(`/api/messages/${otherUserId}?${qs.toString()}`)
  },
}
