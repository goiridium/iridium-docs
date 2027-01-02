// Starts the service worker that runs the live examples (public/sandbox/sw.js)
// and hands its request reports to the <IridiumDemo> they came from.
export type SandboxRequest = { method: string; path: string; status: number; ms: number; stream: boolean }
type Ready = { iridium: string }

let ready: Promise<Ready> | undefined
let registration: ServiceWorkerRegistration | undefined
const listeners = new Map<string, Set<(r: SandboxRequest) => void>>()
let listening = false

export function sandbox(): Promise<Ready> {
  listen()
  ready ??= (async () => {
    // the Iridium WASM plugin's, built with the examples rather than the docs
    const { start } = await import(/* @vite-ignore */ new URL('/sandbox/rt/start.js', location.href).href)
    const started = await start({ url: '/sandbox/sw.js', scope: '/sandbox/' })
    registration = started.registration
    return started
  })().catch(err => {
    ready = undefined
    throw err
  })
  return ready
}

export function onRequest(slug: string, fn: (r: SandboxRequest) => void): () => void {
  if (!listeners.has(slug)) listeners.set(slug, new Set())
  listeners.get(slug)!.add(fn)
  return () => listeners.get(slug)?.delete(fn)
}

// The browser stops an idle service worker after about 30 seconds, which
// would restart Iridium. Ping it while an example is on screen.
let watchers = 0
let timer: ReturnType<typeof setInterval> | undefined
export function keepAlive(): () => void {
  if (watchers++ === 0) {
    timer = setInterval(() => {
      if (document.visibilityState === 'visible') registration?.active?.postMessage('ping')
    }, 20_000)
  }
  let stopped = false
  return () => {
    if (stopped) return
    stopped = true
    if (--watchers === 0) clearInterval(timer)
  }
}

function listen() {
  if (listening || !('serviceWorker' in navigator)) return
  listening = true
  navigator.serviceWorker.addEventListener('message', e => {
    if (e.data?.type !== 'iridium-request') return
    const { slug, method, path, status, ms, stream } = e.data
    listeners.get(slug)?.forEach(fn => fn({ method, path, status, ms, stream: !!stream }))
  })
  navigator.serviceWorker.startMessages()
}
