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

    socialLinks: [
      { icon: 'github', link: 'https://github.com/asosick' }
    ]
  }
})
