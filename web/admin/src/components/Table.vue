<script setup lang="ts">
// 表格外壳：新拟物凸起卡片、窄屏横向滚动。表头和行由调用方写。
defineProps<{ minWidth?: number; label?: string }>()
</script>

<template>
  <div class="w-full max-w-full rounded-card bg-surface p-4 shadow-extruded sm:p-6 lg:p-8">
    <div class="w-full overflow-x-auto overscroll-x-contain">
      <table
        :aria-label="label"
        class="w-full border-separate border-spacing-x-0 border-spacing-y-2 text-sm text-ink [&_td]:border-0 [&_td]:px-4 [&_td]:py-4 [&_td]:align-middle [&_td]:tabular-nums [&_td.tabular]:overflow-visible [&_td.tabular]:whitespace-nowrap [&_td.tabular]:text-clip [&_td.tabular-nums]:overflow-visible [&_td.tabular-nums]:whitespace-nowrap [&_td.tabular-nums]:text-clip [&_td.text-right]:overflow-visible [&_td.text-right]:whitespace-nowrap [&_td.text-right]:text-clip [&_td_.tabular]:overflow-visible [&_td_.tabular]:whitespace-nowrap [&_td_.tabular]:text-clip [&_td_.tabular-nums]:overflow-visible [&_td_.tabular-nums]:whitespace-nowrap [&_td_.tabular-nums]:text-clip [&_td_a]:font-medium [&_td_a]:text-ink [&_td_a]:no-underline [&_td_a]:transition-colors [&_td_a]:duration-200 [&_td_a]:ease-out [&_td_a:focus-visible]:rounded-sm [&_td_a:focus-visible]:outline-2 [&_td_a:focus-visible]:outline-offset-[3px] [&_td_a:focus-visible]:outline-blurple [&_td_a:hover]:text-blurple [&_th]:border-0 [&_th]:px-4 [&_th]:pt-2 [&_th]:pb-4 [&_th]:text-xs [&_th]:leading-[1.4] [&_th]:font-medium [&_th]:tracking-[0.08em] [&_th]:whitespace-nowrap [&_th]:text-muted [&_th]:uppercase [&_th:not(.text-right):not(.text-center)]:text-left"
        :style="{ minWidth: (minWidth ?? 640) + 'px' }"
      >
        <slot />
      </table>
    </div>
  </div>
</template>
