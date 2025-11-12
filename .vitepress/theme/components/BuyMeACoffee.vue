<template>
  <div ref="bmcContainer"></div>
</template>

<script setup>
import { onMounted, ref } from 'vue'

const bmcContainer = ref(null)

onMounted(() => {
  const script = document.createElement('script')
  script.setAttribute('type', 'text/javascript')
  script.setAttribute('src', 'https://cdnjs.buymeacoffee.com/1.0.0/button.prod.min.js')
  script.setAttribute('data-name', 'bmc-button')
  script.setAttribute('data-slug', 'asosick')
  script.setAttribute('data-color', '#d58400')
  script.setAttribute('data-emoji', '')
  script.setAttribute('data-font', 'Arial')
  script.setAttribute('data-text', 'Buy me a coffee')
  script.setAttribute('data-outline-color', '#000000')
  script.setAttribute('data-font-color', '#000000')
  script.setAttribute('data-coffee-color', '#FFDD00')

  bmcContainer.value.appendChild(script)
})
</script>
