import { defineConfig } from 'vitepress'
import { forge } from './shiki-forge'

// Runs before VitePress picks the theme. The docs used to save 'light' for every visitor on their first page, whatever
// their system's setting, so that value is dropped once. A browser that reports no preference gets dark.
const themeInit = `;(() => {
  try {
    const key = 'vitepress-theme-appearance', done = 'ir-theme-follows-system'
    if (!localStorage.getItem(done)) {
      if (localStorage.getItem(key) === 'light') localStorage.removeItem(key)
      localStorage.setItem(done, '1')
    }
    if (!localStorage.getItem(key) && !matchMedia('(prefers-color-scheme: light)').matches && !matchMedia('(prefers-color-scheme: dark)').matches) localStorage.setItem(key, 'dark')
  } catch { /* storage is blocked */ }
})()`

// https://vitepress.dev/reference/site-config
export default defineConfig({
    title: "Iridium Documentation",
    description: "Documentation for Iridium",
    lastUpdated: true,
    // Hidden until there's a tested desktop guide (no Wails integration yet).
    // Tutorials are hidden until there's more than one to show; the pages stay in v1/tutorials.
    // README.md is the repository's readme (how to build this site), not a docs page.
    srcExclude: ['v1/docs/deployment/desktop.md', 'v1/tutorials/**', 'README.md'],
    // Follows the visitor's system, like goiridium.dev; the toggle overrides it.
    appearance: true,
    markdown: {
        theme: { light: forge, dark: forge },
    },
    sitemap: {
        hostname: 'https://docs.goiridium.dev/'
    },
    themeConfig: {
        outline: {
            level: [1, 4],
        },
        siteTitle: 'Iridium',
        logo: '/logo.svg',
        nav: [
            { text: 'Docs', link: '/v1/docs/getting-started/', activeMatch: '/v1/docs/' },
            { text: 'Laravel', link: '/v1/laravel/', activeMatch: '/v1/laravel/' },
            { text: 'Site', link: 'https://goiridium.dev' },
            { text: 'Demo', link: 'https://demo.goiridium.dev/admin/login' },
            { text: 'Plugins', link: '/v1/docs/plugins/' },
            {
                text: 'Version',
                items: [
                    { text: 'Alpha', link: '/', activeMatch: '/v1' },
                ]
            },
            {
                text: 'About',
                link: 'about',
            },

        ],
        search: {
            provider: 'local'
        },
        footer: {
            message: 'Released under the MIT License.',
            copyright: 'Copyright © 2025-present August Sosick',
        },
        sidebar: {
            '/v1/laravel/': [
                {
                    text: 'Iridium for Laravel',
                    items: [
                        { text: 'Introduction', link: '/v1/laravel/' },
                        { text: 'Install', link: '/v1/laravel/install' },
                        { text: 'How It Works', link: '/v1/laravel/how-it-works' },
                    ],
                },
                {
                    text: 'Users',
                    items: [
                        { text: 'Signing In', link: '/v1/laravel/sign-in' },
                        { text: 'Authorization', link: '/v1/laravel/authorization' },
                    ],
                },
                {
                    text: 'Data',
                    items: [
                        { text: 'Models', link: '/v1/laravel/models' },
                        { text: 'Validation', link: '/v1/laravel/validation' },
                        { text: 'Files', link: '/v1/laravel/files' },
                    ],
                },
                {
                    text: 'Background Work',
                    items: [
                        { text: 'Live Updates', link: '/v1/laravel/live-updates' },
                        { text: 'Notifications & Queues', link: '/v1/laravel/notifications' },
                        { text: 'Failed Jobs & Workflow Runs', link: '/v1/laravel/queues' },
                        { text: 'Flags & Cache', link: '/v1/laravel/flags-and-cache' },
                    ],
                },
                {
                    text: 'Operations',
                    items: [
                        { text: 'Logs & Errors', link: '/v1/laravel/logging' },
                        { text: 'Testing', link: '/v1/laravel/testing' },
                        { text: 'Known Gaps', link: '/v1/laravel/known-gaps' },
                    ],
                },
                {
                    text: 'Iridium Docs',
                    items: [
                        { text: 'Back to the main docs', link: '/v1/docs/getting-started/' },
                    ],
                },
            ],
            '/v1/docs/' : [
            {
                text: 'Getting Started',
                collapsed: true,
                items: [
                    { text: 'Introduction', link: '/v1/docs/getting-started/' },
                    { text: 'Install', link: '/v1/docs/getting-started/install' },
                    {
                      text: 'First Steps', items: [
                            { text: 'With Agents', link: '/v1/docs/getting-started/first_steps/agents' },
                            { text: 'Manual', link: '/v1/docs/getting-started/first_steps/manual' },
                            { text: 'CLI-based', link: '/v1/docs/getting-started/first_steps/cli' },
                        ]
                    },
                    { text: 'Core Concepts', link: '/v1/docs/getting-started/concepts' },
                    { text: 'Configuration', link: '/v1/docs/getting-started/global_config' },
                    { text: 'Code Gen', link: '/v1/docs/getting-started/code_gen' },
                    { text: 'Best Practices', link: '/v1/docs/getting-started/best_practices.md' },
                    { text: 'Versions & Upgrading', link: '/v1/docs/getting-started/versions' },
                ],
            },
            {
                text: 'Panels',
                collapsed: true,
                items: [
                    { text: 'Introduction', link: '/v1/docs/panels/' },
                    { text: 'Dashboard', link: '/v1/docs/panels/dashboard.md' },
                    { text: 'User Menu', link: '/v1/docs/panels/menu.md' },
                    { text: 'Resources', link: '/v1/docs/resources/index.md' },
                ]
            },
            {
                text: 'Pages',
                collapsed: true,
                items: [
                    { text: 'Introduction', link: '/v1/docs/pages/index.md' },
                    { text: 'Common Methods', link: '/v1/docs/pages/common_methods.md' },
                    { text: 'Custom', link: '/v1/docs/pages/custom.md' },
                ]
            },
            {
                text: 'Forms',
                collapsed: true,
                items: [
                    { text: 'Introduction', link: '/v1/docs/forms/' },
                    {
                        text: 'Components', collapsed: false, items: [
                            {
                                text: 'Fields', link: '/v1/docs/forms/components/fields/', collapsed: false, items: [
                                    { text: 'Introduction', link: '/v1/docs/forms/components/fields/index.md' },
                                    { text: 'Text', link: '/v1/docs/forms/components/fields/text' },
                                    { text: 'Select', link: '/v1/docs/forms/components/fields/select' },
                                    { text: 'Time', link: '/v1/docs/forms/components/fields/time' },
                                    { text: 'Radio', link: '/v1/docs/forms/components/fields/radio' },
                                    { text: 'Range', link: '/v1/docs/forms/components/fields/range' },
                                    { text: 'Switch', link: '/v1/docs/forms/components/fields/switch' },
                                    { text: 'Colour Picker', link: '/v1/docs/forms/components/fields/color' },
                                    { text: 'Text Area', link: '/v1/docs/forms/components/fields/text_area' },
                                    { text: 'File Upload', link: '/v1/docs/forms/components/fields/file_upload' },
                                    { text: 'Key Value', link: '/v1/docs/forms/components/fields/key_value' },
                                    { text: 'Custom', link: '/v1/docs/forms/components/fields/custom' },
                                ]
                            },
                            {
                                text: 'Display Fields', link: '/v1/docs/forms/components/display/', collapsed: false, items: [
                                    { text: 'Introduction', link: '/v1/docs/forms/components/display/index.md' },
                                    { text: 'Text', link: '/v1/docs/forms/components/display/text' },
                                    { text: 'Badge', link: '/v1/docs/forms/components/display/badge' },
                                    { text: 'Icon', link: '/v1/docs/forms/components/display/icon' },
                                    { text: 'Image', link: '/v1/docs/forms/components/display/image' },
                                    { text: 'Colour', link: '/v1/docs/forms/components/display/color' },
                                    { text: 'Key Value', link: '/v1/docs/forms/components/display/key_value' },
                                    { text: 'Repeater', link: '/v1/docs/forms/components/display/repeater' },
                                ]
                            },
                            {
                                text: 'Layouts', link: '/v1/docs/forms/components/layouts/', collapsed: false, items: [
                                    { text: 'Introduction', link: '/v1/docs/forms/components/layouts/index.md' },
                                    { text: 'Grid', link: '/v1/docs/forms/components/layouts/grid' },
                                    { text: 'Card', link: '/v1/docs/forms/components/layouts/card' },
                                    { text: 'Fieldset', link: '/v1/docs/forms/components/layouts/fieldset' },
                                    { text: 'Tabs', link: '/v1/docs/forms/components/layouts/tabs' },
                                    { text: 'Wizard', link: '/v1/docs/forms/components/layouts/wizard' },
                                    { text: 'Repeater', link: '/v1/docs/forms/components/layouts/repeater' },
                                ]
                            },
                        ]
                    },
                    { text: 'Reactivity', link: '/v1/docs/forms/reactivity' },
                    { text: 'Field Types', link: '/v1/docs/forms/field_types' },
                    { text: 'Relationships', link: '/v1/docs/forms/relationships' },
                    { text: 'Validation', link: '/v1/docs/forms/validation' },
                    { text: 'SSE', link: "/v1/docs/forms/sse" },
                    { text: 'How Forms Work', link: '/v1/docs/forms/advanced' },
                ]
            },
            {
                text: 'Tables',
                collapsed: true,
                items: [
                    { text: 'Introduction', link: '/v1/docs/tables/' },
                    { text: 'Data Source', link: '/v1/docs/tables/data_source' },
                    {
                        text: 'Columns', link: '/v1/docs/tables/columns/', collapsed: false, items: [
                            { text: 'Introduction', link: '/v1/docs/tables/columns/index.md' },
                            { text: 'Text', link: '/v1/docs/tables/columns/text' },
                            { text: 'Badge', link: '/v1/docs/tables/columns/badge' },
                            { text: 'Icon', link: '/v1/docs/tables/columns/icon' },
                            { text: 'Image', link: '/v1/docs/tables/columns/image' },
                            { text: 'Custom', link: '/v1/docs/tables/columns/custom' },
                        ]
                    },
                    {
                        text: 'Filters', link: '/v1/docs/tables/filters/', collapsed: false, items: [
                            { text: 'Introduction', link: '/v1/docs/tables/filters/index.md' },
                            { text: 'Text', link: '/v1/docs/tables/filters/text' },
                            { text: 'Select', link: '/v1/docs/tables/filters/select' },
                            { text: 'Time', link: '/v1/docs/tables/filters/time' },
                            { text: 'Tabs', link: '/v1/docs/tables/filters/tabs' },
                            { text: 'Switch', link: '/v1/docs/tables/filters/switch' },
                        ]
                    },
                    {
                        text: 'Actions', link: '/v1/docs/tables/actions/', collapsed: false, items: [
                            { text: 'Introduction', link: '/v1/docs/tables/actions/index.md' },
                            { text: 'Row', link: '/v1/docs/tables/actions/row_actions' },
                            { text: 'Bulk', link: '/v1/docs/tables/actions/bulk_actions' },
                            { text: 'Grouped', link: '/v1/docs/tables/actions/grouped_row_actions' },
                            { text: 'Context Menu', link: '/v1/docs/tables/actions/context_menu' },
                            { text: 'Header Actions', link: '/v1/docs/tables/actions/header_actions' },
                        ],
                    },
                    { text: 'Live', link: '/v1/docs/tables/live' },
                    { text: 'Alpine', link: '/v1/docs/tables/alpine' },
                ]
            },
            {
                text: 'Actions',
                collapsed: true,
                items: [
                    { text: 'Introduction', link: '/v1/docs/actions/' },
                ],
            },
            {
                text: 'Notifications',
                collapsed: true,
                items: [
                    { text: 'Introduction', link: '/v1/docs/notifications/' },
                ]
            },
            {
                text: 'Widgets',
                collapsed: true,
                items: [
                    { text: 'Introduction', link: '/v1/docs/widgets/index.md' },
                    { text: 'Stats', link: '/v1/docs/widgets/stats' },
                    { text: 'Charts', link: '/v1/docs/widgets/charts' },
                    { text: 'Table', link: '/v1/docs/widgets/table' },
                    { text: 'Custom', link: '/v1/docs/widgets/custom' },
                ]
            },

            {
                text: 'Drivers',
                collapsed: true,
                items: [
                    {
                        text: "Data", collapsed: false, items: [
                            { text: 'Introduction', link: '/v1/docs/drivers/data/' },
                            { text: 'GORM', link: '/v1/docs/drivers/data/gorm.md' },
                            { text: 'Slice', link: '/v1/docs/drivers/data/slice.md' },
                            { text: 'Custom', link: '/v1/docs/drivers/data/custom.md' },
                        ]
                    },
                    {
                        text: "Files", collapsed: false, items: [
                            { text: 'Local', link: '/v1/docs/drivers/files/local.md' },
                        ]
                    }
                ]
            },
            {
                text: 'Auth & Security',
                collapsed: true,
                items: [
                    { text: 'Introduction', link: '/v1/docs/authentication/' },
                    { text: 'Logins', items: [
                        { text: 'User Authentication', link: '/v1/docs/authentication/logins/user_auth' },
                        { text: 'Custom Login Page', link: '/v1/docs/authentication/logins/login_page' },
                    ]},
                    // Gates and policies are hidden for the alpha: their pages still
                    // build (search: false), but nothing links to them.
                    { text: 'Security', link: '/v1/docs/security' },
                ]
            },
            {
                text: 'Customization',
                collapsed: true,
                items: [
                    { text: 'Assets', link: '/v1/docs/customization/assets' },
                    { text: 'Themes', link: '/v1/docs/customization/themes' },
                    { text: 'Icons', link: '/v1/docs/customization/icons' },
                    { text: 'Translations', link: '/v1/docs/customization/translations' },
                    { text: 'Using our components', link: '/v1/docs/customization/using_our_components' },
                ]
            },
            {
                text: 'Advanced',
                collapsed: true,
                items: [
                    { text: 'Attributes', link: '/v1/docs/advanced/attributes' },
                    { text: 'Using Your Own Router', link: '/v1/docs/advanced/routers' },
                    { text: 'Running Several Apps', link: '/v1/docs/advanced/multiple_apps' },
                    {
                        text: 'Overriding', items: [
                            { text: 'Introduction', link: '/v1/docs/advanced/overriding/index' },
                            { text: 'Static Views', link: '/v1/docs/advanced/overriding/static_views' },
                            { text: 'Component Views', link: '/v1/docs/advanced/overriding/component_views' },
                            { text: 'Resolvers', link: '/v1/docs/advanced/overriding/resolvers' },
                        ]
                    },
                    { text: 'Collections', items: [
                        { text: 'Ordered Maps', link: '/v1/docs/other/collections/ordered_map' },
                    ]},
                ]
            },
            {
                text: 'Going to Production',
                collapsed: true,
                items: [
                    { text: 'Testing', link: '/v1/docs/testing' },
                    { text: 'Logging', link: '/v1/docs/other/logger' },
                    { text: 'Deployment', link: '/v1/docs/deployment/index.md' },
                    { text: 'WebAssembly', link: '/v1/docs/deployment/webassembly' },
                    { text: 'Mobile Apps', link: '/v1/docs/deployment/mobile' },
                ]
            },
            {
                text: 'Community',
                collapsed: true,
                items: [
                    { text: 'Contributing', link: '/v1/docs/contributing' },
                    { text: 'Plugins', link: '/v1/docs/plugins/' },
                    { text: 'Supporting Iridium', link: '/v1/docs/support' },
                ]
            },
            {
                text: 'Troubleshooting',
                link: '/v1/docs/troubleshooting',
            },
            ]
        },
        editLink: {
            pattern: 'https://github.com/goiridium/iridium-docs/tree/main/:path'
        },
    },
    head: [
        ['script', { id: 'ir-theme-init' }, themeInit],
        ['link', { rel: 'icon', href: '/favicon.svg', type: 'image/svg+xml' }],
        ['link', { rel: 'preconnect', href: 'https://fonts.googleapis.com' }],
        ['link', { rel: 'preconnect', href: 'https://fonts.gstatic.com', crossorigin: '' }],
        ['link', { rel: 'stylesheet', href: 'https://fonts.googleapis.com/css2?family=JetBrains+Mono:wght@400;500;700&family=Schibsted+Grotesk:ital,wght@0,400..800;1,400..800&display=swap' }],
        ['link', { rel: 'canonical', href: 'https://docs.goiridium.dev/' }],
        ['meta', { name: 'keywords', content: 'golang, go, documentation, admin panel, htmx, templ, alpine.js, gorm, shadcn, developer tools, web framework' }],
        ['meta', { name: 'author', content: 'August Sosick' }],
        ['meta', { property: 'og:type', content: 'website' }],
        ['meta', { property: 'og:url', content: 'https://docs.goiridium.dev/' }],
        ['meta', { property: 'og:title', content: 'Iridium Docs' }],
        ['meta', { property: 'og:description', content: 'Documentation for Iridium' }],
        ['meta', { property: 'og:image', content: 'https://goiridium.dev/og-image.png' }],
        ['meta', { name: 'twitter:card', content: 'summary_large_image' }],
        ['meta', { name: 'twitter:url', content: 'https://docs.goiridium.dev/' }],
        ['meta', { name: 'twitter:title', content: 'Iridium Docs' }],
        ['meta', { name: 'twitter:description', content: 'Documentation for Iridium' }],
        ['meta', { name: 'twitter:image', content: 'https://goiridium.dev/og-image.png' }],
    ],
    // vite: {
    //   resolve: {
    //     alias: [
    //       {
    //         find: /^.*\/VPFooter\.vue$/,
    //         replacement: fileURLToPath(
    //           new URL('./theme/components/Footer.vue', import.meta.url)
    //         )
    //       }
    //     ]
    //   }
    // }
})
