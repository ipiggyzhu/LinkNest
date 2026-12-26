<script setup lang="ts">
withDefaults(defineProps<{ tone?: 'bad' | 'warn' | 'ok' | 'accent' }>(), { tone: 'bad' })

const tones = {
  bad: { icon: 'text-coral', text: 'alert-bad' },
  warn: { icon: 'text-warn', text: 'text-warn' },
  ok: { icon: 'text-mint', text: 'alert-ok' },
  accent: { icon: 'text-blurple', text: 'text-accent-strong' },
} as const
</script>

<template>
  <div
    :role="tone === 'bad' ? 'alert' : 'status'"
    class="flex min-w-0 items-start gap-4 rounded-card bg-surface px-4 py-4 shadow-extruded sm:px-6"
  >
    <span
      :class="['inline-flex size-8 shrink-0 items-center justify-center rounded-pill bg-surface shadow-pressed', tones[tone].icon]"
      aria-hidden="true"
    >
      <svg
        v-if="tone === 'bad'"
        class="size-4"
        viewBox="0 0 24 24"
        fill="none"
        stroke="currentColor"
        stroke-width="1.75"
        stroke-linecap="round"
        stroke-linejoin="round"
      >
        <circle cx="12" cy="12" r="9" />
        <path d="M12 8v4" />
        <path d="M12 16h.01" />
      </svg>
      <svg
        v-else-if="tone === 'warn'"
        class="size-4"
        viewBox="0 0 24 24"
        fill="none"
        stroke="currentColor"
        stroke-width="1.75"
        stroke-linecap="round"
        stroke-linejoin="round"
      >
        <path d="M10.29 3.86 1.82 18a2 2 0 0 0 1.71 3h16.94a2 2 0 0 0 1.71-3L13.71 3.86a2 2 0 0 0-3.42 0Z" />
        <path d="M12 9v4" />
        <path d="M12 17h.01" />
      </svg>
      <svg
        v-else-if="tone === 'ok'"
        class="size-4"
        viewBox="0 0 24 24"
        fill="none"
        stroke="currentColor"
        stroke-width="1.75"
        stroke-linecap="round"
        stroke-linejoin="round"
      >
        <circle cx="12" cy="12" r="9" />
        <path d="m9 12 2 2 4-4" />
      </svg>
      <svg
        v-else
        class="size-4"
        viewBox="0 0 24 24"
        fill="none"
        stroke="currentColor"
        stroke-width="1.75"
        stroke-linecap="round"
        stroke-linejoin="round"
      >
        <circle cx="12" cy="12" r="9" />
        <path d="M12 16v-4" />
        <path d="M12 8h.01" />
      </svg>
    </span>
    <div :class="['min-w-0 flex-1 py-1 text-sm font-medium leading-relaxed break-words', tones[tone].text]">
      <slot />
    </div>
  </div>
</template>

<style scoped>
.alert-bad {
  color: color-mix(in srgb, var(--color-coral) 44%, var(--color-ink));
}

.alert-ok {
  color: color-mix(in srgb, var(--color-mint) 28%, var(--color-ink));
}
</style>
