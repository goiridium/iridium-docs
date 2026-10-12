---
layout: home
hero:
  name: Iridium Docs
  tagline: A Go Admin Panel Builder
  actions:
    - theme: brand
      text: Get Started
      link: /v1/docs/getting-started

features:
  - icon:
      dark: /svg/layout-template-light.svg
      light: /svg/layout-template.svg
    title: Forms
    details: Dynamic server-side based forms.
    link: /v1/docs/forms

  - icon:
      dark: /svg/sheet-light.svg
      light: /svg/sheet.svg
    title: Tables
    details: Customize tables with actions, filters, & sorting built-in.
    link: /v1/docs/tables

  - icon:
      dark: /svg/app-window-mac-light.svg
      light: /svg/app-window-mac.svg
    title: Panels
    details: Segment your application for different users.
    link: /v1/docs/panels

  - icon:
      dark: /svg/zap-light.svg
      light: /svg/zap.svg
    title: Actions
    details: Perform actions from your forms, tables, and pages.
    link: /v1/docs/actions

  - icon:
      dark: /svg/bell-light.svg
      light: /svg/bell.svg
    title: Notifications
    details: Toast your users from forms, actions, and background work.
    link: /v1/docs/notifications

  - icon:
      dark: /svg/chart-light.svg
      light: /svg/chart.svg
    title: Widgets
    details: Display your data through chart or stat widgets.
    link: /v1/docs/widgets

  - icon:
      dark: /svg/ethernet-port-light.svg
      light: /svg/ethernet-port.svg
    title: Drivers
    details: Choose or create your own data source layer.
    link: /v1/docs/drivers/data/

  - icon:
      dark: /svg/shield-check-light.svg
      light: /svg/shield-check.svg
    title: Auth & Security
    details: Log users in, and control what they can see & do.
    link: /v1/docs/authentication

  - icon:
      dark: /svg/paintbrush-light.svg
      light: /svg/paintbrush.svg

    title: Customization
    details: Style & override Iridium how your users expect.
    link: /v1/docs/customization

  - icon:
      dark: /svg/wrench-light.svg
      light: /svg/wrench.svg
    title: Advanced
    details: Override views & resolvers when you need to go deeper.
    link: /v1/docs/advanced/overriding/

  - icon:
      dark: /svg/graduation-cap-light.svg
      light: /svg/graduation-cap.svg
    title: Tutorials
    details: Step-by-step guides to building with Iridium.
    link: /v1/tutorials/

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