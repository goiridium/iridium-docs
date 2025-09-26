<template>
  <span 
    class="tooltip"
    @mouseenter="handleMouseEnter"
    @mouseleave="handleMouseLeave"
    @touchstart="handleTouchStart"
    @touchend="handleTouchEnd"
  >
    <span 
      class="tooltip-trigger"
      :class="{ 'text-trigger': !!text || $slots.text, 'icon-trigger': !text && !$slots.text }"
      ref="triggerEl"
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
      :class="{ 
        show: isVisible, 
        'position-below': positionBelow,
        'align-left': alignLeft,
        'align-right': alignRight
      }"
      :style="tooltipStyles"
    >
      <slot name="tip" v-if="$slots.tip"></slot>
      <div v-else v-html="tip"></div>
    </div>
  </span>
</template>

<script setup lang="ts">
import { ref, nextTick, computed, onMounted } from 'vue'

defineProps<{ text?: string; tip?: string }>()

const triggerEl = ref<HTMLElement | null>(null)
const tooltipEl = ref<HTMLElement | null>(null)
const isVisible = ref(false)
const positionBelow = ref(false)
const alignLeft = ref(false)
const alignRight = ref(false)
const dynamicWidth = ref<string>('')
const touchTimeout = ref<ReturnType<typeof setTimeout> | null>(null)
const isMobileSafari = ref(false)

// Detect mobile Safari
onMounted(() => {
  const ua = navigator.userAgent
  isMobileSafari.value = /iPad|iPhone|iPod/.test(ua) && /Safari/.test(ua) && !/CriOS/.test(ua) && !/FxiOS/.test(ua)
})

const tooltipStyles = computed(() => {
  if (!dynamicWidth.value) return {}
  return {
    width: dynamicWidth.value,
    maxWidth: dynamicWidth.value
  }
})

async function handleMouseEnter() {
  // Clear any pending touch timeout
  if (touchTimeout.value) {
    clearTimeout(touchTimeout.value)
    touchTimeout.value = null
  }
  
  isVisible.value = true
  await nextTick()
  
  // Use setTimeout instead of requestAnimationFrame for better Safari compatibility
  setTimeout(() => {
    updatePosition()
  }, 10)
}

function handleMouseLeave() {
  // Don't hide immediately on mobile Safari to allow for touch interactions
  if (isMobileSafari.value) {
    touchTimeout.value = setTimeout(() => {
      hideTooltip()
    }, 100)
  } else {
    hideTooltip()
  }
}

function handleTouchStart() {
  // Clear any pending hide timeout
  if (touchTimeout.value) {
    clearTimeout(touchTimeout.value)
    touchTimeout.value = null
  }
  
  if (!isVisible.value) {
    handleMouseEnter()
  }
}

function handleTouchEnd() {
  // Hide tooltip after a delay on touch end
  touchTimeout.value = setTimeout(() => {
    hideTooltip()
  }, 2000) // Show for 2 seconds on touch
}

function hideTooltip() {
  isVisible.value = false
  alignLeft.value = false
  alignRight.value = false
  dynamicWidth.value = ''
  
  if (touchTimeout.value) {
    clearTimeout(touchTimeout.value)
    touchTimeout.value = null
  }
}

