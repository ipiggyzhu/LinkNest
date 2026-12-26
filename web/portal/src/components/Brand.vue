<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'

const props = defineProps<{ name: string; invert?: boolean }>()
const { t } = useI18n()
const label = computed(() => props.name || t('brand.fallback'))
const initial = computed(() => (props.name ? [...props.name][0]!.toUpperCase() : 'S'))
</script>

<template>
  <div class="inline-flex min-w-0 items-center gap-4">
    <span
      aria-hidden="true"
      class="inline-flex size-10 shrink-0 items-center justify-center rounded-full bg-surface shadow-extruded"
    >
      <span
        class="inline-flex size-7 items-center justify-center rounded-full bg-surface text-sm leading-none font-semibold text-blurple shadow-pressed"
      >{{ initial }}</span>
    </span>
    <span class="truncate text-base leading-snug font-semibold tracking-tight text-ink">{{ label }}</span>
  </div>
</template>
