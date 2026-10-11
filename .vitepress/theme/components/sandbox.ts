// Starts the service worker that runs the live examples (public/sandbox/sw.js)
// and hands its request reports to the <IridiumDemo> they came from.
export type SandboxRequest = { method: string; path: string; status: number; ms: number; stream: boolean }
type Ready = { iridium: string }

let ready: Promise<Ready> | undefined
let worker: ServiceWorker | undefined
const listeners = new Map<string, Set<(r: SandboxRequest) => void>>()
let listening = false

export function sandbox(): Promise<Ready> {
  listen()
  ready ??= (async () => {
    const reg = await navigator.serviceWorker.register('/sandbox/sw.js', { scope: '/sandbox/' })
    // prefer a newer worker that's still installing (a deploy changed sw.js)
    const pending = reg.installing ?? reg.waiting
    worker = pending ? await activated(pending) : reg.active!
    return await new Promise<Ready>((resolve, reject) => {
      const timeout = setTimeout(() => reject(new Error('Iridium took too long to start')), 90_000)
      const onMessage = (e: MessageEvent) => {
        if (e.data?.type !== 'iridium-ready' && e.data?.type !== 'iridium-error') return
        clearTimeout(timeout)
        navigator.serviceWorker.removeEventListener('message', onMessage)
        if (e.data.type === 'iridium-error') reject(new Error(e.data.message))
        else resolve(e.data)
      }
      navigator.serviceWorker.addEventListener('message', onMessage)
      worker!.postMessage('boot')
    })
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
      if (document.visibilityState === 'visible') worker?.postMessage('ping')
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

function activated(w: ServiceWorker): Promise<ServiceWorker> {
  return new Promise(resolve => {
    if (w.state === 'activated') return resolve(w)
    w.addEventListener('statechange', () => {
      if (w.state === 'activated') resolve(w)
    })
  })
}
