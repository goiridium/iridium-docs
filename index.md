---
layout: home
hero:
  name: Iridium
  text: Admin panels in plain Go
  tagline: Forms, tables and pages rendered on the server, with HTMX and Alpine.js. No front-end build to maintain.
  actions:
    - theme: brand
      text: Get Started
      link: /v1/docs/getting-started

features:
  - icon:
      dark: /svg/layout-template-light.svg
      light: /svg/layout-template.svg
    title: Forms
    details: Typed, validated forms that react as users fill them in.
    link: /v1/docs/forms

  - icon:
      dark: /svg/sheet-light.svg
      light: /svg/sheet.svg
    title: Tables
    details: Search, sorting, filters and row, bulk and header actions built in.
    link: /v1/docs/tables

  - icon:
      dark: /svg/app-window-mac-light.svg
      light: /svg/app-window-mac.svg
    title: Panels
    details: Give each group of users their own panel, navigation and pages.
    link: /v1/docs/panels

  - icon:
      dark: /svg/zap-light.svg
      light: /svg/zap.svg
    title: Actions
    details: Run your code from buttons, menus and modals on any page.
    link: /v1/docs/actions

  - icon:
      dark: /svg/bell-light.svg
      light: /svg/bell.svg
    title: Notifications
    details: Send toasts from forms, actions and background jobs.
    link: /v1/docs/notifications

  - icon:
      dark: /svg/chart-light.svg
      light: /svg/chart.svg
    title: Widgets
    details: Show your data in charts and stat cards.
    link: /v1/docs/widgets

  - icon:
      dark: /svg/ethernet-port-light.svg
      light: /svg/ethernet-port.svg
    title: Drivers
    details: Use the GORM driver, or write your own for any data source.
    link: /v1/docs/drivers/data/

  - icon:
      dark: /svg/shield-check-light.svg
      light: /svg/shield-check.svg
    title: Auth & Security
    details: Sign users in, and control what they can see and do.
    link: /v1/docs/authentication

  - icon:
      dark: /svg/paintbrush-light.svg
      light: /svg/paintbrush.svg
    title: Customization
    details: Themes, icons and translations to match your product.
    link: /v1/docs/customization

  - icon:
      dark: /svg/wrench-light.svg
      light: /svg/wrench.svg
    title: Advanced
    details: Replace any view or resolver when the defaults don't fit.
    link: /v1/docs/advanced/overriding/

  - icon:
      dark: /svg/send-light.svg
      light: /svg/send.svg
    title: Deployment
    details: Ship your admin panel as a single Go binary.
    link: /v1/docs/deployment
---
<script setup>
import Sponsors from '.vitepress/theme/components/Sponsors.vue'
</script>

<Sponsors />