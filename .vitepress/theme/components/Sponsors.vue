<template>
  <section class="sponsors-section">
    <div class="sponsors-card">
      <!-- Decorative background elements -->
      <div class="bg-decoration decoration-top-right"></div>
      <div class="bg-decoration decoration-bottom-left"></div>

      <!-- Header -->
      <div class="sponsors-header">
<!--        <div class="badge-container">-->
<!--          <span class="top-tier-badge">TOP TIER</span>-->
<!--        </div>-->
        <h2 class="sponsors-title">Our Sponsors</h2>
        <p class="sponsors-description">
          These amazing organizations make Iridium possible. We would not be where we are today without their continued support.
        </p>
      </div>

      <!-- Sponsors Grid -->
      <div class="sponsors-grid">
        <a
            v-for="sponsor in sponsors"
            :key="sponsor.name"
            :href="sponsor.link"
            target="_blank"
            rel="noopener"
            class="sponsor-card"
        >
          <div class="sponsor-content">
            <div class="sponsor-logo-container">
              <div class="logo-glow"></div>
              <img
                  v-if="!failedLogos[sponsor.icon]"
                  :src="`/sponsors/${sponsor.icon}.png`"
                  :alt="`${sponsor.name} logo`"
                  class="sponsor-logo"
                  @error="onLogoError(sponsor.icon)"
              />
              <svg
                  v-else
                  class="sponsor-icon-fallback"
                  fill="none"
                  stroke="currentColor"
                  viewBox="0 0 24 24"
              >
                <path
                    stroke-linecap="round"
                    stroke-linejoin="round"
                    stroke-width="2"
                    d="M9.663 17h4.673M12 3v1m6.364 1.636l-.707.707M21 12h-1M4 12H3m3.343-5.657l-.707-.707m2.828 9.9a5 5 0 117.072 0l-.548.547A3.374 3.374 0 0014 18.469V19a2 2 0 11-4 0v-.531c0-.895-.356-1.754-.988-2.386l-.548-.547z"
                />
              </svg>
            </div>

            <div class="sponsor-info">
              <div class="sponsor-name">{{ sponsor.name }}</div>
              <div class="sponsor-link-text">
                <span>Visit website</span>
                <svg class="arrow-icon" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                  <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 5l7 7-7 7" />
                </svg>
              </div>
            </div>
          </div>
        </a>
      </div>

      <!-- CTA Button -->
      <div class="sponsors-footer">
        <a
            href="https://github.com/sponsors/iridiumgo"
            target="_blank"
            rel="noopener"
            class="sponsor-button"
        >
          <svg class="heart-icon" fill="currentColor" viewBox="0 0 24 24">
            <path d="M12 21.35l-1.45-1.32C5.4 15.36 2 12.28 2 8.5 2 5.42 4.42 3 7.5 3c1.74 0 3.41.81 4.5 2.09C13.09 3.81 14.76 3 16.5 3 19.58 3 22 5.42 22 8.5c0 3.78-3.4 6.86-8.55 11.54L12 21.35z" />
          </svg>
          <span>Sponsor Iridium</span>
          <svg class="arrow-right-icon" fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M13 7l5 5m0 0l-5 5m5-5H6" />
          </svg>
        </a>
      </div>
    </div>
  </section>
</template>

<script setup>
import { ref } from 'vue'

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
.sponsors-section {
  max-width: 1024px;
  margin: 4rem auto;
  padding: 0 1.5rem;
}

.sponsors-card {
  position: relative;
  background: var(--vp-c-bg-soft);
  border: 2px solid var(--vp-c-divider);
  border-radius: 16px;
  padding: 1rem 1rem;
  overflow: hidden;
  box-shadow: 0 4px 6px -1px rgba(0, 0, 0, 0.1), 0 2px 4px -1px rgba(0, 0, 0, 0.06);
}

/* Decorative Elements */
.bg-decoration {
  position: absolute;
  width: 128px;
  height: 128px;
  background: var(--vp-c-brand-1);
  opacity: 0.1;
  filter: blur(48px);
  pointer-events: none;
}

.decoration-top-right {
  top: 0;
  right: 0;
  border-bottom-left-radius: 100%;
}

.decoration-bottom-left {
  bottom: 0;
  left: 0;
  border-top-right-radius: 100%;
}

/* Header */
.sponsors-header {
  position: relative;
  text-align: center;
}
h2 {
  margin: 0px;
}

.badge-container {
  display: flex;
  justify-content: center;
  margin-bottom: 0.75rem;
}

