<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { api, errorText, fmt, type List, type MyOrder } from '@linknest/api'
import { Badge, Card, Empty, LoadState, type Tone } from '@linknest/ui'
import { ChevronRight, ReceiptText } from 'lucide-vue-next'
import AppShell from '../components/AppShell.vue'
import PageHeader from '../components/PageHeader.vue'
import { useAuthed, usePortalConfig, useSubscription } from '../session'

const { t } = useI18n()
const { serviceName } = useSubscription()
const config = usePortalConfig()
const orders = useAuthed(['me', 'orders'], () => api.get<List<MyOrder>>('/api/v1/me/orders'))
const tone: Record<string, Tone> = { pending: 'idle', paid: 'ok', refunded: 'neutral', cancelled: 'neutral' }
</script>

<template>
  <AppShell :service-name="serviceName">
    <div class="flex flex-col gap-8">
      <PageHeader :title="t('orders.title')" />
      <LoadState :loading="orders.isPending.value" :error="orders.error.value" :message="orders.error.value ? errorText(orders.error.value) : undefined" @retry="orders.refetch()">
        <ul v-if="(orders.data.value?.items ?? []).length > 0" class="flex flex-col gap-8">
          <li v-for="o in orders.data.value?.items ?? []" :key="o.trade_no">
            <RouterLink
              :to="{ name: 'order', params: { no: o.trade_no } }"
              class="group flex min-h-20 flex-col gap-4 rounded-card bg-surface p-6 text-ink no-underline shadow-extruded transition-[box-shadow,transform,color] duration-200 ease-out hover:-translate-y-0.5 hover:text-ink hover:shadow-hover active:translate-y-0 active:shadow-pressed focus-visible:outline-2 focus-visible:outline-offset-[3px] focus-visible:outline-blurple sm:flex-row sm:items-center md:p-8"
            >
              <span class="flex min-w-0 flex-1 items-start gap-4 sm:items-center">
                <span class="inline-flex size-12 shrink-0 items-center justify-center rounded-button bg-surface text-blurple shadow-inset">
                  <ReceiptText class="size-5" aria-hidden="true" />
                </span>
                <span class="flex min-w-0 flex-1 flex-col gap-1">
                  <span class="text-base leading-snug font-semibold break-words text-ink">
                    {{ o.plan_name }} {{ o.period_name }}
                  </span>
                  <span class="text-xs text-muted tabular">{{ fmt.dateTime(o.created_at) }}</span>
                </span>
              </span>
              <span class="flex shrink-0 items-center justify-between gap-4 sm:justify-end">
                <span class="flex flex-row items-center gap-3 sm:flex-col sm:items-end sm:gap-1.5">
                  <span class="text-[20px] leading-snug font-semibold text-ink tabular">{{ fmt.money(o.total) }}</span>
                  <Badge :tone="tone[o.status]" class="rounded-pill">{{ t(`orders.status.${o.status}`) }}</Badge>
                </span>
                <ChevronRight
                  class="size-5 shrink-0 text-muted transition-[transform,color] duration-200 ease-out group-hover:translate-x-0.5 group-hover:text-blurple"
                  aria-hidden="true"
                />
              </span>
            </RouterLink>
          </li>
        </ul>
        <Card v-else class="p-6 md:p-8">
          <Empty :title="t('orders.none')">
            <RouterLink
              v-if="config.data.value?.payment"
              :to="{ name: 'buy' }"
              class="mt-2 inline-flex min-h-11 items-center justify-center rounded-button bg-blurple px-6 py-3 text-sm font-medium text-on-accent no-underline shadow-extruded transition-[box-shadow,background-color] duration-200 ease-out hover:bg-accent-strong hover:text-on-accent hover:shadow-hover active:shadow-pressed focus-visible:outline-2 focus-visible:outline-offset-[3px] focus-visible:outline-blurple"
            >
              {{ t('orders.goBuy') }}
            </RouterLink>
          </Empty>
        </Card>
      </LoadState>
    </div>
  </AppShell>
</template>
