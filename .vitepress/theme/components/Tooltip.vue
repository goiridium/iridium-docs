<template>
  <span class="tooltip">
    <span class="tooltip-trigger">{{ text }}</span>
    <span class="tooltip-box">{{ tip }}</span>
  </span>
</template>

<script setup lang="ts">
defineProps<{ text: string; tip: string }>()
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
}
.tooltip-box {
  position: absolute;
  bottom: 125%;
  left: 50%;
  transform: translateX(-50%);
  background-color: var(--vp-c-bg-soft);
  color: var(--vp-c-text-1);
  border: 1px solid var(--vp-c-divider);
  padding: 4px 8px;
  border-radius: 6px;
  font-size: 0.875rem;
  white-space: nowrap;
  box-shadow: var(--vp-shadow-2);
  z-index: 10;
  /* Hide by default, show on hover */
  opacity: 0;
  visibility: hidden;
  transition: opacity 0.2s, visibility 0.2s;
}
.tooltip:hover .tooltip-box {
  opacity: 1;
  visibility: visible;
}
</style>