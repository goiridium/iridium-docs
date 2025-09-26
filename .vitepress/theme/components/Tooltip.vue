<template>
  <span 
    class="tooltip"
    @mouseenter="handleMouseEnter"
    @mouseleave="handleMouseLeave"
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
import { ref, nextTick, computed } from 'vue'

defineProps<{ text?: string; tip?: string }>()

const triggerEl = ref<HTMLElement | null>(null)
const tooltipEl = ref<HTMLElement | null>(null)
const isVisible = ref(false)
const positionBelow = ref(false)
const alignLeft = ref(false)
const alignRight = ref(false)
const dynamicWidth = ref<string>('')

const tooltipStyles = computed(() => {
  if (!dynamicWidth.value) return {}
  return {
    width: dynamicWidth.value,
    maxWidth: dynamicWidth.value
  }
})

async function handleMouseEnter() {
  isVisible.value = true
  await nextTick()
  
  requestAnimationFrame(() => {
    updatePosition()
  })
}

function handleMouseLeave() {
  isVisible.value = false
  alignLeft.value = false
  alignRight.value = false
  dynamicWidth.value = ''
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
  const viewportWidth = document.documentElement.clientWidth

  // Vertical Positioning
  const spaceAbove = triggerRect.top
  const spaceBelow = window.innerHeight - triggerRect.bottom
  const tooltipRect = tooltipEl.value.getBoundingClientRect()
  positionBelow.value = spaceAbove < tooltipRect.height + gap && spaceBelow > spaceAbove

  // Calculate available space for horizontal positioning
  const triggerCenter = triggerRect.left + triggerRect.width / 2
  const availableWidth = viewportWidth - (2 * viewportPadding)
  
  // Get natural tooltip width (up to max of 350px or available space)
  const maxNaturalWidth = Math.min(350, availableWidth)
  tooltipEl.value.style.width = 'max-content'
  tooltipEl.value.style.maxWidth = `${maxNaturalWidth}px`
  
  // Force reflow to get accurate measurements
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
}

.tooltip-box {
  position: absolute;
  bottom: 100%;
  left: 50%;
  transform: translateX(-50%);
  margin-bottom: 4px;
  
  /* Default max-width - will be overridden by dynamic styles when needed */
  max-width: min(calc(100vw - 32px), 350px);
  width: max-content;
  box-sizing: border-box;

  background-color: var(--vp-c-bg-soft);
  border: 1px solid var(--vp-c-divider);
  padding: 8px;
  border-radius: 8px;
  box-shadow: var(--vp-shadow-3);
  z-index: 99999;
  font-size: 14px;
  line-height: 1.4;
  word-wrap: break-word;
  overflow-wrap: break-word;
  hyphens: auto;
  
  opacity: 0;
  visibility: hidden;
  pointer-events: none;
  transition: opacity 0.2s, visibility 0.2s;
}

.tooltip-box.align-left {
  left: 0;
  transform: translateX(0);
}

.tooltip-box.align-right {
  left: auto;
  right: 0;
  transform: translateX(0);
}

.tooltip-box.position-below {
  bottom: auto;
  top: 100%;
  margin-bottom: 0;
  margin-top: 8px;
}

.tooltip-box.show {
  opacity: 1;
  visibility: visible;
  pointer-events: auto;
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
  color: var(--vp-c-brand-1);
  font-weight: 500;
}

.tooltip-box :deep(p) {
  margin: 0;
}

.tooltip-box :deep(p:not(:last-child)) {
  margin-bottom: 3px;
}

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
  color: var(--vp-c-text-1);
  background-color: var(--vp-c-bg-soft);
  border-radius: 50%;
  border: 1px solid var(--vp-c-divider);
  cursor: help;
  line-height: 1;
  text-align: center;
  user-select: none;
}

/* Mobile-specific improvements */
@media (max-width: 768px) {
  .tooltip-box {
    font-size: 13px;
    padding: 6px 8px;
    max-width: calc(100vw - 24px);
  }
  
  /* Ensure tooltips don't get too narrow on mobile */
  .tooltip-box.align-left,
  .tooltip-box.align-right {
    min-width: 200px;
  }
}
</style>