function updatePosition() {
  if (!triggerEl.value || !tooltipEl.value) return

  // Reset positioning
  alignLeft.value = false
  alignRight.value = false
  dynamicWidth.value = ''

  const triggerRect = triggerEl.value.getBoundingClientRect()
  const gap = 8
  const viewportPadding = 16
  
  // Use more reliable viewport width calculation for mobile Safari
  const viewportWidth = Math.max(
    document.documentElement.clientWidth || 0,
    window.innerWidth || 0
  )
  
  const viewportHeight = Math.max(
    document.documentElement.clientHeight || 0,
    window.innerHeight || 0
  )

  // Vertical Positioning
  const spaceAbove = triggerRect.top
  const spaceBelow = viewportHeight - triggerRect.bottom
  const tooltipRect = tooltipEl.value.getBoundingClientRect()
  positionBelow.value = spaceAbove < tooltipRect.height + gap && spaceBelow > spaceAbove

  // Calculate available space for horizontal positioning
  const triggerCenter = triggerRect.left + triggerRect.width / 2
  const availableWidth = viewportWidth - (2 * viewportPadding)
  
  // Get natural tooltip width (up to max of 350px or available space)
  const maxNaturalWidth = Math.min(350, availableWidth)
  
  // Force a reflow by setting styles directly
  if (tooltipEl.value.style) {
    tooltipEl.value.style.width = 'max-content'
    tooltipEl.value.style.maxWidth = `${maxNaturalWidth}px`
  }
  
  // Force reflow to get accurate measurements
  tooltipEl.value.offsetHeight // Force reflow
  const naturalRect = tooltipEl.value.getBoundingClientRect()
  const naturalWidth = naturalRect.width
  const tooltipHalfWidth = naturalWidth / 2

  // Determine alignment and calculate constrained width
  let finalWidth = naturalWidth
  let needsAlignment = false

  // Check if tooltip would overflow when centered
  const leftEdgeWhenCentered = triggerCenter - tooltipHalfWidth
  const rightEdgeWhenCentered = triggerCenter + tooltipHalfWidth

  if (rightEdgeWhenCentered > viewportWidth - viewportPadding) {
    // Would overflow right - align right
    alignRight.value = true
    needsAlignment = true
    
    // Calculate available space from trigger's right edge to viewport edge
    const availableFromRight = viewportWidth - triggerRect.right - viewportPadding
    const availableFromTriggerStart = triggerRect.width + availableFromRight
    
    if (finalWidth > availableFromTriggerStart) {
      finalWidth = Math.max(availableFromTriggerStart, 200) // minimum 200px
    }
  } else if (leftEdgeWhenCentered < viewportPadding) {
    // Would overflow left - align left  
    alignLeft.value = true
    needsAlignment = true
    
    // Calculate available space from trigger's left edge to viewport edge
    const availableFromLeft = viewportWidth - triggerRect.left - viewportPadding
    
    if (finalWidth > availableFromLeft) {
      finalWidth = Math.max(availableFromLeft, 200) // minimum 200px
    }
  }

  // Apply the calculated width if needed
  if (needsAlignment || finalWidth !== naturalWidth) {
    dynamicWidth.value = `${finalWidth}px`
  }
}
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
  /* Add touch-action for better mobile Safari support */
  touch-action: manipulation;
}

