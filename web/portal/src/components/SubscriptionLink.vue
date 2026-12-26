<script setup lang="ts">
import { onBeforeUnmount, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import QRCode from 'qrcode'
import { Check, Copy, QrCode } from 'lucide-vue-next'
import { fmt } from '@linknest/api'

const props = defineProps<{ url: string; noQr?: boolean }>()
const { t } = useI18n()
const copied = ref(false)
const showQr = ref(false)
const qrSrc = ref('')
let copiedTimer: ReturnType<typeof setTimeout> | undefined

async function copy() {
  await navigator.clipboard.writeText(props.url)
  copied.value = true
  clearTimeout(copiedTimer)
  copiedTimer = setTimeout(() => (copied.value = false), 1600)
}

onBeforeUnmount(() => clearTimeout(copiedTimer))

// 二维码与基底同色背景配深灰码点，兼顾材质统一与扫码识别率
watch(
  [showQr, () => props.url],
  async ([open]) => {
    if (open) qrSrc.value = await QRCode.toDataURL(props.url, { margin: 2, width: 360, color: { dark: '#3d4451', light: '#e0e5ec' } })
  },
  { immediate: true },
)
</script>

<template>
  <div class="flex flex-col gap-4">
    <div class="rounded-input bg-surface p-4 shadow-inset">
      <code class="block font-mono text-sm leading-relaxed break-all whitespace-normal text-ink select-all">{{ fmt.maskToken(url) }}</code>
    </div>

    <div class="flex flex-wrap items-center gap-4">
      <button
        type="button"
        :class="[
          'inline-flex min-h-11 flex-1 items-center justify-center gap-2 rounded-button bg-surface px-4 py-2 text-sm font-medium transition-[box-shadow,color] duration-200 ease-out focus-visible:outline-2 focus-visible:outline-offset-[3px] focus-visible:outline-blurple motion-reduce:transition-none sm:flex-none sm:px-6',
          copied
            ? 'text-ink shadow-inset'
            : 'text-blurple shadow-extruded hover:shadow-hover active:shadow-pressed',
        ]"
        @click="copy"
      >
        <component :is="copied ? Check : Copy" :class="['size-4 shrink-0', copied ? 'text-mint' : 'text-blurple']" aria-hidden="true" />
        <span>{{ copied ? t('common.copied') : t('common.copy') }}</span>
      </button>

      <button
        v-if="!noQr"
        type="button"
        :aria-expanded="showQr"
        :class="[
          'inline-flex min-h-11 flex-1 items-center justify-center gap-2 rounded-button bg-surface px-4 py-2 text-sm font-medium transition-[box-shadow,color] duration-200 ease-out focus-visible:outline-2 focus-visible:outline-offset-[3px] focus-visible:outline-blurple motion-reduce:transition-none sm:flex-none sm:px-6',
          showQr
            ? 'text-blurple shadow-inset'
            : 'text-ink shadow-extruded hover:text-blurple hover:shadow-hover active:shadow-pressed',
        ]"
        @click="showQr = !showQr"
      >
        <QrCode class="size-4 shrink-0" aria-hidden="true" />
        <span>{{ showQr ? t('home.hideQr') : t('home.showQr') }}</span>
      </button>
    </div>

    <span class="sr-only" aria-live="polite">{{ copied ? t('common.copied') : '' }}</span>

    <div v-if="showQr && qrSrc" class="flex flex-col items-center gap-4 rounded-card bg-surface p-4 shadow-inset sm:p-6">
      <div class="rounded-button bg-surface p-4 shadow-extruded">
        <img :src="qrSrc" :alt="t('home.qrHint')" class="block size-44 rounded-lg sm:size-52" />
      </div>
      <span class="text-center text-sm leading-relaxed text-muted">{{ t('home.qrHint') }}</span>
    </div>
  </div>
</template>
