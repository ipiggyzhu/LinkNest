<script setup lang="ts">
// 命令、change_id 这类需要原样复制的内容；带复制按钮。
import { onBeforeUnmount, ref } from 'vue'
import { Check, Copy } from 'lucide-vue-next'
const props = defineProps<{ text: string; block?: boolean }>()
const copied = ref(false)
let resetTimer: ReturnType<typeof setTimeout> | undefined

async function copy() {
  await navigator.clipboard.writeText(props.text)
  copied.value = true
  if (resetTimer) clearTimeout(resetTimer)
  resetTimer = setTimeout(() => {
    copied.value = false
    resetTimer = undefined
  }, 1600)
}

onBeforeUnmount(() => {
  if (resetTimer) clearTimeout(resetTimer)
})
</script>

<template>
  <div v-if="block" class="flex min-w-0 max-w-full flex-col gap-4 sm:flex-row sm:items-start">
    <pre class="min-w-0 flex-1 overflow-x-auto rounded-input bg-surface p-4 font-mono text-sm leading-relaxed text-ink tabular shadow-inset whitespace-pre-wrap break-all">{{ text }}</pre>
    <button
      type="button"
      class="inline-flex min-h-[44px] w-full shrink-0 cursor-pointer items-center justify-center gap-2 rounded-button bg-surface px-4 py-2 text-sm font-medium text-ink shadow-extruded transition-[box-shadow,color] duration-200 ease-out hover:text-blurple hover:shadow-hover active:shadow-pressed focus-visible:outline-2 focus-visible:outline-offset-[3px] focus-visible:outline-blurple motion-reduce:transition-none sm:w-auto"
      @click="copy"
    >
      <component :is="copied ? Check : Copy" :class="['size-4 shrink-0', copied ? 'text-mint' : '']" aria-hidden="true" />
      <span class="whitespace-nowrap">{{ copied ? '已复制' : '复制' }}</span>
    </button>
  </div>
  <code v-else class="inline-block max-w-full rounded-input bg-surface px-2 py-0.5 align-baseline font-mono text-xs leading-normal text-ink tabular shadow-pressed break-all">{{ text }}</code>
</template>
