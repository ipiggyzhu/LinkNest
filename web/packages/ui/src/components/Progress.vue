<script setup lang="ts">
import { computed } from 'vue'
const props = defineProps<{ value: number; max: number; label: string; valueText?: string }>()
const pct = computed(() =>
  Number.isFinite(props.max) && props.max > 0 && Number.isFinite(props.value)
    ? Math.min(100, Math.max(0, (props.value / props.max) * 100))
    : 0,
)
const tone = computed(() => (pct.value >= 100 ? 'bg-mint' : 'bg-blurple'))
const displayText = computed(() => (props.valueText?.trim() ? props.valueText : `${Math.round(pct.value)}%`))
</script>

<template>
  <div class="flex min-w-0 max-w-full flex-wrap items-center gap-x-4 gap-y-2">
    <div
      role="progressbar"
      :aria-label="label"
      :aria-valuemin="0"
      :aria-valuemax="max"
      :aria-valuenow="value"
      :aria-valuetext="valueText"
      class="h-4 min-w-[96px] flex-1 overflow-hidden rounded-pill bg-surface p-[3px] shadow-pressed"
    >
      <div
        :class="['h-full rounded-pill transition-[width,background-color] duration-200 ease-out motion-reduce:transition-none', tone]"
        :style="{ width: pct + '%' }"
      />
    </div>
    <span class="max-w-full text-xs font-medium leading-normal text-ink tabular break-words">
      {{ displayText }}
    </span>
  </div>
</template>
