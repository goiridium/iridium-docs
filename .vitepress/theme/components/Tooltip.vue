<template>
  <span 
    class="tooltip"
    @pointerenter="handlePointerEnter"
    @pointerleave="handlePointerLeave"
    @focusin="handleFocusIn"
    @focusout="handleFocusOut"
  >
    <span 
      class="tooltip-trigger"
      :class="{ 'text-trigger': !!text || $slots.text, 'icon-trigger': !text && !$slots.text }"
      ref="triggerEl"
      tabindex="0"
      role="button"
      :aria-haspopup="'dialog'"
      :aria-expanded="isVisible"
      @click="handleClick"           
    >
      <template v-if="text || $slots.text">
        <slot name="text">{{ text }}</slot>
      </template>
      <template v-else>
        <span class="tooltip-icon">?</span>
      </template>
    </span>

    <div 
      class="tooltip-box" 
      ref="tooltipEl"
      role="tooltip"
      :class="{ 
        show: isVisible, 
        'position-below': positionBelow,
        'align-left': alignLeft,
        'align-right': alignRight
      }"
      :style="tooltipStyles"
      @pointerdown.stop           
      @click.stop                 
      @touchstart.stop             
      @touchend.stop
    >
      <slot name="tip" v-if="$slots.tip"></slot>
      <div v-else v-html="tip"></div>
    </div>
  </span>
</template>

<script setup lang="ts">
import { ref, nextTick, computed, onMounted, onBeforeUnmount } from 'vue'

defineProps<{ text?: string; tip?: string }>()

const triggerEl = ref<HTMLElement | null>(null)
const tooltipEl = ref<HTMLElement | null>(null)
const isVisible = ref(false)
const positionBelow = ref(false)
const alignLeft = ref(false)
const alignRight = ref(false)
const dynamicWidth = ref<string>('')

const isTouchDevice = navigator.maxTouchPoints > 0 || 'ontouchstart' in window

const tooltipStyles = computed(() => {
  if (!dynamicWidth.value) return {}
  return { width: dynamicWidth.value, maxWidth: dynamicWidth.value }
})

function show() {
  isVisible.value = true
  nextTick().then(() => {
    requestAnimationFrame(() => updatePosition())
  })
}

function hide() {
  isVisible.value = false
  alignLeft.value = false
  alignRight.value = false
  dynamicWidth.value = ''
}

function handlePointerEnter() {
  if (isTouchDevice) return
  show()
}

function handlePointerLeave() {
  if (isTouchDevice) return
  hide()
}

function handleFocusIn() {
  show()
}

// Only hide when focus moves completely outside trigger + tooltip
function handleFocusOut(e: FocusEvent) {
  const next = e.relatedTarget as Node | null
  const insideTrigger = !!(triggerEl.value && next && triggerEl.value.contains(next))
  const insideTooltip = !!(tooltipEl.value && next && tooltipEl.value.contains(next))
  if (insideTrigger || insideTooltip) return
  if (isTouchDevice) return
  hide()
}

// Touch-friendly toggle on the trigger only
function handleClick(e: MouseEvent) {
  if (!isTouchDevice) return
  if (!isVisible.value) {
    show()
  } else {
    // Second tap on trigger closes
    const target = e.target as Node
    if (tooltipEl.value && !tooltipEl.value.contains(target)) hide()
  }
}

function getViewport() {
  const vv = (window as any).visualViewport
  return vv
    ? { width: vv.width, height: vv.height, offsetTop: vv.offsetTop, offsetLeft: vv.offsetLeft }
    : { width: document.documentElement.clientWidth, height: window.innerHeight, offsetTop: 0, offsetLeft: 0 }
}

function updatePosition() {
  if (!triggerEl.value || !tooltipEl.value) return

  alignLeft.value = false
  alignRight.value = false
  dynamicWidth.value = ''

  const triggerRect = triggerEl.value.getBoundingClientRect()
  const { width: vpW, height: vpH, offsetTop, offsetLeft } = getViewport()
  const gap = 8
  const viewportPadding = 16

  const topInVV = triggerRect.top - offsetTop
  const bottomInVV = triggerRect.bottom - offsetTop
  const tooltipRect = tooltipEl.value.getBoundingClientRect()
  const spaceAbove = topInVV
  const spaceBelow = vpH - bottomInVV
  positionBelow.value = spaceAbove < tooltipRect.height + gap && spaceBelow > spaceAbove

  const triggerCenter = (triggerRect.left - offsetLeft) + triggerRect.width / 2
  const availableWidth = vpW - (2 * viewportPadding)

  tooltipEl.value.style.width = ''
  tooltipEl.value.style.maxWidth = `${Math.min(350, availableWidth)}px`

  const naturalWidth = tooltipEl.value.getBoundingClientRect().width
  const half = naturalWidth / 2
  const leftEdgeCentered = triggerCenter - half
  const rightEdgeCentered = triggerCenter + half

  let finalWidth = naturalWidth
  let needsAlignment = false

  if (rightEdgeCentered > (vpW - viewportPadding)) {
    alignRight.value = true
    needsAlignment = true
    const availableFromRight = vpW - (triggerRect.right - offsetLeft) - viewportPadding
    const availableFromTriggerStart = triggerRect.width + availableFromRight
    if (finalWidth > availableFromTriggerStart) {
      finalWidth = Math.max(availableFromTriggerStart, 200)
    }
  } else if (leftEdgeCentered < viewportPadding) {
    alignLeft.value = true
    needsAlignment = true
    const availableFromLeft = vpW - (triggerRect.left - offsetLeft) - viewportPadding
    if (finalWidth > availableFromLeft) {
      finalWidth = Math.max(availableFromLeft, 200)
    }
  }

  if (needsAlignment || finalWidth !== naturalWidth) {
    dynamicWidth.value = `${finalWidth}px`
  }
}

