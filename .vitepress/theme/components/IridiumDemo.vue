<script setup lang="ts">
// A live Iridium example: the page /sandbox/<id>, rendered and answered by the
// real Iridium app in sandbox/, compiled to WebAssembly and running in a
// service worker (public/sandbox/sw.js). Nothing here imitates Iridium.
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useData } from 'vitepress'
import { onRequest, sandbox, keepAlive } from './sandbox'

const props = withDefaults(defineProps<{ id: string; minHeight?: number }>(), { minHeight: 0 })
const { isDark } = useData()

type State = 'idle' | 'starting' | 'live' | 'unsupported' | 'error'
const state = ref<State>('idle')
const root = ref<HTMLElement>()
const frame = ref<HTMLIFrameElement>()
const height = ref(96)
const version = ref('')
const log = ref<{ n: number; method: string; path: string; status: number; ms: number; stream: boolean }[]>([])

const label = computed(() => ({
  idle: 'Live example',
  starting: 'Starting Iridium',
  live: 'Live',
  unsupported: 'Live example unavailable',
  error: 'Live example unavailable',
})[state.value])

const veil = computed(() => ({
  idle: '',
  starting: 'Starting Iridium in your browser…',
  live: '',
  unsupported: 'Live examples need service workers, which this browser has turned off (private windows often do).',
  error: 'Iridium couldn’t start here. Reload to try again.',
})[state.value])

let seq = 0
let stopListening: (() => void) | undefined
let stopKeepAlive: (() => void) | undefined
let watchDoc: (() => void) | undefined
let io: IntersectionObserver | undefined

async function start() {
  if (state.value !== 'idle') return
  if (!('serviceWorker' in navigator) || typeof DecompressionStream === 'undefined') {
    state.value = 'unsupported'
    return
  }
  state.value = 'starting'
  try {
    const ready = await sandbox()
    version.value = ready.iridium.replace(/\.0\.\d{14}-[0-9a-f]{12}$/, '')
    frame.value!.src = `/sandbox/${props.id}`
  } catch {
    state.value = 'error'
  }
}

function onLoad() {
  const win = frame.value?.contentWindow as (Window & { Alpine?: any }) | null
  const doc = frame.value?.contentDocument
  if (!win || !doc || !frame.value?.src) return
  if (doc.title.startsWith('Iridium failed')) return void (state.value = 'error')
  state.value = 'live'
  syncTheme()
  watchDoc?.()
  // size the frame to the page, and to any open dropdown, date picker or toast
  // over it; minHeight is room kept for an overlay, so it applies only while
  // one is open and a closed example takes no more space than its content
  const fit = () => {
    const app = doc.querySelector('[data-app]') ?? doc.body
    let bottom = app.getBoundingClientRect().height
    // on narrow screens a panel's <main> is a screen-tall scroll box, and the
    // screen is this frame, so its height would only echo the frame's; size
    // to what's inside it instead
    const main = app.querySelector('main')
    if (main && getComputedStyle(main).overflowY !== 'visible') {
      for (const el of main.children) {
        bottom = Math.max(bottom, el.getBoundingClientRect().bottom + main.scrollTop)
      }
    }
    let open = false
    for (const el of doc.querySelectorAll('[data-popover], .flatpickr-calendar.open, .ir-toast-item')) {
      if (!el.getClientRects().length) continue
      open = true
      bottom = Math.max(bottom, el.getBoundingClientRect().bottom + 16)
    }
    height.value = Math.ceil(open ? Math.max(props.minHeight, bottom) : Math.max(96, bottom))
  }
  const ro = new ResizeObserver(fit)
  ro.observe(doc.body)
  const mo = new MutationObserver(fit)
  mo.observe(doc.body, { childList: true, subtree: true, attributes: true, attributeFilter: ['style', 'class'] })
  fit()
  watchDoc = () => { ro.disconnect(); mo.disconnect() }
}

// Iridium keeps its colour scheme in localStorage.theme, which the docs share
function syncTheme() {
  const dark = isDark.value
  try { localStorage.setItem('theme', dark ? 'dark' : 'light') } catch { /* storage blocked */ }
  const win = frame.value?.contentWindow as (Window & { Alpine?: any }) | null
  const doc = frame.value?.contentDocument
  if (!doc) return
  const store = win?.Alpine?.store?.('darkMode')
  if (store) {
    store.on = dark
    store.apply()
  } else {
    doc.documentElement.classList.toggle('dark', dark)
    doc.documentElement.classList.toggle('light', !dark)
  }
}

function reset() {
  log.value = []
  frame.value?.contentWindow?.location.reload()
}

onMounted(() => {
  try { localStorage.setItem('theme', isDark.value ? 'dark' : 'light') } catch { /* storage blocked */ }
  stopListening = onRequest(props.id, r => {
    log.value = [{ n: seq++, ...r, path: r.path.split('?')[0].replace(/^\/sandbox/, '') }, ...log.value].slice(0, 4)
  })
  io = new IntersectionObserver(entries => {
    const visible = entries.some(e => e.isIntersecting)
    if (visible) start()
    stopKeepAlive?.()
    stopKeepAlive = visible ? keepAlive() : undefined
  }, { rootMargin: '300px 0px' })
  io.observe(root.value!)
})

