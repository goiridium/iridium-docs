<template>
  <span
      class="tooltip"
      @pointerenter="handleTriggerEnter"
      @pointerleave="handleTriggerLeave"
      @focusin="handleFocusIn"
      @focusout="handleFocusOut"
  >
    <span
        class="tooltip-trigger"
        :class="{
          'text-trigger': hasText,
          'icon-trigger': !hasText,
          'is-bulb': !hasText && type === 'bulb'
        }"
        ref="triggerEl"
        tabindex="0"
        role="button"
        :aria-haspopup="'dialog'"
        :aria-expanded="isVisible"
        @pointerdown="handleTriggerPointerDown"
        @click="handleClick"
    >
      <template v-if="hasText">
        <slot name="text">{{ text }}</slot>
      </template>
      <template v-else>
        <span class="tooltip-icon" :class="{ 'bulb-icon': type === 'bulb' }">
          <Lightbulb v-if="type === 'bulb'" :size="16" stroke-width="2.5" />
          <span v-else>?</span>
        </span>
      </template>
    </span>

    <!-- Spans, not divs: a browser ends a paragraph at a <div>, so a tooltip in
         a paragraph would leave Vue another page than the one it rendered. -->
    <span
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
        @pointerenter="handleTooltipEnter"
        @pointerleave="handleTooltipLeave"
        @pointerdown.stop
        @touchstart.stop
        @click.stop
    >
      <slot name="tip" v-if="$slots.tip"></slot>
      <span v-else v-html="tip"></span>
    </span>
  </span>
</template>

<script setup lang="ts">
import { ref, nextTick, computed, onMounted, onBeforeUnmount, useSlots } from 'vue'
import { Lightbulb } from 'lucide-vue-next'

const props = withDefaults(defineProps<{
  text?: string;
  tip?: string;
  type?: 'question' | 'bulb'
}>(), {
  type: 'question'
})

const slots = useSlots()
const hasText = computed(() => !!props.text || !!slots.text)

const triggerEl = ref<HTMLElement | null>(null)
const tooltipEl = ref<HTMLElement | null>(null)

// State
const isVisible = ref(false)
const positionBelow = ref(false)
const alignLeft = ref(false)
const alignRight = ref(false)
const dynamicWidth = ref<string>('')

// Interaction Flags
const isInteracting = ref(false) // Tracks if mouse is actively inside
const recentPointerInteraction = ref(false) // Tracks if we just tapped/clicked

const tooltipStyles = computed(() => {
  if (!dynamicWidth.value) return {}
  return { width: dynamicWidth.value, maxWidth: dynamicWidth.value }
})

// --- Core Logic ---

function show() {
  if (isVisible.value) return
  isVisible.value = true
  nextTick().then(() => {
    requestAnimationFrame(() => updatePosition())
  })
}

function hide() {
  if (!isVisible.value) return
  // Small delay allows moving mouse from trigger -> tooltip bridge
  setTimeout(() => {
    if (!isInteracting.value) {
      isVisible.value = false
      // Cleanup cleanup
      setTimeout(() => {
        if (!isVisible.value) {
          alignLeft.value = false
          alignRight.value = false
          dynamicWidth.value = ''
        }
      }, 200)
    }
  }, 100)
}

// --- Event Handlers ---

// 1. Handle Hover (Desktop)
function handleTriggerEnter(e: PointerEvent) {
  // Ignore "hover" events triggered by touch devices emulation
  if (e.pointerType === 'touch') return
  isInteracting.value = true
  show()
}

function handleTriggerLeave(e: PointerEvent) {
  if (e.pointerType === 'touch') return
  isInteracting.value = false
  hide()
}

// 2. Handle Focus (Keyboard vs Tap Conflict)
function handleTriggerPointerDown() {
  // Set a flag saying "This focus event is actually a click/tap"
  recentPointerInteraction.value = true
  setTimeout(() => { recentPointerInteraction.value = false }, 500)
}

function handleFocusIn() {
  // CRITICAL FIX: If we just tapped/clicked, ignore focusin.
  // Let the click handler manage the toggle.
  // This prevents the "Double Click" bug on mobile.
  if (recentPointerInteraction.value) return

  show()
}

function handleFocusOut(e: FocusEvent) {
  if (isInteracting.value) return

  const next = e.relatedTarget as Node | null
  const insideTrigger = !!(triggerEl.value && next && triggerEl.value.contains(next))
  const insideTooltip = !!(tooltipEl.value && next && tooltipEl.value.contains(next))

  if (insideTrigger || insideTooltip) return

  isVisible.value = false
}

// 3. Handle Click (Mobile Tap)
function handleClick(e: MouseEvent) {
  // Stop propagation so document listener doesn't close it immediately
  e.stopPropagation()

  if (isVisible.value) {
    // If it's open, close it (Toggle behavior)
    isVisible.value = false
    isInteracting.value = false
  } else {
    show()
  }
}

// 4. Keep tooltip open when hovering the content itself
function handleTooltipEnter(e: PointerEvent) {
  if (e.pointerType === 'touch') return
  isInteracting.value = true
}

