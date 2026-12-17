<script setup lang="ts">
import { withBase } from 'vitepress'
import GithubStars from './GithubStars.vue'
import {
  AppWindowMac, ArrowRight, ArrowUpRight, Bell, Bot, ChartColumn, EthernetPort, FlaskConical,
  Hammer, LayoutTemplate, Paintbrush, Send, ShieldCheck, Sheet, SquareTerminal, Wrench, Zap,
} from 'lucide-vue-next'

const paths = [
  {
    icon: Bot,
    title: 'With an agent',
    text: 'Give your coding agent the guide that ships with Iridium, and build with it.',
    link: '/v1/docs/getting-started/first_steps/agents',
  },
  {
    icon: SquareTerminal,
    title: 'With the CLI',
    text: 'Scaffold a panel and its resources, then fill in the parts that are yours.',
    link: '/v1/docs/getting-started/first_steps/cli',
  },
  {
    icon: Hammer,
    title: 'By hand',
    text: 'Write each file yourself and see how the pieces fit together.',
    link: '/v1/docs/getting-started/first_steps/manual',
  },
]

const groups = [
  {
    label: 'Build',
    items: [
      {
        icon: AppWindowMac, title: 'Panels', link: '/v1/docs/panels/',
        text: 'Give each group of users their own panel, navigation and pages.',
        subs: [['Resources', '/v1/docs/resources/'], ['Pages', '/v1/docs/pages/'], ['Dashboard', '/v1/docs/panels/dashboard']],
      },
      {
        icon: LayoutTemplate, title: 'Forms', link: '/v1/docs/forms/',
        text: 'Typed, validated forms that react as users fill them in.',
        subs: [['Fields', '/v1/docs/forms/components/fields/'], ['Layouts', '/v1/docs/forms/components/layouts/'], ['Validation', '/v1/docs/forms/validation']],
      },
      {
        icon: Sheet, title: 'Tables', link: '/v1/docs/tables/',
        text: 'Search, sorting, filters and row, bulk and header actions.',
        subs: [['Columns', '/v1/docs/tables/columns/'], ['Filters', '/v1/docs/tables/filters/'], ['Actions', '/v1/docs/tables/actions/']],
      },
      {
        icon: Zap, title: 'Actions', link: '/v1/docs/actions/',
        text: 'Run your code from buttons, menus and modals on any page.',
      },
      {
        icon: Bell, title: 'Notifications', link: '/v1/docs/notifications/',
        text: 'Send toasts from forms, actions and background jobs.',
      },
      {
        icon: ChartColumn, title: 'Widgets', link: '/v1/docs/widgets/',
        text: 'Show your data in stat cards, charts and tables.',
        subs: [['Stats', '/v1/docs/widgets/stats'], ['Charts', '/v1/docs/widgets/charts']],
      },
    ],
  },
  {
    label: 'Connect',
    items: [
      {
        icon: EthernetPort, title: 'Drivers', link: '/v1/docs/drivers/data/',
        text: 'Read and write records with GORM, a slice, or your own driver.',
        subs: [['GORM', '/v1/docs/drivers/data/gorm'], ['Slice', '/v1/docs/drivers/data/slice'], ['Custom', '/v1/docs/drivers/data/custom']],
      },
      {
        icon: ShieldCheck, title: 'Auth & Security', link: '/v1/docs/authentication/',
        text: 'Sign users in, and control what they can see and do.',
        subs: [['User auth', '/v1/docs/authentication/logins/user_auth'], ['Security', '/v1/docs/security']],
      },
    ],
  },
  {
    label: 'Customize',
    items: [
      {
        icon: Paintbrush, title: 'Customization', link: '/v1/docs/customization/',
        text: 'Themes, icons and translations to match your product.',
        subs: [['Themes', '/v1/docs/customization/themes'], ['Icons', '/v1/docs/customization/icons'], ['Translations', '/v1/docs/customization/translations']],
      },
      {
        icon: Wrench, title: 'Advanced', link: '/v1/docs/advanced/overriding/',
        text: 'Replace any view or resolver when the defaults don\'t fit.',
        subs: [['Attributes', '/v1/docs/advanced/attributes'], ['Running several apps', '/v1/docs/advanced/multiple_apps'], ['Overriding', '/v1/docs/advanced/overriding/']],
      },
    ],
  },
  {
    label: 'Ship',
    items: [
      {
        icon: FlaskConical, title: 'Testing', link: '/v1/docs/testing',
        text: 'Test pages and forms with httptest and go test. No browser needed.',
      },
      {
        icon: Send, title: 'Deployment', link: '/v1/docs/deployment/',
        text: 'Ship your admin panel as a single Go binary.',
        subs: [['WebAssembly', '/v1/docs/deployment/webassembly'], ['Mobile', '/v1/docs/deployment/mobile']],
      },
    ],
  },
]
</script>

