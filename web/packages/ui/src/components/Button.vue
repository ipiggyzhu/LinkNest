<script setup lang="ts">
import { computed } from 'vue'
import { cva, type VariantProps } from 'class-variance-authority'
import { cn } from '../lib/cn'

const button = cva(
  'inline-flex cursor-pointer items-center justify-center gap-2 rounded-button border-0 font-medium whitespace-nowrap transition-[box-shadow,color,background-color,opacity] duration-200 ease-out motion-reduce:transition-none focus-visible:outline-2 focus-visible:outline-offset-[3px] focus-visible:outline-blurple disabled:cursor-not-allowed disabled:opacity-65 [&_svg]:size-4 [&_svg]:shrink-0',
  {
    variants: {
      variant: {
        primary:
          'nm-btn-primary bg-blurple text-on-accent shadow-extruded enabled:hover:shadow-hover disabled:shadow-hover',
        secondary:
          'bg-surface text-ink shadow-extruded enabled:hover:shadow-hover enabled:active:shadow-pressed disabled:shadow-hover',
        danger:
          'bg-surface text-coral shadow-extruded enabled:hover:shadow-hover enabled:active:shadow-pressed disabled:shadow-hover',
        ghost:
          'bg-transparent text-muted enabled:hover:bg-surface enabled:hover:text-ink enabled:hover:shadow-hover enabled:active:bg-surface enabled:active:shadow-pressed',
      },
      size: {
        md: 'min-h-11 px-4 text-sm',
        sm: 'min-h-11 px-4 text-xs sm:min-h-9 sm:px-3',
        lg: 'min-h-12 px-6 text-base',
        icon: 'size-11 p-0 sm:size-10',
      },
      block: { true: 'w-full' },
    },
    defaultVariants: { variant: 'secondary', size: 'md' },
  },
)

type Props = VariantProps<typeof button>
const props = withDefaults(
  defineProps<{
    variant?: Props['variant']
    size?: Props['size']
    block?: boolean
    loading?: boolean
    disabled?: boolean
    type?: 'button' | 'submit'
    class?: string
  }>(),
  { type: 'button' },
)
const classes = computed(() => cn(button({ variant: props.variant, size: props.size, block: props.block }), props.class))
</script>

<template>
  <button :type="type" :class="classes" :disabled="disabled || loading" :aria-busy="loading || undefined">
    <svg
      v-if="loading"
      class="size-4 animate-spin motion-reduce:animate-none"
      viewBox="0 0 24 24"
      fill="none"
      aria-hidden="true"
    >
      <circle cx="12" cy="12" r="9" stroke="currentColor" stroke-width="2.5" stroke-opacity="0.25" />
      <path d="M21 12a9 9 0 0 0-9-9" stroke="currentColor" stroke-width="2.5" stroke-linecap="round" />
    </svg>
    <slot />
  </button>
</template>

<style scoped>
.nm-btn-primary:enabled:active {
  box-shadow:
    inset 4px 4px 8px color-mix(in srgb, var(--color-blurple) 55%, var(--color-ink)),
    inset -4px -4px 8px color-mix(in srgb, var(--color-blurple) 65%, var(--color-shadow-light));
}
</style>
