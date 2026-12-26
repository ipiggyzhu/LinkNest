<script setup lang="ts">
import { useSlots } from 'vue'

defineProps<{ title: string; lead?: string }>()
const slots = useSlots()
</script>

<template>
  <header class="flex flex-wrap items-end justify-between gap-x-8 gap-y-4">
    <div class="flex min-w-0 flex-1 flex-col gap-2">
      <div
        v-if="slots.crumbs"
        class="flex flex-wrap items-center gap-2 text-xs leading-[1.4] font-medium tracking-[0.08em] text-muted uppercase empty:hidden [&_a]:text-muted [&_a]:no-underline [&_a]:transition-colors [&_a]:duration-200 [&_a]:ease-out [&_a:focus-visible]:rounded-sm [&_a:focus-visible]:outline-2 [&_a:focus-visible]:outline-offset-[3px] [&_a:focus-visible]:outline-blurple [&_a:hover]:text-blurple"
      >
        <slot name="crumbs" />
      </div>
      <h1 class="text-2xl leading-[1.3] font-semibold tracking-[-0.01em] text-ink">
        {{ title }}
      </h1>
      <p
        v-if="lead"
        class="max-w-3xl text-lg leading-[1.4] font-medium text-muted"
      >
        {{ lead }}
      </p>
    </div>

    <div
      v-if="slots.default"
      class="flex max-w-full shrink-0 flex-wrap items-center gap-4 empty:hidden [&_a]:inline-flex [&_a]:min-h-11 [&_a]:items-center [&_a]:justify-center [&_a]:border-0 [&_a]:shadow-extruded [&_a]:transition-[box-shadow,color,transform] [&_a]:duration-200 [&_a]:ease-out [&_a]:motion-reduce:transition-none [&_a:not(.rounded-pill)]:rounded-button [&_a:active]:shadow-pressed [&_a:focus-visible]:outline-2 [&_a:focus-visible]:outline-offset-[3px] [&_a:focus-visible]:outline-blurple [&_a:hover]:shadow-hover [&_a[aria-current=page]]:shadow-inset [&_button:not([role=tab]):not([role=radio])]:min-h-11 [&_button:not([role=tab]):not([role=radio])]:border-0 [&_button:not([role=tab]):not([role=radio])]:shadow-extruded [&_button:not([role=tab]):not([role=radio])]:transition-[box-shadow,color,transform] [&_button:not([role=tab]):not([role=radio])]:duration-200 [&_button:not([role=tab]):not([role=radio])]:ease-out [&_button:not([role=tab]):not([role=radio])]:motion-reduce:transition-none [&_button:not([role=tab]):not([role=radio]):not(.rounded-pill)]:rounded-button [&_button:not([role=tab]):not([role=radio]):focus-visible]:outline-2 [&_button:not([role=tab]):not([role=radio]):focus-visible]:outline-offset-[3px] [&_button:not([role=tab]):not([role=radio]):focus-visible]:outline-blurple [&_button:not([role=tab]):not([role=radio]):not(:disabled):active]:shadow-pressed [&_button:not([role=tab]):not([role=radio]):not(:disabled):hover]:shadow-hover [&_button:not([role=tab]):not([role=radio])[aria-current=page]]:shadow-inset [&_button:not([role=tab]):not([role=radio])[aria-pressed=true]]:shadow-inset [&_button:not([role=tab]):not([role=radio])[aria-selected=true]]:shadow-inset"
    >
      <slot />
    </div>
  </header>
</template>