<template>
  <div class="ir-home">
    <section class="ir-hero">
      <div class="ir-hero-text">
        <p class="ir-eyebrow">
          <span class="dot" />Documentation
          <span class="sep">/</span>
          <a :href="withBase('/v1/docs/getting-started/versions')">Alpha</a>
        </p>
        <h1>Admin panels<br>in plain Go.</h1>
        <p class="ir-lede">
          Forms, tables and pages rendered on the server with htmx and Alpine.js.
          Write Go, get a working admin panel. No front-end build to maintain.
        </p>
        <div class="ir-actions">
          <a class="ir-btn primary" :href="withBase('/v1/docs/getting-started/')">
            Get started <ArrowRight :size="16" />
          </a>
          <GithubStars hero />
          <a class="ir-btn" :href="withBase('/v1/docs/getting-started/concepts')">Core concepts</a>
          <a class="ir-btn" href="https://demo.goiridium.dev/admin/login" target="_blank" rel="noopener">
            Live demo <ArrowUpRight :size="15" />
          </a>
        </div>
      </div>
      <div class="ir-hero-code">
        <div class="ir-code-bar">
          <span /><span /><span />
          <em>resource.go</em>
        </div>
        <slot name="code" />
      </div>
    </section>

    <section class="ir-section">
      <h2 class="ir-label">Start here</h2>
      <div class="ir-paths">
        <a v-for="p in paths" :key="p.title" class="ir-path" :href="withBase(p.link)">
          <component :is="p.icon" class="ir-path-icon" :size="20" :stroke-width="1.75" />
          <span class="ir-path-title">{{ p.title }} <ArrowRight :size="15" class="arrow" /></span>
          <span class="ir-path-text">{{ p.text }}</span>
        </a>
      </div>
    </section>

    <section v-for="g in groups" :key="g.label" class="ir-section">
      <h2 class="ir-label">{{ g.label }}</h2>
      <div class="ir-topics">
        <div v-for="t in g.items" :key="t.title" class="ir-topic">
          <component :is="t.icon" class="ir-topic-icon" :size="18" :stroke-width="1.75" />
          <div class="ir-topic-body">
            <a class="ir-topic-title" :href="withBase(t.link)">{{ t.title }}</a>
            <p>{{ t.text }}</p>
            <div v-if="t.subs" class="ir-subs">
              <a v-for="[name, href] in t.subs" :key="name" :href="withBase(href)">{{ name }}</a>
            </div>
          </div>
        </div>
      </div>
    </section>

    <slot />
  </div>
</template>

<style scoped>
.ir-home {
  max-width: 1152px;
  margin: 0 auto;
  padding: 0 24px 32px;
}
@media (min-width: 640px) { .ir-home { padding: 0 48px 48px; } }
@media (min-width: 960px) { .ir-home { padding: 0 64px 64px; } }

/* ---------- hero ---------- */
.ir-hero {
  display: grid;
  grid-template-columns: minmax(0, 1fr);
  gap: 40px;
  padding: 56px 0 64px;
  border-bottom: 1px solid var(--ir-line);
}
@media (min-width: 960px) {
  .ir-hero { grid-template-columns: minmax(0, 1.1fr) minmax(0, 1fr); gap: 56px; align-items: center; padding: 88px 0 80px; }
}
.ir-eyebrow {
  display: flex;
  align-items: center;
  gap: 10px;
  margin: 0;
  font-family: var(--vp-font-family-mono);
  font-size: 12.5px;
  color: var(--ir-ink-3);
}
.ir-eyebrow .dot { width: 7px; height: 7px; border-radius: 50%; background: var(--ir-acc); }
.ir-eyebrow .sep { color: var(--ir-line-2); }
.ir-eyebrow a {
  padding: 1px 8px;
  border: 1px solid var(--ir-line-2);
  border-radius: 999px;
  color: var(--ir-warn);
  text-decoration: none;
}
.ir-eyebrow a:hover { border-color: var(--ir-warn); }
.ir-hero h1 {
  margin: 20px 0 20px;
  font-size: clamp(40px, 6vw, 60px);
  line-height: 1.02;
  font-weight: 700;
  letter-spacing: -0.035em;
  color: var(--ir-ink);
}
.ir-lede {
  max-width: 34em;
  margin: 0;
  font-size: 17px;
  line-height: 1.6;
  color: var(--ir-ink-2);
}
.ir-actions { display: flex; flex-wrap: wrap; gap: 10px; margin-top: 30px; }
.ir-btn {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  height: 40px;
  padding: 0 16px;
  border: 1px solid var(--ir-line-2);
  border-radius: 10px;
  background: var(--ir-bg-2);
  box-shadow: var(--ir-raise);
  font-size: 14px;
  font-weight: 600;
  color: var(--ir-ink);
  text-decoration: none;
  transition: border-color 0.2s, background 0.2s, color 0.2s;
}
.ir-btn:hover { border-color: var(--ir-acc); }
.ir-btn.primary { border-color: transparent; background: var(--ir-btn); color: var(--ir-btn-ink); box-shadow: none; }
.ir-btn.primary:hover { background: var(--ir-acc); color: var(--ir-acc-ink); }

