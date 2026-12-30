# Theming
Iridium's look comes from a set of [shadcn](https://ui.shadcn.com/docs/theming) style CSS variables (`--primary`, `--background`, `--radius`, ...). Every component reads them, so a theme is just a stylesheet that sets them to your values.

## Finding a theme
Any shadcn compatible theme works, and plenty of websites generate one. A few options:
1. [tweakcn](https://tweakcn.com)
2. [shadcn studio](https://shadcnstudio.com/theme-generator)
3. [jln](https://ui.jln.dev)

Copy the generated CSS (its `:root` and `.dark` blocks) into a file in your app. You only need the variables you want to change: anything you leave out keeps Iridium's value. If you change `--background` or `--card`, change `--popover` with them: it's the surface of select lists, dropdowns and menus, which otherwise keep Iridium's colour.

## Theme variables
Iridium's own values live in `static/ir-theme.css`, loaded on every page before your stylesheets. The main ones:

| Variable | Used for |
| --- | --- |
| `--background` / `--foreground` | The page and its text |
| `--card`, `--popover` (+ `-foreground`) | Cards, dropdowns & menus |
| `--primary` (+ `-foreground`) | Primary buttons, links, active navigation, focus |
| `--secondary`, `--muted`, `--accent` (+ `-foreground`) | Secondary buttons, quiet text, hover states |
| `--destructive` | Delete buttons & validation errors |
| `--success`, `--warning`, `--info` | Status colours (badges, notifications) |
| `--border`, `--input`, `--ring` | Borders, input borders, focus rings |
| `--radius` | Corner rounding |
| `--chart-1` ... `--chart-5` | [Chart](../widgets/charts.md) series |
| `--sidebar`, `--sidebar-primary`, `--sidebar-accent`, ... | The sidebar |

`--success`, `--warning` & `--info` are Iridium additions: shadcn generators don't produce them, so add them yourself if you want them changed.

## Applying a theme
Here's a small theme that turns Iridium green:

<<< @/sandbox/customization/assets/forest.css{css}

### Per panel
`ThemePath` gives one panel its own stylesheet. It takes a URL, so serve the file first; [`asset.File`](./assets.md#other-files) serves it straight from your binary.

<<< @/sandbox/customization/themes.go#panel{go}

<IridiumDemo id="p/themes-panel/books" :min-height="520" />

The stylesheet is linked after Iridium's and your registered assets, so its values win. Other panels are untouched.

### Across your app
To theme every panel, register the stylesheet as an [asset](./assets.md):

<<< @/sandbox/customization/themes.go#app-wide{go}

### Switchable themes
Register several stylesheets with `Theme(name)` and your users can switch between them in the browser. Only one is active at a time, and none is until one is marked `DefaultTheme()` or the browser has a saved choice; with none active, Iridium's built-in theme applies.

<<< @/sandbox/customization/themes.go#switchable{go}

Switch from Alpine with `$store.theme.set(name)` (`$store.theme.clear()` returns to Iridium's theme):

<<< @/sandbox/customization/themes.templ#switch-alpine{templ}

`$store.theme` (and `window.Iridium.setTheme`) only exist once at least one theme is registered. Outside Alpine, call `window.Iridium.setTheme(name)` / `window.Iridium.clearTheme()`. The registered names are in `$store.theme.available` and `window.Iridium.themes`; a name that isn't registered is ignored.

From the server, an action can switch the reader's theme by triggering `iridium:theme` on its response:

<<< @/sandbox/customization/themes.go#switch-hx{go}

The choice is kept in the browser's `localStorage` (`iridium-theme`), and Iridium dispatches `iridium:theme-changed` (with the name in `event.detail.theme`) after each change. Theme names reach the browser, so keep them short and stable; `default` is reserved for Iridium's own.

## Dark mode
Each theme provides two sets of values: `:root` for light mode and `.dark` for dark mode. Iridium toggles the `dark` class on `<html>`, so every theme above (switchable ones included) keeps working in both.

Panels come with a light/dark switcher in their top bar. Until the reader picks a mode with it, pages follow their system's light or dark setting (`prefers-color-scheme`), changes included. The reader's choice is saved in `localStorage` (`theme`), and wins from then on. A page always prints in light mode. What the browser draws itself, such as tick boxes, lists and scroll bars, goes with the mode. If your theme's `:root` is dark as well, add `color-scheme: dark` to it. You can remove the switcher:

<<< @/sandbox/customization/themes.go#hide-switcher{go}

From your own components, `$store.darkMode.on` tells you the current mode and `$store.darkMode.toggle()` switches it. While a page prints, `<html>` has the `light` class and a `data-printing` attribute, and `$store.darkMode.on` stays the reader's choice.

## Other CSS
For values that come from your backend (a customer's brand colour, say), see [CSS variables](./assets.md#css-variables), and [per-request head tags](./assets.md#per-request-head-tags) for values that differ per user. To use Tailwind classes with these colours in your own components, see [Compiling your own Tailwind CSS](./assets.md#compiling-your-own-tailwind-css).
