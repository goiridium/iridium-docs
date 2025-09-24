<script setup lang="ts">
import { ref } from 'vue'

const show = ref(false)

function handleMouseEnter() {
  show.value = true
}

function handleMouseLeave() {
  show.value = false
}
</script>

<template>
  <span
    class="infobox-container"
    @mouseenter="handleMouseEnter"
    @mouseleave="handleMouseLeave"
  >
    <span class="infobox-trigger">
      <slot name="trigger"></slot>
    </span>

    <div
      v-if="show"
      class="infobox-content"
    >
      <slot name="content"></slot>
    </div>
  </span>
</template>

<style scoped>
.infobox-container {
  position: relative;
  display: inline-block;
}

.infobox-trigger {
  cursor: help;
  color: var(--vp-c-brand-1);
  border-bottom: 1px dotted var(--vp-c-brand-1);
  text-decoration: none;
  font-weight: 500;
}

.infobox-content {
  position: absolute;
  top: 100%;
  left: 50%;
  transform: translateX(-50%);
  background-color: var(--vp-c-bg-soft);
  border: 1px solid var(--vp-c-divider);
  padding: 16px;
  border-radius: 8px;
  width: max-content;
  max-width: 350px;
  box-shadow: var(--vp-shadow-3);
  z-index: 50;
  line-height: 1.7;
  font-size: 14px;
  white-space: normal;
}

/* Create an invisible bridge between trigger and content */
.infobox-content::before {
  content: '';
  position: absolute;
  top: -8px;
  left: 0;
  right: 0;
  height: 8px;
  background: transparent;
}

/* Styles for markdown content rendered inside the slot */
.infobox-content :deep(a) {
  color: var(--vp-c-brand-1);
  font-weight: 500;
}
.infobox-content :deep(p) {
  margin: 0;
}
.infobox-content :deep(p:not(:last-child)) {
  margin-bottom: 3px;
}
.infobox-content :deep(code) {
  color: var(--vp-c-brand-1);
  background-color: var(--vp-c-brand-soft);
  padding: 2px 6px;
  border-radius: 4px;
  font-size: 13px;
}
</style>