.top-tier-badge {
  display: inline-block;
  padding: 0.125rem 0.5rem;
  font-size: 0.75rem;
  font-weight: 600;
  color: var(--vp-c-brand-1);
  background: var(--vp-c-bg);

  opacity: 0.8;
}

.sponsors-title {
  font-size: 2rem;
  font-weight: 700;
  margin-bottom: 0.75rem;
  background: linear-gradient(to right, #D247BF, var(--vp-c-brand-1));
  -webkit-background-clip: text;
  -webkit-text-fill-color: transparent;
  background-clip: text;
}

.sponsors-description {
  color: var(--vp-c-text-2);
  font-size: 0.875rem;
  line-height: 1.6;
  max-width: 42rem;
  margin: 0 auto;
}

/* Sponsors Grid */
.sponsors-grid {
  position: relative;
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(200px, 1fr));
  gap: 1rem;
  margin: 1rem 0;
}

.sponsor-card {
  position: relative;
  display: block;
  padding: 1.5rem;
  background: var(--vp-c-bg);
  border: 2px solid var(--vp-c-divider);
  border-radius: 12px;
  text-decoration: none;
  transition: all 0.3s cubic-bezier(0.4, 0, 0.2, 1);
  aspect-ratio: 1 / 1;
  max-width: 280px;
}

.sponsor-card:hover {
  border-color: var(--vp-c-brand-1);
  transform: translateY(-4px);
  box-shadow: 0 10px 20px -5px rgba(0, 0, 0, 0.1), 0 0 0 1px var(--vp-c-brand-1);
}

.sponsor-content {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 1rem;
  text-align: center;
  height: 100%;
}

.sponsor-logo-container {
  position: relative;
  width: 96px;
  height: 64px;
  display: flex;
  align-items: center;
  justify-content: center;
}

.logo-glow {
  position: absolute;
  inset: 0;
  background: var(--vp-c-brand-1);
  opacity: 0;
  border-radius: 8px;
  filter: blur(24px);
  transition: opacity 0.3s;
}

.sponsor-card:hover .logo-glow {
  opacity: 0.2;
}

.sponsor-logo {
  position: relative;
  max-height: 56px;
  max-width: 100%;
  object-fit: contain;
  transition: transform 0.3s;
}

.sponsor-card:hover .sponsor-logo {
  transform: scale(1.1);
}

.sponsor-icon-fallback {
  position: relative;
  width: 2.5rem;
  height: 2.5rem;
  color: var(--vp-c-brand-1);
  transition: transform 0.3s;
}

.sponsor-card:hover .sponsor-icon-fallback {
  transform: scale(1.1);
}

.sponsor-info {
  display: flex;
  flex-direction: column;
  gap: 0.25rem;
}

.sponsor-name {
  font-weight: 600;
  font-size: 1rem;
  color: var(--vp-c-text-1);
  transition: color 0.3s;
}

.sponsor-card:hover .sponsor-name {
  color: var(--vp-c-brand-1);
}

.sponsor-link-text {
  display: flex;
  align-items: center;
  gap: 0.25rem;
  justify-content: center;
  font-size: 0.75rem;
  color: var(--vp-c-text-2);
}

.arrow-icon {
  width: 0.75rem;
  height: 0.75rem;
  transition: transform 0.3s;
}

.sponsor-card:hover .arrow-icon {
  transform: translateX(2px);
}

/* Footer / CTA */
.sponsors-footer {
  position: relative;
  display: flex;
  justify-content: center;
  padding-top: 2rem;
}

.sponsor-button {
  display: inline-flex;
  align-items: center;
  gap: 0.5rem;
  min-width: 240px;
  padding: 0.75rem 1.5rem;
  background: var(--vp-c-brand-1);
  color: white;
  border: none;
  border-radius: 8px;
  font-size: 0.875rem;
  font-weight: 600;
  text-decoration: none;
  justify-content: center;
}

.sponsor-button:hover {
  color: white;
}


.heart-icon,
.arrow-right-icon {
  width: 1rem;
  height: 1rem;
}

.sponsor-button:hover .heart-icon {
  transform: scale(1.1);
}

.sponsor-button:hover .arrow-right-icon {
  transform: translateX(4px);
}

/* Responsive */
@media (max-width: 768px) {
  .sponsors-card {
    padding: 2rem 1.5rem;
  }

  .sponsors-title {
    font-size: 1.5rem;
  }

  .sponsors-grid {
    grid-template-columns: 1fr;
  }

  .sponsor-button {
    min-width: 100%;
  }
}

@media (max-width: 640px) {
  .sponsors-section {
    margin: 2rem auto;
    padding: 0 1rem;
  }

  .sponsors-card {
    padding: 1.5rem 1rem;
  }
}
</style>