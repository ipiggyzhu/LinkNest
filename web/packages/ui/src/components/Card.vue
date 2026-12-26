<script setup lang="ts">
import { computed } from 'vue'
import { cn } from '../lib/cn'

const props = defineProps<{ class?: string; as?: string }>()
const interactive = computed(() => props.as === 'a' || props.as === 'button')
</script>

<template>
  <component
    :is="props.as ?? 'div'"
    :class="
      cn(
        'rounded-card bg-surface p-6 shadow-extruded sm:p-8',
        interactive &&
          'transition-[box-shadow,transform] duration-200 ease-out hover:-translate-y-0.5 hover:shadow-hover active:translate-y-0 active:shadow-pressed focus-visible:outline-2 focus-visible:outline-offset-[3px] focus-visible:outline-blurple motion-reduce:transition-none motion-reduce:hover:translate-y-0',
        props.class,
      )
    "
  >
    <slot />
  </component>
</template>
