<script setup lang="ts">
// 数据加载的三种状态：加载中、出错（带重试）、正常内容。
import { CircleAlert } from 'lucide-vue-next'
defineProps<{ loading?: boolean; error?: unknown; message?: string }>()
defineEmits<{ retry: [] }>()
</script>

<template>
  <div
    v-if="loading"
    class="flex flex-col items-center justify-center gap-4 rounded-card bg-surface px-6 py-8 shadow-inset sm:p-8"
    aria-busy="true"
    aria-live="polite"
  >
    <div class="flex items-center gap-4" aria-hidden="true">
      <span class="p-load-dot size-2.5 rounded-pill bg-blurple" />
      <span class="p-load-dot p-load-dot-2 size-2.5 rounded-pill bg-blurple" />
      <span class="p-load-dot p-load-dot-3 size-2.5 rounded-pill bg-blurple" />
    </div>
    <span class="text-sm font-medium text-muted">加载中</span>
  </div>
  <div
    v-else-if="error"
    role="alert"
    class="flex flex-col gap-4 rounded-card bg-surface p-6 shadow-extruded sm:flex-row sm:items-center sm:justify-between sm:p-8"
  >
    <div class="flex min-w-0 flex-1 items-start gap-2 sm:items-center">
      <CircleAlert class="mt-0.5 size-4 shrink-0 text-coral sm:mt-0" aria-hidden="true" />
      <span class="min-w-0 flex-1 text-sm font-medium leading-relaxed text-coral break-words">{{ message ?? '数据没有加载出来' }}</span>
    </div>
    <button
      type="button"
      class="inline-flex min-h-[44px] w-full shrink-0 cursor-pointer items-center justify-center rounded-button bg-surface px-6 py-2 text-sm font-medium text-ink shadow-extruded transition-[box-shadow,color] duration-200 ease-out hover:text-blurple hover:shadow-hover active:shadow-pressed focus-visible:outline-2 focus-visible:outline-offset-[3px] focus-visible:outline-blurple motion-reduce:transition-none sm:w-auto"
      @click="$emit('retry')"
    >
      重试
    </button>
  </div>
  <slot v-else />
</template>

<style scoped>
.p-load-dot {
  animation: p-load-breathe 1.4s ease-in-out infinite;
}

.p-load-dot-2 {
  animation-delay: 200ms;
}

.p-load-dot-3 {
  animation-delay: 400ms;
}

@keyframes p-load-breathe {
  0%, 100% {
    opacity: 0.25;
    box-shadow: 0 0 0 0 color-mix(in srgb, var(--color-blurple) 0%, transparent);
  }
  50% {
    opacity: 1;
    box-shadow: 0 0 10px 2px color-mix(in srgb, var(--color-blurple) 40%, transparent);
  }
}

@media (prefers-reduced-motion: reduce) {
  .p-load-dot {
    animation: none;
    opacity: 0.75;
    box-shadow: 0 0 8px 1px color-mix(in srgb, var(--color-blurple) 28%, transparent);
  }
}
</style>
