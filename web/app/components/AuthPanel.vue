<script setup lang="ts">
import { Card, CardContent } from '~/components/ui/card'

defineProps<{ title: string }>()
</script>

<template>
  <div class="shell my-auto max-w-[62rem] py-8 md:py-16">
    <Card class="grid gap-0 overflow-hidden py-0 shadow-lg shadow-primary/5 md:grid-cols-[1.15fr_1fr]">
      <CardContent class="self-center px-5 py-8 sm:p-10 lg:p-14">
        <p class="eyebrow mb-3">Účet včelaře</p>
        <h1 class="mb-6 text-[clamp(2rem,4vw,2.6rem)]">{{ title }}</h1>
        <slot />
      </CardContent>
      <div class="hidden min-h-[26rem] bg-[url(/img/vcelnice.webp)] bg-cover bg-[position:79%_center] md:block" />
    </Card>
  </div>
</template>
