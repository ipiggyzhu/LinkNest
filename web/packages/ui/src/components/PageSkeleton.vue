<script setup lang="ts">
withDefaults(defineProps<{ title?: string; contentOnly?: boolean }>(), { title: '页面' })
</script>

<template>
  <section class="flex w-full min-w-0 flex-col gap-8" aria-busy="true" aria-live="polite" role="status">
    <header v-if="!contentOnly" class="flex min-w-0 flex-col gap-4">
      <h1 class="text-2xl font-semibold text-ink sm:text-3xl">{{ title }}</h1>
      <div class="h-4 w-2/3 max-w-96 rounded-pill bg-surface shadow-inset" aria-hidden="true" />
    </header>
    <div class="flex flex-wrap items-center gap-4" aria-hidden="true">
      <div class="flex min-h-11 gap-2 rounded-pill bg-surface p-2 shadow-inset">
        <span v-for="index in 3" :key="index" class="h-7 w-16 rounded-pill bg-surface shadow-extruded" />
      </div>
      <div class="h-11 w-48 max-w-full rounded-button bg-surface shadow-inset" />
    </div>
    <div class="overflow-hidden rounded-card bg-surface p-6 shadow-extruded sm:p-8">
      <div class="flex flex-col gap-6" aria-hidden="true">
        <div v-for="index in 4" :key="index" class="flex min-h-6 items-center gap-6">
          <span class="h-3 w-1/2 rounded-pill bg-surface shadow-inset" />
          <span class="h-3 flex-1 rounded-pill bg-surface shadow-inset" />
          <span class="hidden h-3 w-16 rounded-pill bg-surface shadow-inset sm:block" />
        </div>
      </div>
      <p class="mt-8 text-sm font-medium text-muted">正在准备{{ contentOnly ? '内容' : title }}</p>
      <p class="mt-2 text-sm leading-relaxed text-muted">筛选和操作将在内容就绪后显示；若没有记录，可调整筛选或使用页面操作继续。</p>
    </div>
  </section>
</template>
