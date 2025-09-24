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
      :class="{ show: isVisible, 'position-below': positionBelow }"
    >
      <slot name="tip" v-if="$slots.tip"></slot>
      <div v-else v-html="tip"></div>
    </div>
  </span>
</template>
<script setup lang="ts">
import { ref, nextTick } from 'vue'

defineProps<{ text?: string; tip?: string }>()

const triggerEl = ref<HTMLElement | null>(null)
const tooltipEl = ref<HTMLElement | null>(null)
const isVisible = ref(false)
const positionBelow = ref(false)

async function handleMouseEnter() {
  isVisible.value = true
  await nextTick()
  updatePosition()
}

function handleMouseLeave() {
  isVisible.value = false
}

function updatePosition() {
  if (!triggerEl.value || !tooltipEl.value) return

  const triggerRect = triggerEl.value.getBoundingClientRect()
  const tooltipRect = tooltipEl.value.getBoundingClientRect()
  const gap = 8

  // Check if there's enough space above the trigger
  const spaceAbove = triggerRect.top
  const spaceBelow = window.innerHeight - triggerRect.bottom
  const tooltipHeight = tooltipRect.height

  // Position above by default, below if not enough space
  positionBelow.value = spaceAbove < tooltipHeight + gap && spaceBelow > spaceAbove
}
</script>

<style scoped>
.tooltip {
  position: relative;
  display: inline-block;
}

.tooltip-trigger {
  cursor: help;
  border-bottom: 1px dotted ;
  text-decoration: none;
  font-weight: 500;
}

.tooltip-box {
  position: absolute;
  bottom: 100%;
  left: 50%;
  transform: translateX(-50%);
  margin-bottom: 4px;
  background-color: var(--vp-c-bg-soft);
  border: 1px solid var(--vp-c-divider);
  padding: 8px;
  border-radius: 8px;
  width: max-content;
  max-width: 350px;
  box-shadow: var(--vp-shadow-3);
  z-index: 99999;
  font-size: 14px;
  line-height: 1.4;
  white-space: normal;
  word-wrap: break-word;
  overflow-wrap: break-word;
  
  /* Hide by default, show on hover */
  opacity: 0;
  visibility: hidden;
  pointer-events: none;
  transition: opacity 0.2s, visibility 0.2s;
}

/* Position below when needed */
.tooltip-box.position-below {
  bottom: auto;
  top: 100%;
  margin-bottom: 0;
  margin-top: 8px;
}

/* Create an invisible bridge between trigger and content */
.tooltip-box::before {
  content: '';
  position: absolute;
  bottom: -8px;
  left: -60px;
  right: -60px;
  height: 8px;
  background: transparent;
}
.tooltip-box.position-below::before {
  bottom: auto;
  top: -8px;
}

.tooltip-box.show {
  opacity: 1;
  visibility: visible;
  pointer-events: auto;
}

/* Handle viewport edge collision for horizontal positioning */
.tooltip-box {
  /* Prevent tooltip from going off-screen horizontally */
  left: max(8px, min(50%, calc(100vw - 350px - 8px)));
  transform: translateX(0);
}

/* Center align when there's enough space */
@media (min-width: 768px) {
  .tooltip-box {
    left: 50%;
    transform: translateX(-50%);
  }
}

/* Styles for HTML content rendered inside the tooltip */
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

/* Icon triggers should not have underline */
.tooltip-trigger.icon-trigger {
  border-bottom: none;
}

/* Circular ? icon */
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
</style>