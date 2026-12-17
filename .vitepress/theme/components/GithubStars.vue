<script setup lang="ts">
import { onMounted, ref } from 'vue'

defineProps<{ hero?: boolean }>()

// Shown until the live count loads, and whenever GitHub can't be reached.
const stars = ref(34)
const KEY = 'ir-stars'

// Refreshes the count from GitHub at most once an hour per visitor.
onMounted(async () => {
  let saved: { n: number; at: number } | null = null
  try { saved = JSON.parse(localStorage.getItem(KEY) ?? 'null') } catch { /* storage is blocked */ }
  if (saved && Number.isInteger(saved.n)) {
    stars.value = saved.n
    if (Date.now() - saved.at < 36e5) return
  }
  try {
    const res = await fetch('https://api.github.com/repos/goiridium/iridium')
    if (!res.ok) return
    const count = (await res.json()).stargazers_count
    if (!Number.isInteger(count)) return
    stars.value = count
    localStorage.setItem(KEY, JSON.stringify({ n: count, at: Date.now() }))
  } catch { /* offline or storage is blocked: keep the count already shown */ }
})
</script>

<template>
  <a class="ir-gh" :class="{ hero }" href="https://github.com/goiridium/iridium" target="_blank" rel="noopener">
    <svg viewBox="0 0 24 24" aria-hidden="true"><path fill="currentColor" d="M12 .297c-6.63 0-12 5.373-12 12 0 5.303 3.438 9.8 8.205 11.385.6.113.82-.258.82-.577 0-.285-.01-1.04-.015-2.04-3.338.724-4.042-1.61-4.042-1.61C4.422 18.07 3.633 17.7 3.633 17.7c-1.087-.744.084-.729.084-.729 1.205.084 1.838 1.236 1.838 1.236 1.07 1.835 2.809 1.305 3.495.998.108-.776.417-1.305.76-1.605-2.665-.3-5.466-1.332-5.466-5.93 0-1.31.465-2.38 1.235-3.22-.135-.303-.54-1.523.105-3.176 0 0 1.005-.322 3.3 1.23.96-.267 1.98-.399 3-.405 1.02.006 2.04.138 3 .405 2.28-1.552 3.285-1.23 3.285-1.23.645 1.653.24 2.873.12 3.176.765.84 1.23 1.91 1.23 3.22 0 4.61-2.805 5.625-5.475 5.92.42.36.81 1.096.81 2.22 0 1.606-.015 2.896-.015 3.286 0 .315.21.69.825.57C20.565 22.092 24 17.592 24 12.297c0-6.627-5.373-12-12-12" /></svg>
    <span class="label">GitHub</span>
    <span class="count"><span class="star" aria-hidden="true">★</span>{{ stars.toLocaleString('en-US') }}<span class="visually-hidden"> stars</span></span>
  </a>
</template>

<style scoped>
.ir-gh {
  display: inline-flex;
  flex-shrink: 0;
  align-items: center;
  gap: 8px;
  height: 34px;
  padding: 0 12px;
  border: 1px solid var(--ir-ink-3);
  border-radius: var(--ir-r-sm);
  font-size: 13px;
  font-weight: 600;
  line-height: 1;
  white-space: nowrap;
  color: var(--ir-ink);
  text-decoration: none;
  transition: background .2s, border-color .2s;
}
.ir-gh:hover { background: var(--ir-bg-3); border-color: var(--ir-ink); }
.ir-gh svg { width: 16px; height: 16px; }
.count { display: inline-flex; align-items: center; gap: 5px; padding-left: 10px; border-left: 1px solid var(--ir-line-2); font-variant-numeric: tabular-nums; }
.star { color: #b7791f; }
.dark .star { color: #e3b341; }

/* on the docs home page, beside its other buttons */
.ir-gh.hero { height: 40px; padding: 0 16px; border-radius: 10px; background: var(--ir-bg-2); box-shadow: var(--ir-raise); font-size: 14px; }
.ir-gh.hero:hover { border-color: var(--ir-acc); }
.ir-gh.hero svg { width: 18px; height: 18px; }

/* in the top bar */
.ir-gh:not(.hero) { margin-left: 16px; }
@media (max-width: 1279px) {
  /* icon and count only; the label stays for screen readers */
  .ir-gh:not(.hero) { margin: 0 4px 0 8px; }
  .ir-gh:not(.hero) .label { position: absolute; width: 1px; height: 1px; overflow: hidden; clip: rect(0, 0, 0, 0); }
  .ir-gh:not(.hero) .count { padding-left: 0; border-left: 0; }
}
</style>
