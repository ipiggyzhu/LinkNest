<script setup lang="ts">
import { Inbox } from 'lucide-vue-next'
defineProps<{ title: string }>()
</script>

<template>
  <div class="flex w-full min-w-0 flex-col items-center gap-2 rounded-card bg-surface px-6 py-10 text-center shadow-inset sm:px-8 sm:py-12">
    <span class="mb-2 inline-flex size-14 items-center justify-center rounded-pill bg-surface shadow-hover" aria-hidden="true">
      <Inbox class="size-6 stroke-[1.5] text-muted/80" aria-hidden="true" />
    </span>
    <p class="text-base font-medium text-muted">{{ title }}</p>
    <div v-if="$slots.default" class="max-w-md text-sm leading-relaxed text-muted empty:hidden">
      <slot />
    </div>
  </div>
</template>