function onDocPointerDown(e: Event) {
  if (!isVisible.value) return
  const t = e.target as Node
  if (triggerEl.value && triggerEl.value.contains(t)) return
  if (tooltipEl.value && tooltipEl.value.contains(t)) return
  hide()
}

function onKeydown(e: KeyboardEvent) {
  if (e.key === 'Escape' && isVisible.value) hide()
}

onMounted(() => {
  document.addEventListener('pointerdown', onDocPointerDown, { passive: true })
  document.addEventListener('keydown', onKeydown)
  if (window.visualViewport) {
    window.visualViewport.addEventListener('resize', updatePosition)
    window.visualViewport.addEventListener('scroll', updatePosition)
  } else {
    window.addEventListener('resize', updatePosition)
    window.addEventListener('scroll', updatePosition, { passive: true })
  }
})

onBeforeUnmount(() => {
  document.removeEventListener('pointerdown', onDocPointerDown)
  document.removeEventListener('keydown', onKeydown)
  if (window.visualViewport) {
    window.visualViewport.removeEventListener('resize', updatePosition)
    window.visualViewport.removeEventListener('scroll', updatePosition)
  } else {
    window.removeEventListener('resize', updatePosition)
    window.removeEventListener('scroll', updatePosition)
  }
})
</script>

<style scoped>
.tooltip {
  position: relative;
  display: inline-block;
}

.tooltip-trigger {
  cursor: help;
  border-bottom: 1px dotted;
  text-decoration: none;
  font-weight: 500;
  touch-action: manipulation;
}

/* Hug short content but allow horizontal growth up to a cap */
.tooltip-box {
  position: absolute;
  bottom: 100%;
  left: 50%;
  transform: translateX(-50%);
  margin-bottom: 4px;

  inline-size: max-content;
  max-inline-size: min(44ch, calc(100vw - 32px));
  display: inline-block;
  box-sizing: border-box;

  background-color: var(--vp-c-bg-soft);
  border: 1px solid var(--vp-c-divider);
  padding: 8px;
  border-radius: 8px;
  box-shadow: var(--vp-shadow-3);
  z-index: 99999;
  font-size: 14px;
  line-height: 1.4;

  white-space: normal;
  overflow-wrap: anywhere;
  hyphens: auto;

  opacity: 0;
  visibility: hidden;
  pointer-events: none;
  transition: opacity 0.2s, visibility 0.2s;
  touch-action: manipulation; /* hint tap-only interactions */
}

.tooltip-box.align-left { left: 0; transform: translateX(0); }
.tooltip-box.align-right { left: auto; right: 0; transform: translateX(0); }

.tooltip-box.position-below {
  bottom: auto;
  top: 100%;
  margin-bottom: 0;
  margin-top: 8px;
}

.tooltip-box.show {
  opacity: 1;
  visibility: visible;
  pointer-events: auto; /* allow interactions when shown */
}

/* Make the buffer non-interactive so it never swallows taps */
.tooltip-box::before {
  content: '';
  position: absolute;
  bottom: -8px;
  left: 0; 
  right: 0; 
  height: 8px;
  background: transparent;
  pointer-events: none; /* critical for mobile hit-testing */
}

.tooltip-box.position-below::before {
  bottom: auto;
  top: -8px;
}

.tooltip-box :deep(a) {
  color: var(--vp-c-brand-1);
  font-weight: 500;
  text-decoration: underline;
}

.tooltip-box :deep(p) { margin: 0; }
.tooltip-box :deep(p:not(:last-child)) { margin-bottom: 3px; }

.tooltip-box :deep(code) {
  color: var(--vp-c-brand-1);
  background-color: var(--vp-c-brand-soft);
  padding: 2px 6px;
  border-radius: 4px;
  font-size: 13px;
}

.tooltip-trigger.text-trigger {
  cursor: help;
  font-weight: 500;
  border-bottom: 1px dotted;
}
.tooltip-trigger.icon-trigger { border-bottom: none; }

.tooltip-icon {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 18px;
  height: 18px;
  font-size: 12px;
  font-weight: bold;
  color: var(--vp-c-text-1);
  background-color: var(--vp-c-bg-soft);
  border-radius: 50%;
  border: 1px solid var(--vp-c-divider);
  cursor: help;
  line-height: 1;
  text-align: center;
  user-select: none;
}

/* Mobile-specific */
@media (max-width: 768px) {
  .tooltip-box {
    font-size: 13px;
    padding: 6px 8px;
    max-width: calc(100vw - 24px);
  }
}
</style>
