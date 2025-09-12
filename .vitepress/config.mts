import { defineConfig } from 'vitepress'


// https://vitepress.dev/reference/site-config
export default defineConfig({
  title: "Iridium Docs",
  description: "Documentation for Iridium",
  lastUpdated: true,
  appearance: 'dark',
  themeConfig: {
    nav: [
      { text: 'Site', link: 'https://iridiumgo.dev' },
      { text: 'Demo', link: 'https://iridiumgo.dev' }
    ],
    search: {
      provider: 'local'
    },
    footer: {
      message: 'Released under the MIT License.',
      copyright: 'Copyright © 2025-present August Sosick'
    },
    sidebar: [
      {
        text: 'Getting Started',
        collapsed: true,
        items: [
          { text: 'Install', link: '/pages/getting-started/' },
        ],
      },
      {
        text: 'Resources',
        collapsed: true,
        items: [
          { text: 'Intro', link: '/pages/resources/' },
        ]
      },
      {
        text: 'Forms',
        collapsed: true,
        items: [
          { text: 'Intro', link: '/pages/forms/' },
        ]
      },
      {
        text: 'Tables',
        collapsed: true,
        items: [
          { text: 'Intro', link: '/pages/tables/' },
        ]
      },
      {
        text: 'Actions',
        collapsed: true,
        items: [
          { text: 'Intro', link: '/pages/actions/' },
        ]
      },
      {
        text: 'Widgets',
        collapsed: true,
        items: [
          { text: 'Intro', link: '/pages/widgets/' },
        ]
      },
      {
        text: 'Drivers',
        collapsed: true,
        items: [
          { text: 'Iridium', link: '/pages/drivers/' },
        ]
      },
      {
        text: 'Customization',
        collapsed: true,
        items: [
          { text: 'Intro', link: '/pages/customization/' },
        ]
      }
    ],

    editLink: {
      pattern: 'https://github.com/iridiumgo/iridium-specs/tree/main/:path'
    },
    socialLinks: [
      { icon: 'github', link: 'https://github.com/asosick' }
    ]
  },
  titleTemplate: 'Iridium Docs',
  head: [
    ['link', { rel: 'icon', href: '/icon.ico' }],
    ['link', { rel: 'canonical', href: 'https://docs.iridiumgo.dev/' }],
    ['meta', { name: 'keywords', content: 'golang, go, documentation, admin panel, htmx, templ, alpine.js, gorm, shadcn, developer tools, web framework' }],
    ['meta', { name: 'author', content: 'August Sosick' }],
    ['meta', { property: 'og:type', content: 'website' }],
    ['meta', { property: 'og:url', content: 'https://docs.iridiumgo.dev/' }],
    ['meta', { property: 'og:title', content: 'Iridium Docs' }],
    ['meta', { property: 'og:description', content: 'Documentation for Iridium' }],
    ['meta', { property: 'og:image', content: 'https://iridiumgo.dev/og-image.png' }],
    ['meta', { name: 'twitter:card', content: 'summary_large_image' }],
    ['meta', { name: 'twitter:url', content: 'https://docs.iridiumgo.dev/' }],
    ['meta', { name: 'twitter:title', content: 'Iridium Docs' }],
    ['meta', { name: 'twitter:description', content: 'Documentation for Iridium' }],
    ['meta', { name: 'twitter:image', content: 'https://iridiumgo.dev/og-image.png' }],
  ],
})
