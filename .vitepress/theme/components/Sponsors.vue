<template>
  <div class="sponsors-section">
    <div class="sponsors-header">
      <h2 class="sponsors-title">Platinum Sponsors</h2>
      <p class="sponsors-description">
        Thank you to our sponsors who make Iridium possible.
      </p>
    </div>

    <div class="sponsors-logos">
      <a
          v-for="sponsor in sponsors"
          :key="sponsor.name"
          :href="sponsor.link"
          target="_blank"
          rel="noopener"
          class="sponsor-link"
          :title="sponsor.name"
      >
        <img :src="sponsor.logo" :alt="sponsor.name" class="sponsor-logo" />
      </a>
    </div>
  </div>
</template>

<script setup>
const sponsors = [
  {
    name: 'Broadcast Controls Inc.',
    logo: '/sponsors/bci.png',
    link: 'http://www.broadcastcontrols.com/'
  }
  // Add more sponsors here
]
</script>

<style scoped>
.sponsors-section {
  max-width: 1152px;
  margin: 0 auto;
}

.sponsors-header {
  margin-bottom: 1rem;
}

.sponsors-title {
  font-size: 1.75rem;
  font-weight: 700;
  margin-bottom: 0.25rem;
  color: var(--vp-c-text-1);
}

.sponsors-description {
  color: var(--vp-c-text-2);
  font-size: 0.875rem;
}

.sponsors-logos {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 1.5rem;
  margin: 1.5rem 0;
}

.sponsor-link {
  display: inline-block;
  transition: all 0.3s ease;
  opacity: 0.8;
}

.sponsor-link:hover {
  opacity: 1;
  transform: translateY(-4px);
}

.sponsor-logo {
  height: 100px;
  width: auto;
  max-width: 180px;
  object-fit: contain;
}

.sponsor-cta {
  margin-top: 1.5rem;
}

.sponsor-button {
  display: inline-flex;
  align-items: center;
  gap: 0.5rem;
  padding: 0.5rem 1rem;
  background: var(--vp-c-brand-1);
  color: var(--vp-button-brand-text);
  border: none;
  border-radius: 6px;
  font-size: 0.875rem;
  font-weight: 600;
  text-decoration: none;
  transition: all 0.3s ease;
  cursor: pointer;
}

.sponsor-button:hover {
  background: var(--vp-c-brand-2);
  transform: translateY(-2px);
  box-shadow: 0 4px 12px rgba(0, 0, 0, 0.15);
}

.heart-icon {
  transition: transform 0.3s ease;
}

.sponsor-button:hover .heart-icon {
  transform: scale(1.2);
}

@media (max-width: 768px) {
  .sponsors-section {
    padding: 2rem 1rem;
  }

  .sponsors-title {
    font-size: 1.5rem;
  }

  .sponsors-logos {
    gap: 1rem;
  }

  .sponsor-logo {
    height: 100px;
    max-width: 150px;
  }
}
</style>