<script setup lang="ts">
// 状态标签。状态除颜色外始终带文字。
export type Tone = 'ok' | 'warn' | 'bad' | 'idle' | 'accent' | 'neutral'
withDefaults(defineProps<{ tone?: Tone }>(), { tone: 'neutral' })
const tones: Record<Tone, { text: string; dot?: string }> = {
  ok: { text: 'text-ink', dot: 'bg-mint' },
  warn: { text: 'text-ink', dot: 'bg-ink' },
  bad: { text: 'text-ink', dot: 'bg-coral' },
  idle: { text: 'text-muted', dot: 'bg-muted/70' },
  accent: { text: 'text-blurple', dot: 'bg-blurple' },
  neutral: { text: 'text-muted' },
}
</script>

<template>
  <span
    :class="[
      'inline-flex items-center gap-1.5 rounded-pill bg-surface px-3 py-1 text-xs leading-4 font-medium whitespace-nowrap shadow-xs',
      tones[tone].text,
    ]"
  >
    <span v-if="tones[tone].dot" :class="['size-2 shrink-0 rounded-full', tones[tone].dot]" aria-hidden="true" />
    <slot />
  </span>
</template>
