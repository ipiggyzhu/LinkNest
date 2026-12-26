<script setup lang="ts">
// MVP 的 Admin 只读：写操作交给 Agent 或 linknest CLI。这张卡告诉运营者该怎么做。
import { onUnmounted, ref } from 'vue'
import { Check, Copy, Terminal } from 'lucide-vue-next'

const props = defineProps<{ title: string; command: string }>()
const copied = ref(false)
let resetTimer: ReturnType<typeof setTimeout> | undefined

async function copyCommand() {
  let ok = false
  try {
    await navigator.clipboard.writeText(props.command)
    ok = true
  } catch {
    try {
      const textarea = document.createElement('textarea')
      textarea.value = props.command
      textarea.setAttribute('readonly', '')
      textarea.style.position = 'fixed'
      textarea.style.opacity = '0'
      document.body.appendChild(textarea)
      textarea.select()
      ok = document.execCommand('copy')
      document.body.removeChild(textarea)
    } catch {
      ok = false
    }
  }
  if (!ok) return
  copied.value = true
  clearTimeout(resetTimer)
  resetTimer = setTimeout(() => {
    copied.value = false
  }, 1800)
}

onUnmounted(() => {
  clearTimeout(resetTimer)
})
</script>

<template>
  <aside class="neu-hint flex flex-col gap-4 rounded-[24px] bg-surface p-6 sm:p-8">
    <div class="flex items-start gap-4">
      <div class="neu-well flex size-10 shrink-0 items-center justify-center rounded-[16px] bg-surface">
        <Terminal class="size-4 text-blurple" aria-hidden="true" />
      </div>
      <div class="flex min-w-0 flex-1 flex-col gap-2">
        <p class="text-base font-semibold text-ink">{{ title }}</p>
        <p v-if="$slots.default" class="text-sm leading-relaxed text-muted"><slot /></p>
      </div>
    </div>

    <div class="flex flex-col gap-4 sm:flex-row sm:items-stretch">
      <div class="neu-well flex min-w-0 flex-1 items-center overflow-x-auto rounded-[16px] bg-surface px-4 py-3">
        <pre class="m-0 font-mono text-sm leading-relaxed whitespace-pre text-ink"><code>{{ command }}</code></pre>
      </div>
      <button
        type="button"
        class="neu-copy-btn inline-flex min-h-[44px] shrink-0 cursor-pointer items-center justify-center gap-2 rounded-[16px] bg-surface px-4 py-3 text-sm font-medium text-ink"
        :aria-label="copied ? '已复制命令' : '复制命令'"
        @click="copyCommand"
      >
        <Check v-if="copied" class="size-4 shrink-0 text-mint" aria-hidden="true" />
        <Copy v-else class="size-4 shrink-0 text-blurple" aria-hidden="true" />
        <span aria-live="polite">{{ copied ? '已复制' : '复制' }}</span>
      </button>
    </div>
  </aside>
</template>

<style scoped>
.neu-hint {
  border: none;
  box-shadow: var(--shadow-extruded);
}

.neu-well {
  border: none;
  box-shadow: var(--shadow-inset);
}

.neu-copy-btn {
  border: none;
  box-shadow: var(--shadow-extruded);
  transition: box-shadow 200ms ease-out, color 200ms ease-out;
}

.neu-copy-btn:hover {
  box-shadow: var(--shadow-hover);
}

.neu-copy-btn:active {
  box-shadow: var(--shadow-pressed);
}

.neu-copy-btn:focus-visible {
  outline: 2px solid var(--color-blurple);
  outline-offset: 3px;
}

@media (prefers-reduced-motion: reduce) {
  .neu-copy-btn {
    transition: none;
  }
}
</style>