.tooltip-box {
  position: absolute;
  bottom: 100%;
  left: 50%;
  transform: translateX(-50%);
  margin-bottom: 4px;
  
  /* Use fixed max-width instead of CSS variables for Safari compatibility */
  max-width: min(calc(100vw - 32px), 350px);
  width: max-content;
  box-sizing: border-box;

  /* Use fallback colors for better Safari support */
  background-color: var(--vp-c-bg-soft, #f6f6f7);
  border: 1px solid var(--vp-c-divider, #e2e2e3);
  padding: 8px;
  border-radius: 8px;
  /* Simplified shadow for better Safari performance */
  box-shadow: 0 4px 12px rgba(0, 0, 0, 0.15);
  z-index: 99999;
  font-size: 14px;
  line-height: 1.4;
  word-wrap: break-word;
  overflow-wrap: break-word;
  hyphens: auto;
  
  opacity: 0;
  visibility: hidden;
  pointer-events: none;
  /* Use transform instead of just opacity for better Safari performance */
  transform: translateX(-50%) translateY(-4px) scale(0.95);
  transition: opacity 0.2s ease, visibility 0.2s ease, transform 0.2s ease;
}

.tooltip-box.align-left {
  left: 0;
  transform: translateX(0) translateY(-4px) scale(0.95);
}

.tooltip-box.align-right {
  left: auto;
  right: 0;
  transform: translateX(0) translateY(-4px) scale(0.95);
}

.tooltip-box.position-below {
  bottom: auto;
  top: 100%;
  margin-bottom: 0;
  margin-top: 8px;
  transform: translateX(-50%) translateY(4px) scale(0.95);
}

.tooltip-box.position-below.align-left {
  transform: translateX(0) translateY(4px) scale(0.95);
}

.tooltip-box.position-below.align-right {
  transform: translateX(0) translateY(4px) scale(0.95);
}

.tooltip-box.show {
  opacity: 1;
  visibility: visible;
  pointer-events: auto;
  transform: translateX(-50%) translateY(0) scale(1);
}

.tooltip-box.show.align-left {
  transform: translateX(0) translateY(0) scale(1);
}

.tooltip-box.show.align-right {
  transform: translateX(0) translateY(0) scale(1);
}

.tooltip-box.show.position-below {
  transform: translateX(-50%) translateY(0) scale(1);
}

.tooltip-box.show.position-below.align-left {
  transform: translateX(0) translateY(0) scale(1);
}

.tooltip-box.show.position-below.align-right {
  transform: translateX(0) translateY(0) scale(1);
}

.tooltip-box::before {
  content: '';
  position: absolute;
  bottom: -8px;
  left: 0; 
  right: 0; 
  height: 8px;
  background: transparent;
}

.tooltip-box.position-below::before {
  bottom: auto;
  top: -8px;
}

.tooltip-box :deep(a) {
  color: var(--vp-c-brand-1, #3c82f6);
  font-weight: 500;
}

.tooltip-box :deep(p) {
  margin: 0;
}

.tooltip-box :deep(p:not(:last-child)) {
  margin-bottom: 3px;
}

.tooltip-box :deep(code) {
  color: var(--vp-c-brand-1, #3c82f6);
  background-color: var(--vp-c-brand-soft, rgba(60, 130, 246, 0.1));
  padding: 2px 6px;
  border-radius: 4px;
  font-size: 13px;
}

.tooltip-trigger.text-trigger {
  cursor: help;
  font-weight: 500;
  border-bottom: 1px dotted;
}

.tooltip-trigger.icon-trigger {
  border-bottom: none;
}

.tooltip-icon {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 18px;
  height: 18px;
  font-size: 12px;
  font-weight: bold;
  color: var(--vp-c-text-1, #2c3e50);
  background-color: var(--vp-c-bg-soft, #f6f6f7);
  border-radius: 50%;
  border: 1px solid var(--vp-c-divider, #e2e2e3);
  cursor: help;
  line-height: 1;
  text-align: center;
  user-select: none;
  /* Add touch-action for better mobile Safari support */
  touch-action: manipulation;
}

/* Mobile-specific improvements */
@media (max-width: 768px) {
  .tooltip-box {
    font-size: 13px;
    padding: 6px 8px;
    /* Use more conservative max-width for mobile Safari */
    max-width: calc(100vw - 24px);
  }
  
  /* Ensure tooltips don't get too narrow on mobile */
  .tooltip-box.align-left,
  .tooltip-box.align-right {
    min-width: 200px;
  }
  
  /* Larger touch targets for mobile */
  .tooltip-trigger {
    min-height: 44px;
    display: inline-flex;
    align-items: center;
  }
  
  .tooltip-icon {
    width: 24px;
    height: 24px;
    font-size: 14px;
  }
}

/* Dark mode support with fallbacks */
@media (prefers-color-scheme: dark) {
  .tooltip-box {
    background-color: var(--vp-c-bg-soft, #1e1e20);
    border-color: var(--vp-c-divider, #2e2e32);
    color: var(--vp-c-text-1, #ffffff);
  }
  
  .tooltip-icon {
    background-color: var(--vp-c-bg-soft, #1e1e20);
    border-color: var(--vp-c-divider, #2e2e32);
    color: var(--vp-c-text-1, #ffffff);
  }
}</style>