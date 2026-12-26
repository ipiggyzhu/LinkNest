<script setup lang="ts">
// 页面里的一个区块：标题、计数或说明、右侧链接。
import { useId } from 'vue'
defineProps<{ title: string; meta?: string }>()
const id = useId()
</script>

<template>
  <section :aria-labelledby="id" class="flex min-w-0 flex-col gap-8">
    <header class="flex flex-wrap items-center justify-between gap-4">
      <div class="flex min-w-0 flex-col gap-2">
        <h2 :id="id" class="text-lg font-semibold leading-snug text-ink">{{ title }}</h2>
        <p v-if="meta" class="text-xs font-medium uppercase tracking-[0.08em] text-muted tabular">{{ meta }}</p>
      </div>
      <div v-if="$slots.action" class="flex shrink-0 flex-wrap items-center gap-4 empty:hidden">
        <slot name="action" />
      </div>
    </header>
    <slot />
  </section>
</template>
