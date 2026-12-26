<script setup lang="ts">
// 页面标题：可选的返回链接、标题、说明，右侧放操作按钮。
import { ArrowLeft } from 'lucide-vue-next'
import type { RouteLocationRaw } from 'vue-router'

defineProps<{ title: string; lead?: string; back?: RouteLocationRaw; backLabel?: string }>()
</script>

<template>
  <div class="flex flex-col gap-4">
    <RouterLink
      v-if="back"
      :to="back"
      class="inline-flex min-h-11 items-center gap-2 self-start rounded-button bg-surface px-4 py-2 text-sm font-medium text-ink no-underline shadow-extruded transition-[box-shadow,color] duration-200 ease-out hover:text-blurple hover:shadow-hover active:shadow-pressed focus-visible:outline-2 focus-visible:outline-offset-[3px] focus-visible:outline-blurple motion-reduce:transition-none"
    >
      <ArrowLeft class="size-4 shrink-0" aria-hidden="true" />
      <span>{{ backLabel }}</span>
    </RouterLink>
    <div class="flex flex-col gap-4 sm:flex-row sm:items-end sm:justify-between sm:gap-6">
      <div class="flex min-w-0 flex-col gap-2">
        <h1 class="text-xl leading-[1.3] font-semibold tracking-tight break-words text-ink sm:text-2xl">
          <slot name="title">{{ title }}</slot>
        </h1>
        <p v-if="lead" class="text-sm leading-relaxed text-muted sm:text-base">{{ lead }}</p>
      </div>
      <div v-if="$slots.action" class="page-header-actions flex shrink-0 flex-wrap items-center gap-4">
        <slot name="action" />
      </div>
    </div>
  </div>
</template>

<style scoped>
@layer components {
  .page-header-actions :slotted(a),
  .page-header-actions :slotted(button) {
    display: inline-flex;
    min-height: 44px;
    align-items: center;
    justify-content: center;
    gap: 8px;
    border-radius: var(--radius-button);
    background-color: var(--color-surface);
    padding: 8px 16px;
    font-size: var(--text-sm);
    font-weight: var(--font-weight-medium);
    color: var(--color-ink);
    text-decoration: none;
    box-shadow: var(--shadow-extruded);
    transition: box-shadow 200ms ease-out, color 200ms ease-out;
  }

  .page-header-actions :slotted(a:hover),
  .page-header-actions :slotted(button:not(:disabled):hover) {
    box-shadow: var(--shadow-hover);
    color: var(--color-blurple);
  }

  .page-header-actions :slotted(a:active),
  .page-header-actions :slotted(button:not(:disabled):active) {
    box-shadow: var(--shadow-pressed);
  }

  .page-header-actions :slotted(a:focus-visible),
  .page-header-actions :slotted(button:focus-visible) {
    outline: 2px solid var(--color-blurple);
    outline-offset: 3px;
  }

  @media (prefers-reduced-motion: reduce) {
    .page-header-actions :slotted(a),
    .page-header-actions :slotted(button) {
      transition: none;
    }
  }
}
</style>
