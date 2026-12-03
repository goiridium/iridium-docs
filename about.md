# About
Iridium is an open-source project under the MIT license. This documentation site is built with [VitePress](https://vitepress.dev).

<script setup>
import { VPTeamMembers } from 'vitepress/theme'

const members = [
  {
    avatar: '/creator.png',
    name: 'August Sosick',
    title: 'Creator',
    links: [
      { icon: 'github', link: 'https://github.com/asosick' },
      { icon: 'twitter', link: 'https://x.com/asosick_' }
    ]
  },
]
</script>

## Our Team
<VPTeamMembers size="small" :members />

Contributions of any size are welcome: see the [contributing guide](/v1/docs/contributing).

For why Iridium was created and how it's developed, read [the creator's blog](https://sosick.ca).


## Acknowledgements
Iridium is built on the open-source projects below, listed in no particular order. Thank you to everyone who maintains them.

### Used and adapted in Iridium
| Project      | Link                                                    | Use                                                  |
|--------------| ------------------------------------------------------- |------------------------------------------------------|
| HTMX         | [https://htmx.org/](https://htmx.org/)                  | Server-driven interactivity                          |
| Alpine.js    | [https://alpinejs.dev/](https://alpinejs.dev/)          | Client-side reactivity                               |
| Floating UI  | [https://floating-ui.com/](https://floating-ui.com/)    | Positioning dropdowns, popovers & tooltips           |
| DOMPurify    | [https://github.com/cure53/DOMPurify](https://github.com/cure53/DOMPurify) | Sanitizing HTML in client-side notifications |
| Templ        | [https://templ.guide/](https://templ.guide/)            | Component-based HTML templating                      |
| BaseCoatUI   | [https://basecoatui.com/](https://basecoatui.com/)      | Component styles, adapted from shadcn/ui             |
| PinesUI      | [https://devdojo.com/pines](https://devdojo.com/pines)  | Basis for the notifications and tables               |
| Lucide Icons | [https://lucide.dev/](https://lucide.dev/)              | Icons                                                |
| Chart.js     | [https://www.chartjs.org/](https://www.chartjs.org/)    | Charts                                               |
| Flatpickr    | [https://flatpickr.js.org/](https://flatpickr.js.org/)  | Date and time pickers                                |
| FilePond     | [https://pqina.nl/filepond/](https://pqina.nl/filepond/) | File uploads                                         |
| Go           | [https://go.dev/](https://go.dev/)                      | The language Iridium is written in                   |
| GORM         | [https://gorm.io/](https://gorm.io/)                    | The GORM data driver                                 |
| Tailwind CSS | [https://tailwindcss.com/](https://tailwindcss.com/)    | Stylesheets                                          |
| Vite         | [https://vite.dev/](https://vite.dev/)     | JavaScript bundler                                   |

### Inspirations
| Project     | Link                                                 | Inspiration Area        |
| ----------- | ---------------------------------------------------- | ----------------------- |
| FilamentPHP | [https://filamentphp.com/](https://filamentphp.com/) | Development workflow    |
| shadcn/ui   | [https://ui.shadcn.com/](https://ui.shadcn.com/)     | Visual style and design |


[FilamentPHP](https://filamentphp.com/) shaped Iridium's development workflow more than any other project. Its community, plugin ecosystem and core library set the bar Iridium aims for.

[BasecoatUI](https://basecoatui.com/), an adaptation of [shadcn/ui](https://ui.shadcn.com/) for plain HTML and CSS, is the foundation of Iridium's design system. Iridium's look owes most of its polish to it.

## Licenses
### Iridium
* [Iridium License](https://github.com/goiridium/iridium/blob/main/LICENSE.md)
* [Iridium Icons License](https://github.com/goiridium/iridium-icons/blob/main/LICENSE.md)
* [Iridium Docs License](https://github.com/goiridium/iridium-docs?tab=MIT-1-ov-file)

### Third Party Licenses
For this documentation site and the landing page. Iridium's own third-party licenses are listed in [its repository](https://github.com/goiridium/iridium).
* [Shadcn Vue Landing Page](https://github.com/leoMirandaa/shadcn-vue-landing-page)
* CN Tower by Amélie Lorente from <a href="https://thenounproject.com/browse/icons/term/cn-tower/" target="_blank" title="CN Tower Icons">Noun Project</a> (CC BY 3.0)
* [LucideIcons License](https://lucide.dev/license)

