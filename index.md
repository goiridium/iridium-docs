---
layout: home
hero:
  name: Iridium Docs
  tagline: A Go Admin Panel Builder
  actions:
    - theme: brand
      text: What is Iridium?
      link: /v1/getting-started
    - theme: alt
      text: Get Started
      link: /v1/getting-started/install
    - theme: alt
      text: View on GitHub
      link: https://github.com/iridiumgo/iridium

features:
  - icon:
      dark: /svg/layout-template-light.svg
      light: /svg/layout-template.svg
    title: Forms
    details: Dynamic server-side based forms.
    link: /v1/forms

  - icon:
      dark: /svg/sheet-light.svg
      light: /svg/sheet.svg
    title: Tables
    details: Customize tables with actions, filters, & sorting built-in.
    link: /v1/tables

  - icon:
      dark: /svg/app-window-mac-light.svg
      light: /svg/app-window-mac.svg
    title: Panels
    details: Segment your application for different users.
    link: /v1/panels

  - icon:
      dark: /svg/zap-light.svg
      light: /svg/zap.svg
    title: Actions
    details: Perform actions from your forms, tables, and pages.
    link: /v1/actions

  - icon:
      dark: /svg/chart-light.svg
      light: /svg/chart.svg
    title: Widgets
    details: Display your data through chart or stat widgets.
    link: /v1/widgets

  - icon:
      dark: /svg/ethernet-port-light.svg
      light: /svg/ethernet-port.svg
    title: Drivers
    details: Choose or create your own data source layer.
    link: /v1/drivers

  - icon:
      dark: /svg/paintbrush-light.svg
      light: /svg/paintbrush.svg

    title: Customization
    details: Style & override Iridium how your users expect.
    link: /v1/customization

  - icon:
      dark: /svg/send-light.svg
      light: /svg/send.svg
    title: Deployment
    details: Deploy Iridium via a binary or desktop application.
    link: /v1/deployment
---
<script setup>
import Sponsors from '.vitepress/theme/components/Sponsors.vue'
</script>

<Sponsors />