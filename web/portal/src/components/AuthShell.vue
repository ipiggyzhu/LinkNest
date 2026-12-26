<script setup lang="ts">
// 登录前的页面：同色基底居中凸起大卡，宽屏展示品牌与卖点，手机端专注表单。底部客服联系方式。
import { useI18n } from 'vue-i18n'
import { ArrowLeft, Gauge, QrCode, ShieldCheck } from 'lucide-vue-next'
import Brand from './Brand.vue'
import { serviceNameFallback, supportContact } from '../session'

defineProps<{ back?: boolean; help?: string }>()
const { t } = useI18n()
const points = [
  { icon: Gauge, key: 'usage' },
  { icon: QrCode, key: 'import' },
  { icon: ShieldCheck, key: 'secure' },
] as const
</script>

<template>
  <div class="flex min-h-dvh w-full flex-col items-center justify-center overflow-x-clip bg-surface px-4 py-8 text-ink sm:px-6 sm:py-12">
    <div
      class="w-full max-w-[460px] rounded-card bg-surface p-6 shadow-extruded sm:p-8 lg:grid lg:max-w-[960px] lg:grid-cols-[minmax(0,5fr)_minmax(0,6fr)] lg:items-center lg:gap-12 lg:p-12"
    >
      <!-- 宽屏品牌与特性说明：同色基底与凹陷图标承载层次 -->
      <aside class="hidden lg:flex lg:flex-col lg:justify-center lg:gap-10">
        <Brand :name="serviceNameFallback" />
        <div class="flex flex-col gap-8">
          <p class="text-2xl leading-[1.3] font-semibold tracking-tight text-ink">
            {{ t('auth.tagline') }}
          </p>
          <ul class="flex flex-col gap-6">
            <li v-for="p in points" :key="p.key" class="flex items-start gap-4">
              <span
                class="inline-flex size-12 shrink-0 items-center justify-center rounded-button bg-surface text-blurple shadow-inset"
              >
                <component :is="p.icon" class="size-5" aria-hidden="true" />
              </span>
              <span class="flex min-w-0 flex-col gap-1">
                <span class="text-base leading-snug font-semibold text-ink">{{ t(`auth.points.${p.key}.title`) }}</span>
                <span class="text-sm leading-relaxed text-muted">{{ t(`auth.points.${p.key}.text`) }}</span>
              </span>
            </li>
          </ul>
        </div>
      </aside>

      <div class="flex min-w-0 flex-col gap-8">
        <RouterLink
          v-if="back"
          :to="{ name: 'login' }"
          class="inline-flex min-h-11 items-center gap-2 self-start rounded-button bg-surface px-4 py-2 text-sm font-medium text-ink no-underline shadow-extruded transition-[box-shadow,color] duration-200 ease-out hover:text-blurple hover:shadow-hover active:shadow-pressed focus-visible:outline-2 focus-visible:outline-offset-[3px] focus-visible:outline-blurple motion-reduce:transition-none"
        >
          <ArrowLeft class="size-4 shrink-0" aria-hidden="true" />
          <span>{{ t('common.back') }}</span>
        </RouterLink>
        <Brand v-else :name="serviceNameFallback" class="lg:hidden" />

        <main class="flex flex-col gap-6">
          <slot />
        </main>
      </div>
    </div>

    <p v-if="supportContact" class="mt-8 max-w-[460px] text-center text-xs leading-relaxed text-muted sm:text-sm">
      {{ help ?? t('common.support', { contact: supportContact }) }}
    </p>
  </div>
</template>
