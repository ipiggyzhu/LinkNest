<script setup lang="ts">
// 单一序列的按天柱状图：blurple 主色 + mint 峰值指示 + 中灰非激活态，同色基底凹陷槽无边框，悬停/聚焦/点按显示当天数值。
// 只有一个序列，所以没有图例，标题说明是什么；同一份数据另有表格视图。
import { computed, ref } from 'vue'

const props = defineProps<{ label: string; points: { day: string; value: number }[]; format: (v: number) => string }>()
const max = computed(() => Math.max(1, ...props.points.map((p) => p.value)))
const hasPositive = computed(() => props.points.some((p) => p.value > 0))
const hover = ref<number | null>(null)
const ticks = computed(() => {
  const n = props.points.length
  if (n === 0) return []
  return [0, Math.floor((n - 1) / 2), n - 1].filter((v, i, a) => a.indexOf(v) === i)
})
const active = computed(() => (hover.value === null ? null : props.points[hover.value]))

function barColor(value: number, index: number) {
  const isPeak = hasPositive.value && value === max.value
  if (hover.value !== null) {
    if (hover.value !== index) return 'bg-muted/45'
    return isPeak ? 'bg-mint' : 'bg-blurple'
  }
  return isPeak ? 'bg-mint' : 'bg-blurple'
}
</script>

<template>
  <figure class="flex min-w-0 flex-col gap-4">
    <figcaption class="sr-only">{{ label }}</figcaption>

    <div class="flex min-h-8 flex-wrap items-center justify-between gap-2">
      <div v-if="active" class="nm-pill inline-flex items-center gap-2 rounded-full bg-surface px-4 py-2 text-xs" aria-live="polite">
        <span class="text-muted tabular whitespace-nowrap">{{ active.day }}</span>
        <span class="font-semibold text-blurple tabular whitespace-nowrap">{{ format(active.value) }}</span>
      </div>
      <p v-else class="text-xs text-muted">悬停或点按柱条查看每日数值</p>

      <p class="inline-flex items-center gap-2 text-xs font-medium text-muted tabular whitespace-nowrap" aria-hidden="true">
        <span class="size-2 shrink-0 rounded-full bg-mint" />
        最高 {{ format(max) }}
      </p>
    </div>

    <div class="nm-chart-well rounded-[24px] bg-surface p-4 sm:p-6">
      <div
        v-if="points.length > 0"
        class="flex h-44 items-end gap-1 pt-2"
        role="img"
        :aria-label="label"
        @mouseleave="hover = null"
      >
        <div
          v-for="(p, i) in points"
          :key="p.day"
          class="nm-bar-slot relative flex h-full min-w-[4px] flex-1 cursor-pointer items-end rounded-t-[6px]"
          tabindex="0"
          :aria-label="`${p.day}：${format(p.value)}`"
          @mouseenter="hover = i"
          @focus="hover = i"
          @blur="hover = null"
          @click="hover = i"
        >
          <div
            :class="[
              'w-full rounded-t-[6px] rounded-b-[2px] transition-[background-color,height] duration-200 ease-out',
              barColor(p.value, i),
            ]"
            :style="{ height: p.value > 0 ? `max(4px, ${(p.value / max) * 100}%)` : '0' }"
          />
        </div>
      </div>
      <div v-else class="flex h-44 items-center justify-center text-sm text-muted">
        暂无统计数据
      </div>
    </div>

    <div v-if="ticks.length > 0" class="flex justify-between px-2 text-xs font-medium text-muted tabular" aria-hidden="true">
      <span v-for="t in ticks" :key="t" class="whitespace-nowrap">{{ points[t]?.day.slice(5) }}</span>
    </div>
  </figure>
</template>

<style scoped>
.nm-chart-well {
  box-shadow: var(--shadow-inset);
}

.nm-pill {
  box-shadow: var(--shadow-hover);
}

.nm-bar-slot:focus-visible {
  outline: 2px solid var(--color-blurple);
  outline-offset: 3px;
}
</style>
