<template>
  <section class="ir-sponsors">
    <h2 class="ir-sponsors-label">Sponsors</h2>
    <div class="ir-sponsors-body">
      <p>
        Iridium is free and MIT licensed. Thank you to the organizations that support its development.
      </p>
      <div class="ir-sponsors-row">
        <a
          v-for="sponsor in sponsors"
          :key="sponsor.name"
          :href="sponsor.link"
          target="_blank"
          rel="noopener"
          class="ir-sponsor"
          :title="sponsor.name"
        >
          <img
            v-if="!failedLogos[sponsor.icon]"
            :src="`/sponsors/${sponsor.icon}.png`"
            :alt="`${sponsor.name} logo`"
            @error="onLogoError(sponsor.icon)"
          />
          <span>{{ sponsor.name }}</span>
        </a>
        <a
          href="https://github.com/sponsors/asosick"
          target="_blank"
          rel="noopener"
          class="ir-sponsor-cta"
        >
          <Heart :size="15" />
          Sponsor Iridium
        </a>
      </div>
    </div>
  </section>
</template>

<script setup>
import { ref } from 'vue'
import { Heart } from 'lucide-vue-next'

const sponsors = [
  {
    icon: 'bci',
    name: 'Broadcast Controls Inc.',
    link: 'http://www.broadcastcontrols.com/'
  }
  // Add more sponsors here
]

const failedLogos = ref({})

function onLogoError(icon) {
  failedLogos.value = { ...failedLogos.value, [icon]: true }
}
</script>

<style scoped>
.ir-sponsors {
  display: grid;
  grid-template-columns: minmax(0, 1fr);
  gap: 16px;
  padding: 40px 0 8px;
  border-top: 1px solid var(--ir-line);
}
@media (min-width: 960px) {
  .ir-sponsors { grid-template-columns: 160px minmax(0, 1fr); gap: 32px; }
}
.ir-sponsors-label {
  margin: 0;
  padding: 0;
  border: 0;
  font-family: var(--vp-font-family-mono);
  font-size: 12.5px;
  font-weight: 500;
  letter-spacing: 0.02em;
  line-height: 1.6;
  color: var(--ir-ink-3);
  text-transform: uppercase;
}
.ir-sponsors-body p {
  margin: 0 0 16px;
  font-size: 14px;
  line-height: 1.55;
  color: var(--ir-ink-2);
}
.ir-sponsors-row { display: flex; flex-wrap: wrap; align-items: center; gap: 12px; }
.ir-sponsor {
  display: inline-flex;
  align-items: center;
  gap: 12px;
  height: 56px;
  padding: 0 18px 0 12px;
  border: 1px solid var(--ir-line-2);
  border-radius: var(--ir-r);
  background: var(--ir-bg-2);
  box-shadow: var(--ir-raise);
  font-size: 14px;
  font-weight: 600;
  color: var(--ir-ink);
  text-decoration: none;
  transition: border-color 0.2s;
}
.ir-sponsor:hover { border-color: var(--ir-acc); }
.ir-sponsor img {
  height: 36px;
  width: auto;
  padding: 3px 6px;
  border-radius: 6px;
  background: #fff;
}
.ir-sponsor-cta {
  display: inline-flex;
  align-items: center;
  gap: 7px;
  height: 40px;
  padding: 0 14px;
  border: 1px dashed var(--ir-line-2);
  border-radius: 10px;
  font-size: 13.5px;
  font-weight: 600;
  color: var(--ir-ink-2);
  text-decoration: none;
  transition: border-color 0.2s, color 0.2s;
}
.ir-sponsor-cta:hover { border-color: var(--ir-acc); color: var(--ir-acc-text); }
</style>
