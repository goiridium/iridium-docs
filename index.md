---
layout: home
title: Iridium Documentation
---
<script setup>
import DocsHome from './.vitepress/theme/components/DocsHome.vue'
import Sponsors from './.vitepress/theme/components/Sponsors.vue'
</script>

<DocsHome>
<template #code>

```go
// The view, create and edit pages
Form(d).Schema(
    FormInput("Name").Required(),
    FormTime("Date").ShowTime(),
)

// The list page
Table(d).Columns(
    TextColumn("Name"),
    TextColumn("Date").DateTime(),
)
```

</template>

<Sponsors />

</DocsHome>