.ir-hero-code {
  overflow: hidden;
  border: 1px solid var(--ir-ed-line-2);
  border-radius: var(--ir-r);
  background: var(--ir-ed-bg);
  box-shadow: 0 1px 2px rgba(20, 28, 40, 0.06), 0 12px 32px -12px rgba(20, 28, 40, 0.28);
}
.ir-code-bar {
  display: flex;
  align-items: center;
  gap: 6px;
  padding: 10px 14px;
  border-bottom: 1px solid var(--ir-ed-line);
}
.ir-code-bar span { width: 9px; height: 9px; border-radius: 50%; background: var(--ir-ed-line-2); }
.ir-code-bar em {
  margin-left: 8px;
  font-family: var(--vp-font-family-mono);
  font-size: 11.5px;
  font-style: normal;
  color: var(--ir-ed-mute);
}
.ir-hero-code :deep(div[class*='language-']) {
  margin: 0 !important;
  border: 0 !important;
  border-radius: 0 !important;
}
.ir-hero-code :deep(pre) { padding: 18px 0 !important; }
.ir-hero-code :deep(code) { font-size: 13px !important; line-height: 1.7 !important; }
@media (max-width: 480px) {
  .ir-hero-code :deep(code) { font-size: 11.5px !important; }
}
.ir-hero-code :deep(.lang),
.ir-hero-code :deep(.copy) { display: none; }

/* ---------- sections ---------- */
.ir-section {
  display: grid;
  grid-template-columns: minmax(0, 1fr);
  gap: 16px;
  padding: 40px 0;
  border-bottom: 1px solid var(--ir-line);
}
.ir-section:last-of-type { border-bottom: 0; }
@media (min-width: 960px) {
  .ir-section { grid-template-columns: 160px minmax(0, 1fr); gap: 32px; }
}
.ir-label {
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

/* start paths */
.ir-paths { display: grid; grid-template-columns: repeat(auto-fit, minmax(220px, 1fr)); gap: 12px; }
.ir-path {
  display: flex;
  flex-direction: column;
  gap: 6px;
  padding: 18px 20px 20px;
  border: 1px solid var(--ir-line-2);
  border-radius: var(--ir-r);
  background: var(--ir-bg-2);
  box-shadow: var(--ir-raise);
  text-decoration: none;
  transition: border-color 0.2s;
}
.ir-path:hover { border-color: var(--ir-acc); }
.ir-path-icon { margin-bottom: 8px; color: var(--ir-acc-text); }
.ir-path-title { display: flex; align-items: center; gap: 6px; font-size: 15.5px; font-weight: 650; color: var(--ir-ink); }
.ir-path-title .arrow { color: var(--ir-ink-3); transition: transform 0.2s var(--ir-ease), color 0.2s; }
.ir-path:hover .arrow { transform: translateX(3px); color: var(--ir-acc-text); }
.ir-path-text { font-size: 14px; line-height: 1.55; color: var(--ir-ink-2); }

/* topics */
.ir-topics { display: grid; grid-template-columns: repeat(auto-fill, minmax(280px, 1fr)); gap: 4px 28px; }
.ir-topic {
  position: relative;
  display: flex;
  gap: 14px;
  padding: 14px;
  margin: 0 -14px;
  border-radius: var(--ir-r);
  transition: background 0.2s;
}
.ir-topic:hover { background: var(--ir-bg-2); }
.ir-topic-icon {
  flex: none;
  box-sizing: content-box;
  padding: 7px;
  border: 1px solid var(--ir-line);
  border-radius: var(--ir-r-sm);
  background: var(--ir-bg-2);
  color: var(--ir-ink-2);
}
.ir-topic:hover .ir-topic-icon { color: var(--ir-acc-text); border-color: var(--ir-line-2); }
.ir-topic-body { min-width: 0; }
.ir-topic-title {
  font-size: 15px;
  font-weight: 650;
  color: var(--ir-ink);
  text-decoration: none;
}
/* the whole row opens the topic; the sub-links sit above it */
.ir-topic-title::after { content: ''; position: absolute; inset: 0; border-radius: var(--ir-r); }
.ir-topic-body p { margin: 2px 0 0; font-size: 14px; line-height: 1.55; color: var(--ir-ink-2); }
.ir-subs { position: relative; display: flex; flex-wrap: wrap; gap: 4px 14px; margin-top: 8px; }
.ir-subs a {
  font-size: 13px;
  font-weight: 500;
  color: var(--ir-acc-text);
  text-decoration: none;
}
.ir-subs a:hover { text-decoration: underline; text-underline-offset: 3px; }
</style>
