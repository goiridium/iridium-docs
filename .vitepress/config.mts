import { defineConfig } from 'vitepress'


// https://vitepress.dev/reference/site-config
export default defineConfig({
  title: "Iridium Docs",
  description: "Documentation for Iridium",
  lastUpdated: true,
  appearance: 'dark',
  themeConfig: {
    siteTitle: 'Iridium Docs',
    logo: '/anvil.svg',
    nav: [
      { text: 'Site', link: 'https://iridiumgo.dev' },
      { text: 'Demo', link: 'https://iridiumgo.dev' },
      {
        text: 'Version',
        items: [
          { text: 'V1', link: '/', activeMatch: '/v1' },
        ]
      }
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
          { text: 'Install', link: '/v1/getting-started/' },
        ],
      },
      {
        text: 'Resources',
        collapsed: true,
        items: [
          { text: 'Intro', link: '/v1/resources/' },
          { text: 'Other', link: '/v1/resources/other' },
        ]
      },
      {
        text: 'Forms',
        collapsed: true,
        items: [
          { text: 'Intro', link: '/v1/forms/' },
          { text: 'Text', link: '/v1/forms/components/text' },

        ]
      },
      {
        text: 'Tables',
        collapsed: true,
        items: [
          { text: 'Intro', link: '/v1/tables/' },
        ]
      },
      {
        text: 'Actions',
        collapsed: true,
        items: [
          { text: 'Intro', link: '/v1/actions/' },
        ]
      },
      {
        text: 'Widgets',
        collapsed: true,
        items: [
          { text: 'Intro', link: '/v1/widgets/' },
        ]
      },
      {
        text: 'Drivers',
        collapsed: true,
        items: [
          { text: 'Iridium', link: '/v1/drivers/' },
        ]
      },
      {
        text: 'Advanced',
        collapsed: true,
        items: [
          { text: 'Field Lifecycle', link: '/v1/advanced/field_lifecycle' },
        ]
      },
      {
        text: 'Customization',
        collapsed: true,
        items: [
          { text: 'Intro', link: '/v1/customization/' },
        ]
      }
    ],


    editLink: {
      pattern: 'https://github.com/iridiumgo/iridium-specs/tree/main/:path'
    },
    socialLinks: [
      { icon: 'github', link: 'https://github.com/iridiumgo/iridium' }
    ]
  },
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
