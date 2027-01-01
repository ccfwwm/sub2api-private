// Single-use handoff from the authenticated navigation guard to the mounting
// view. No TTL cache, persistence, speculative fetch, or sharing across routes.
export function firstLoad<T>() {
  let pending: { key: string; controller: AbortController; request: Promise<T> } | undefined

  function clear() {
    pending?.controller.abort()
    pending = undefined
  }

  function start(key: string, load: (signal: AbortSignal) => Promise<T>) {
    clear()
    const controller = new AbortController()
    const request = load(controller.signal)
    pending = { key, controller, request }
    // The import may fail or the request may reject before the view mounts.
    void request.catch(() => {})
  }

  function take(key: string, signal: AbortSignal) {
    if (!pending) return
    const entry = pending
    pending = undefined
    if (entry.key !== key || signal.aborted || entry.controller.signal.aborted) {
      entry.controller.abort()
      return
    }
    const abort = () => entry.controller.abort()
    signal.addEventListener('abort', abort, { once: true })
    return entry.request.finally(() => signal.removeEventListener('abort', abort))
  }

  return { start, take, clear }
}