function handleTooltipLeave(e: PointerEvent) {
  if (e.pointerType === 'touch') return
  isInteracting.value = false
  hide()
}

// 5. Global "Click Outside" Listener
function onDocPointerDown(e: Event) {
  if (!isVisible.value) return
  const t = e.target as Node

  const clickedTrigger = triggerEl.value && triggerEl.value.contains(t)
  const clickedTooltip = tooltipEl.value && tooltipEl.value.contains(t)

  if (clickedTrigger || clickedTooltip) return

  isVisible.value = false
}

// --- Positioning Logic ---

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
  tooltipEl.value.style.width = ''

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
  const maxTooltipWidth = Math.min(350, availableWidth)

  tooltipEl.value.style.maxWidth = `${maxTooltipWidth}px`

  const naturalWidth = tooltipEl.value.getBoundingClientRect().width
  const half = naturalWidth / 2
  const leftEdgeCentered = triggerCenter - half
  const rightEdgeCentered = triggerCenter + half

  let finalWidth = naturalWidth
  let needsAlignment = false

  if (rightEdgeCentered > (vpW - viewportPadding)) {
    alignRight.value = true
    needsAlignment = true
  } else if (leftEdgeCentered < viewportPadding) {
    alignLeft.value = true
    needsAlignment = true
  }

  if (needsAlignment) {
    dynamicWidth.value = `${naturalWidth}px`
  }
}

function onKeydown(e: KeyboardEvent) {
  if (e.key === 'Escape' && isVisible.value) isVisible.value = false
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
  line-height: normal;
}

.tooltip-trigger {
  cursor: help;
  text-decoration: none;
  font-weight: 500;
  touch-action: manipulation;
  outline: none;
  display: inline-flex;
  align-items: center;
}

.tooltip-trigger:focus-visible {
  box-shadow: 0 0 0 2px var(--vp-c-brand-1);
  border-radius: 2px;
}

.tooltip-trigger.text-trigger {
  border-bottom: none;
  text-decoration: underline;
  text-decoration-style: dotted;
  text-decoration-thickness: 1px;
  text-underline-offset: 4px;
  text-decoration-color: var(--vp-c-text-2);
}

.tooltip-trigger.icon-trigger {
  border-bottom: none;
  text-decoration: none;
}

/* Icon Styles */
.tooltip-icon {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 22px;
  height: 22px;
  font-size: 14px;
  font-weight: bold;
  color: var(--vp-c-text-2);
  background-color: var(--vp-c-bg-soft);
  border: 1px solid var(--vp-c-divider);
  border-radius: 50%;
  cursor: help;
  line-height: 1;
  text-align: center;
  user-select: none;
  transition: all 0.2s ease;
  vertical-align: text-bottom;
  transform: translateY(1px);
}

.tooltip-icon.bulb-icon {
  border-color: transparent;
}

.tooltip-trigger:hover .tooltip-icon,
.tooltip-trigger[aria-expanded="true"] .tooltip-icon {
  border-color: var(--vp-c-brand-1);
  background-color: var(--vp-c-brand-soft);
  color: var(--vp-c-brand-1);
}

/* Popup Box */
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
  background-color: var(--vp-c-bg-elv);
  border: 1px solid var(--vp-c-divider);
  padding: 8px 12px;
  border-radius: 8px;
  box-shadow: var(--vp-shadow-3);
  z-index: 100;
  font-size: 14px;
  line-height: 1.5;
  color: var(--vp-c-text-1);
  white-space: normal;
  overflow-wrap: anywhere;
  hyphens: auto;
  opacity: 0;
  visibility: hidden;
  pointer-events: none;
  transition: opacity 0.2s ease, visibility 0.2s ease, transform 0.2s ease;
  transform-origin: bottom center;
}

.tooltip-box.show {
  opacity: 1;
  visibility: visible;
  pointer-events: auto;
}

/* Invisible Bridge */
.tooltip-box::before {
  content: '';
  position: absolute;
  bottom: -8px;
  left: 0;
  right: 0;
  height: 8px;
  background: transparent;
  pointer-events: auto;
}

.tooltip-box.position-below::before {
  bottom: auto;
  top: -8px;
}

.tooltip-box.position-below {
  bottom: auto;
  top: 100%;
  margin-bottom: 0;
  margin-top: 8px;
  transform-origin: top center;
}

.tooltip-box.align-left { left: 0; transform: translateX(0); }
.tooltip-box.align-right { left: auto; right: 0; transform: translateX(0); }

/* Content Styling */
.tooltip-box :deep(a) {
  color: var(--vp-c-brand-1);
  text-decoration: underline;
}

.tooltip-box :deep(code) {
  color: var(--vp-c-brand-1);
  background-color: var(--vp-c-brand-soft);
  padding: 2px 4px;
  border-radius: 4px;
  font-size: 0.9em;
}

@media (max-width: 768px) {
  .tooltip-box {
    font-size: 13px;
    padding: 8px;
    max-width: calc(100vw - 24px);
  }
}
</style>