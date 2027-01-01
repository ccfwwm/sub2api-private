// One callback for all widgets on a page. A stalled or failed script must
// release the callback and the DOM element so a later retry can start over.
let pending: Promise<void> | undefined

export function loadTurnstile(): Promise<void> {
  if (window.turnstile) return Promise.resolve()
  if (pending) return pending
  pending = new Promise<void>((resolve, reject) => {
    const script = document.createElement('script')
    script.src = 'https://challenges.cloudflare.com/turnstile/v0/api.js?onload=onTurnstileLoad'
    script.async = true
    const finish = () => {
      window.clearTimeout(timeout)
      script.onerror = null
      delete window.onTurnstileLoad
      if (window.turnstile) resolve()
      else {
        script.remove()
        reject(new Error('Turnstile unavailable'))
      }
    }
    const timeout = window.setTimeout(finish, 15000)
    window.onTurnstileLoad = finish
    script.onerror = finish
    document.head.appendChild(script)
  }).finally(() => { pending = undefined })
  return pending
}