onBeforeUnmount(() => {
  io?.disconnect()
  stopListening?.()
  stopKeepAlive?.()
  watchDoc?.()
})

watch(isDark, syncTheme)
</script>

<template>
  <figure ref="root" class="ir-demo" :class="`is-${state}`">
    <figcaption class="ir-demo-bar">
      <span class="ir-demo-state"><i aria-hidden="true" />{{ label }}</span>
      <span v-if="version" class="ir-demo-meta">Iridium {{ version }} · in your browser</span>
      <button class="ir-demo-reset" type="button" :disabled="state !== 'live'" @click="reset">Reset</button>
    </figcaption>
    <div class="ir-demo-stage" :style="{ height: `${height}px` }">
      <iframe ref="frame" :title="`Live Iridium example: ${id}`" @load="onLoad" />
      <p v-if="veil" class="ir-demo-veil">{{ veil }}</p>
    </div>
    <ol class="ir-demo-log" aria-label="Requests this example made" aria-live="polite">
      <li v-for="r in log" :key="r.n">
        <b>{{ r.method }}</b>
        <span class="path">{{ r.path }}</span>
        <span class="status" :class="r.status >= 400 ? 'bad' : 'ok'">{{ r.status }}</span>
        <span class="ms">{{ r.stream ? 'stream' : `${r.ms} ms` }}</span>
      </li>
      <li v-if="!log.length" class="empty">Requests appear here, answered by Iridium running in your browser.</li>
    </ol>
  </figure>
</template>

<style scoped>
.ir-demo {
  margin: 16px 0 24px;
  border: 1px solid var(--ir-line-2);
  background: var(--ir-bg-2);
}
.ir-demo-bar {
  display: flex;
  align-items: center;
  gap: 12px;
  height: 36px;
  padding: 0 8px 0 14px;
  border-bottom: 1px solid var(--ir-line);
  font-family: var(--vp-font-family-mono);
  font-size: 11.5px;
  color: var(--ir-ink-3);
  white-space: nowrap;
}
.ir-demo-state {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  text-transform: uppercase;
  letter-spacing: 0.04em;
  color: var(--ir-ink-2);
}
.ir-demo-state i {
  width: 7px;
  height: 7px;
  border-radius: 50%;
  background: var(--ir-ink-3);
}
.is-starting .ir-demo-state i { background: var(--ir-acc); animation: ir-pulse 1s ease-in-out infinite; }
.is-live .ir-demo-state i { background: var(--ir-ok); box-shadow: 0 0 0 3px color-mix(in srgb, var(--ir-ok) 20%, transparent); }
.is-error .ir-demo-state i, .is-unsupported .ir-demo-state i { background: var(--ir-err); }
.ir-demo-meta { overflow: hidden; text-overflow: ellipsis; }
.ir-demo-reset {
  margin-left: auto;
  padding: 3px 9px;
  border: 1px solid var(--ir-line-2);
  font: inherit;
  color: var(--ir-ink-2);
  transition: color 0.2s, border-color 0.2s;
}
.ir-demo-reset:hover:not(:disabled) { color: var(--ir-ink); border-color: var(--ir-acc); }
.ir-demo-reset:disabled { opacity: 0.4; cursor: default; }
.ir-demo-stage {
  position: relative;
  transition: height 0.25s var(--ir-ease);
}
.ir-demo-stage iframe {
  display: block;
  width: 100%;
  height: 100%;
  border: 0;
  background: transparent;
  color-scheme: normal;
}
.ir-demo:not(.is-live) iframe { visibility: hidden; }
.ir-demo-veil {
  position: absolute;
  inset: 0;
  display: grid;
  place-items: center;
  margin: 0 !important;
  padding: 0 24px;
  text-align: center;
  font-family: var(--vp-font-family-mono);
  font-size: 12px;
  line-height: 1.6;
  color: var(--ir-ink-3);
}
.ir-demo-log {
  list-style: none;
  margin: 0 !important;
  padding: 8px 14px 9px !important;
  border-top: 1px solid var(--ir-line);
  font-family: var(--vp-font-family-mono);
  font-size: 11.5px;
  line-height: 1.75;
  color: var(--ir-ink-3);
}
.ir-demo-log li { display: flex; gap: 10px; margin: 0 !important; white-space: nowrap; }
.ir-demo-log li + li { opacity: 0.62; }
.ir-demo-log b { min-width: 36px; font-weight: 500; color: var(--ir-acc-text); }
.ir-demo-log .path { flex: 1; min-width: 0; overflow: hidden; text-overflow: ellipsis; color: var(--ir-ink-2); }
.ir-demo-log .ok { color: var(--ir-ok); }
.ir-demo-log .bad { color: var(--ir-err); }
.ir-demo-log .ms { min-width: 44px; text-align: right; }
.ir-demo-log .empty { white-space: normal; opacity: 1; }
@keyframes ir-pulse { 50% { opacity: 0.35; } }
/* edge to edge on phones, like VitePress code blocks */
@media (max-width: 639px) {
  .ir-demo { margin-left: -24px; margin-right: -24px; border-left: 0; border-right: 0; }
}
@media (prefers-reduced-motion: reduce) {
  .ir-demo-stage { transition: none; }
  .is-starting .ir-demo-state i { animation: none; }
}
</style>
