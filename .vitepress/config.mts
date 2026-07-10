import { defineConfig } from 'vitepress'

// https://vitepress.dev/reference/site-config
export default defineConfig({
    title: "Iridium Documentation",
    description: "Documentation for Iridium",
    lastUpdated: true,
    appearance: 'dark',
    sitemap: {
        hostname: 'https://docs.iridiumgo.dev/'
    },
    themeConfig: {
        outline: {
            level: [1, 4],
        },
        siteTitle: 'Iridium',
        logo: '/svg/anvil.svg',
        nav: [
            { text: 'Site', link: 'https://iridiumgo.dev' },
            { text: 'Demo', link: 'https://demo.iridiumgo.dev/admin/login' },
            { text: 'Plugins', link: "https://iridiumgo.dev/plugins" },
            {
                text: 'Version',
                items: [
                    { text: 'V1', link: '/', activeMatch: '/v1' },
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
            '/docs/' : [



            
            {
                text: 'Getting Started',
                collapsed: true,
                items: [
                    { text: 'Introduction', link: '/v1/getting-started/' },
                    { text: 'Install', link: '/v1/getting-started/install' },
                    {
                        text: 'First Steps', items: [
                            { text: 'CLI-based', link: '/v1/getting-started/first_steps/cli' },
                            { text: 'Manual', link: '/v1/getting-started/first_steps/manual' },
                        ]
                    },
                    { text: 'Global Config', link: '/v1/getting-started/global_config' },
                    { text: 'Code Gen', link: '/v1/getting-started/code_gen' },
                    { text: 'Best Practices', link: '/v1/getting-started/best_practices.md' },
                ],
            },
            {
                text: 'Panels',
                collapsed: true,
                items: [
                    { text: 'Getting started', link: '/v1/panels/' },
                    { text: 'Resources', link: '/v1/resources/index.md' },
                    {
                        text: 'Pages', items: [
                            { text: 'Introduction', link: '/v1/pages/index.md', },
                            { text: 'Dashboard', link: '/v1/pages/dashboard.md', },
                            { text: 'Custom', link: '/v1/pages/custom.md', },
                        ]
                    },
                    {
                        text: 'Further Configuration', items: [
                            { text: 'User Menu', link: '/v1/panels/menu.md' },
                            { text: 'Dashboard', link: '/v1/panels/dashboard.md' },
                        ]
                    },
                ]
            },
            // {
            //   text: 'Resources',
            //   collapsed: true,
            //   items: [
            //     { text: 'View page', link: '/v1/resources/view_page' },
            //     { text: 'Edit page', link: '/v1/resources/edit_page' },
            //     { text: 'Create page', link: '/v1/resources/create_page' },
            //   ]
            // },
            {
                text: 'Forms',
                collapsed: true,
                items: [
                    { text: 'Introduction', link: '/v1/forms/' },
                    // { text: 'Data Source', link: '/v1/forms/data_source' },
                    {
                        text: 'Components', collapsed: false, items: [
                            {
                                text: 'Fields', link: '/v1/forms/components/fields', collapsed: false, items: [
                                    { text: 'Introduction', link: '/v1/forms/components/fields/index.md' },
                                    { text: 'Text', link: '/v1/forms/components/fields/text' },
                                    { text: 'Select', link: '/v1/forms/components/fields/select' },
                                    { text: 'Time', link: '/v1/forms/components/fields/time' },
                                    { text: 'Radio', link: '/v1/forms/components/fields/radio' },
                                    { text: 'Range', link: '/v1/forms/components/fields/range' },
                                    { text: 'Switch', link: '/v1/forms/components/fields/switch' },
                                    { text: 'Text Area', link: '/v1/forms/components/fields/text_area' },
                                    { text: 'File Upload', link: '/v1/forms/components/fields/file_upload' },
                                    { text: 'Custom', link: '/v1/forms/components/fields/custom' },
                                ]
                            },
                            {
                                text: 'Layouts', link: '/v1/forms/components/layouts', collapsed: false, items: [
                                    { text: 'Introduction', link: '/v1/forms/components/layouts/index.md' },
                                    { text: 'Grid', link: '/v1/forms/components/layouts/grid' },
                                    { text: 'Card', link: '/v1/forms/components/layouts/card' },
                                    { text: 'Fieldset', link: '/v1/forms/components/layouts/fieldset' },
                                    { text: 'Tabs', link: '/v1/forms/components/layouts/tabs' },
                                    // { text: 'Repeater', link:'/v1/forms/components/layouts/repeater'},
                                ]
                            },
                        ]
                    },
                    { text: 'Reactivity', link: '/v1/forms/reactivity' },
                    { text: 'Relationships', link: '/v1/forms/relationships' },
                    { text: 'Validation', link: '/v1/forms/validation' },
                    { text: 'SSE', link: "/v1/forms/sse" }
                ]
            },
            {
                text: 'Tables',
                collapsed: true,
                items: [
                    { text: 'Introduction', link: '/v1/tables/' },
                    { text: 'Data Source', link: '/v1/tables/data_source' },
                    {
                        text: 'Columns', link: '/v1/tables/columns', collapsed: false, items: [
                            { text: 'Introduction', link: '/v1/tables/columns/index.md' },
                            { text: 'Text', link: '/v1/tables/columns/text' },
                            { text: 'Badge', link: '/v1/tables/columns/badge' },
                            { text: 'Icon', link: '/v1/tables/columns/icon' },
                            { text: 'Image', link: '/v1/tables/columns/image' },
                            { text: 'Custom', link: '/v1/tables/columns/custom' },
                        ]
                    },
                    {
                        text: 'Filters', link: '/v1/tables/filters', collapsed: false, items: [
                            { text: 'Introduction', link: '/v1/tables/filters/index.md' },
                            { text: 'Text', link: '/v1/tables/filters/text' },
                            { text: 'Select', link: '/v1/tables/filters/select' },
                            { text: 'Time', link: '/v1/tables/filters/time' },
                            { text: 'Tabs', link: '/v1/tables/filters/tabs' },
                            { text: 'Switch', link: '/v1/tables/filters/switch' },
                        ]
                    },
                    {
                        text: 'Actions', link: '/v1/tables/actions', collapsed: false, items: [
                            { text: 'Introduction', link: '/v1/tables/actions/index.md' },
                            { text: 'Row', link: '/v1/tables/actions/row_actions' },
                            { text: 'Bulk', link: '/v1/tables/actions/bulk_actions' },
                            // { text: 'Grouped', link: '/v1/tables/actions/grouped_row_actions' },
                            // { text: 'Context Menu', link: '/v1/tables/actions/context_menu' },
                            { text: 'Header Actions', link: '/v1/tables/actions/header_actions' },
                        ],
                    },
                    { text: 'Live', link: '/v1/tables/live' },
                    { text: 'Alpine', link: '/v1/tables/alpine' },
                ]
            },
            {
                text: 'Drivers',
                collapsed: true,
                items: [
                    {
                        text: "Data", collapsed: false, items: [
                            { text: 'Introduction', link: '/v1/drivers/data/' },
                            { text: 'GORM', link: '/v1/drivers/data/gorm.md' },
                            { text: 'Arrays', link: '/v1/drivers/data/arrays.md' },
                            { text: 'Custom', link: '/v1/drivers/data/custom.md' },
                        ]
                    },
                    {
                        text: "Files", collapsed: false, items: [
                            { text: 'Local', link: '/v1/drivers/files/local.md' },
                        ]
                    }
                ]
            },
            // {
            //   text: 'Pages',
            //   collapsed: true,
            //   items: [

            //     // { text: 'External', link: '/v1/pages/external.md',},
            //     // { text: 'Resource', link: '/v1/pages/resource.md',},
            //   ]
            // },
            {
                text: 'Actions',
                collapsed: true,
                items: [
                    { text: 'Introduction', link: '/v1/actions/' },
                ],
            },
            {
                text: 'Notifications',
                collapsed: true,
                items: [
                    { text: 'Introduction', link: '/v1/notifications/' },
                ]
            },
            {
                text: 'Widgets',
                collapsed: true,
                items: [
                    { text: 'Introduction', link: '/v1/widgets/index.md' },
                    { text: 'Stats', link: '/v1/widgets/stats' },
                    { text: 'Chart', link: '/v1/widgets/charts' },
                    // { text: 'Table', link: '/v1/widgets/table' },
                    { text: 'Custom', link: '/v1/widgets/custom' },
                ]
            },

            // {
            //   text: 'Auth',
            //   collapsed: true,
            //   items: [
            //     { text: 'Introduction', link: '/v1/authentication/' },
            //       {text: 'Logins', items: [
            //           { text: 'Getting Started', link: '/v1/authentication/logins/user_auth' },
            //           { text: 'Custom Login Page', link: '/v1/authentication/logins/login_page' },
            //       ]},
            //       {text: 'Permissions', items:[
            //           { text: 'Gates', link: '/v1/authentication/permissions/gates' },
            //           { text: 'Policies', link: '/v1/authentication/permissions/policies' },
            //           { text: 'Special Notes', link: '/v1/authentication/permissions/special_notes' },
            //       ]},
            //   ]
            // },
            {
                text: 'Advanced',
                collapsed: true,
                items: [
                    { text: 'Attributes', link: '/v1/advanced/attributes' },
                    {
                        text: 'Overriding', items: [
                            { text: 'Introduction', link: '/v1/advanced/overriding/index' },
                            { text: 'Static Views', link: '/v1/advanced/overriding/static_views' },
                            { text: 'Components Views', link: '/v1/advanced/overriding/component_views' },
                            { text: 'Resolvers', link: '/v1/advanced/overriding/resolvers' },
                        ]
                    },
                    // { text: 'Resolution Pipeline', link: '/v1/advanced/resolution_pipeline' },
                ]
            },
            {
                text: 'Customization',
                collapsed: true,
                items: [
                    // { text: 'Introduction', link: '/v1/customization/' },
                    { text: 'Assets', link: '/v1/customization/assets' },
                    { text: 'Themes', link: '/v1/customization/themes' },
                    { text: 'Icons', link: '/v1/customization/icons' },
                    { text: 'Translations', link: '/v1/customization/translations' },
                    { text: 'Using our components', link: '/v1/customization/using_our_components' },
                ]
            },
            // {
            //   text: 'Deployment',
            //   collapsed: true,
            //   items: [
            //     { text: 'Introduction', link: '/v1/deployment/' },
            //     { text: 'Desktop App', link: '/v1/deployment/desktop' },
            //   ]
            // },
            {
                text: 'Other',
                collapsed: true,
                items: [
                    // { text: 'Collections', items: [
                    //   { text: 'Ordered Maps', link: '/v1/other/collections/ordered_map' },
                    // ]},
                    { text: 'Logging', link: '/v1/other/logger' },
                ]
            },
            {
                text: 'Security',
                collapsed: true,
                link: '/v1/security',
            },
            {
                text: 'Deployment',
                link: '/v1/deployment/index.md'
            },
            {
                text: 'Contributing',
                collapsed: true,
                link: '/v1/contributing',
            },
            {
                text: 'Plugins',
                collapsed: true,
                link: '/v1/plugins/',
            },
            {
                text: 'Supporting Iridium',
                collapsed: true,
                link: '/v1/support',
            },
            ]
        },
        editLink: {
            pattern: 'https://github.com/iridiumgo/iridium-specs/tree/main/:path'
        },
        socialLinks: [
            { icon: 'github', link: 'https://github.com/iridiumgo/iridium' },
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
