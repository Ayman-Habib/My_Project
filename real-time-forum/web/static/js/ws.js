// WebSocket client (plain JS)
export const wsClient = (() => {
  let ws = null
  let isOpen = false
  let onMessage = () => {}
  let onStatus = () => {}
  let onOpen = () => {}
  let onClose = () => {}

  function connect() {
    const proto = location.protocol === "https:" ? "wss" : "ws"
    ws = new WebSocket(`${proto}://${location.host}/ws`)
    ws.onopen = () => {
      isOpen = true
      onStatus(true)
      onOpen()
    }
    ws.onclose = () => {
      isOpen = false
      onStatus(false)
      onClose()
      // simple reconnect backoff
      setTimeout(() => {
        if (document.body.dataset.auth === "1") connect()
      }, 900)
    }
    ws.onerror = () => {}
    ws.onmessage = (ev) => {
      try {
        const msg = JSON.parse(ev.data)
        onMessage(msg)
      } catch {}
    }
  }

  function send(type, data) {
    if (!ws || !isOpen) return false
    ws.send(JSON.stringify({ type, data }))
    return true
  }

  return {
    connect,
    send,
    setOnMessage(fn) { onMessage = fn },
    setOnStatus(fn) { onStatus = fn },
    setOnOpen(fn) { onOpen = fn },
    setOnClose(fn) { onClose = fn },
    isOpen() { return isOpen },
  }
})()
