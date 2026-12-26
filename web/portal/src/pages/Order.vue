<script setup lang="ts">
import { computed, ref } from 'vue'
import { useRoute } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { useQueryClient } from '@tanstack/vue-query'
import { api, errorText, fmt, type MyOrder } from '@linknest/api'
import { Alert, Badge, Button, Card, LoadState, type Tone } from '@linknest/ui'
import { CircleCheck, Loader2 } from 'lucide-vue-next'
import AppShell from '../components/AppShell.vue'
import PageHeader from '../components/PageHeader.vue'
import { useAuthed, useSubscription } from '../session'

const { t } = useI18n()
const route = useRoute()
const qc = useQueryClient()
const { serviceName } = useSubscription()
const no = computed(() => String(route.params.no))
// 从支付页跳回来时订单可能还没收到回调：待支付时每 3 秒刷新一次
const q = useAuthed(['me', 'order', no], () => api.get<{ order: MyOrder }>('/api/v1/me/orders/{id}', { params: { id: no.value } }), {
  refetchInterval: (query) => (query.state.data?.order.status === 'pending' ? 3000 : false),
})
const o = computed(() => q.data.value?.order)
const tone: Record<string, Tone> = { pending: 'idle', paid: 'ok', refunded: 'neutral', cancelled: 'neutral' }
const busy = ref('')
const error = ref('')

async function pay() {
  error.value = ''
  busy.value = 'pay'
  try {
    const r = await api.post<{ pay_url: string }>('/api/v1/me/orders/{id}:pay', { params: { id: no.value } })
    if (r.pay_url) window.location.assign(r.pay_url)
  } catch (e) {
    error.value = errorText(e)
    busy.value = ''
  }
}
async function cancel() {
  error.value = ''
  busy.value = 'cancel'
  try {
    await api.post('/api/v1/me/orders/{id}:cancel', { params: { id: no.value } })
    await q.refetch()
    qc.invalidateQueries({ queryKey: ['me'] })
  } catch (e) {
    error.value = errorText(e)
  } finally {
    busy.value = ''
  }
}
</script>

<template>
  <AppShell :service-name="serviceName">
    <LoadState :loading="q.isPending.value" :error="q.error.value" :message="q.error.value ? errorText(q.error.value) : undefined" @retry="q.refetch()">
      <div v-if="o" class="flex flex-col gap-8">
        <PageHeader :title="`${o.plan_name} ${o.period_name}`" :back="{ name: 'orders' }" :back-label="t('orders.back')">
          <template #action>
            <Badge :tone="tone[o.status]" class="rounded-pill px-3 py-1 text-xs">
              {{ t(`orders.status.${o.status}`) }}
            </Badge>
          </template>
        </PageHeader>

        <Card as="section" :aria-label="t('orders.detailAria')" class="flex flex-col gap-6 p-6 md:p-8">
          <Alert v-if="o.status === 'pending'" tone="accent" role="status">
            <span class="inline-flex items-start gap-2.5">
              <Loader2 class="mt-0.5 size-4 shrink-0 animate-spin text-blurple" aria-hidden="true" />
              <span>{{ t('orders.waiting') }} {{ t('orders.expiresIn', { time: fmt.until(o.expires_at) }) }}</span>
            </span>
          </Alert>
          <Alert v-if="o.status === 'paid'" tone="ok" role="status">
            <span class="inline-flex items-start gap-2.5">
              <CircleCheck class="mt-0.5 size-4 shrink-0 text-mint" aria-hidden="true" />
              <span>{{ o.days ? t('orders.paidNote', { days: o.days }) : t('orders.paidNoteNoDays') }}</span>
            </span>
          </Alert>

          <!-- 金额主凹槽 -->
          <div class="flex flex-col items-center gap-2 rounded-button bg-surface px-6 py-7 shadow-inset">
            <span class="text-xs font-medium tracking-[0.08em] text-muted">{{ t('buy.total') }}</span>
            <span class="text-[36px] leading-[1.15] font-semibold tracking-[-0.01em] text-ink tabular">
              {{ fmt.money(o.total) }}
            </span>
          </div>

          <!-- 订单字段明细凹槽 -->
          <dl class="flex flex-col gap-3.5 rounded-button bg-surface p-5 text-sm shadow-inset md:p-6">
            <div class="flex flex-col gap-1 sm:flex-row sm:items-baseline sm:justify-between sm:gap-6">
              <dt class="shrink-0 text-muted">{{ t('orders.tradeNo') }}</dt>
              <dd class="font-mono text-xs break-all text-ink sm:text-right">{{ o.trade_no }}</dd>
            </div>
            <div class="flex items-baseline justify-between gap-6">
              <dt class="shrink-0 text-muted">{{ t('buy.amount') }}</dt>
              <dd class="text-right font-medium text-ink tabular">{{ fmt.money(o.amount) }}</dd>
            </div>
            <div v-if="o.discount" class="flex items-baseline justify-between gap-6">
              <dt class="shrink-0 text-muted">{{ t('buy.discount') }}</dt>
              <dd class="text-right font-medium text-mint tabular">-{{ fmt.money(o.discount) }}</dd>
            </div>
            <div v-if="o.balance_used" class="flex items-baseline justify-between gap-6">
              <dt class="shrink-0 text-muted">{{ t('buy.balance') }}</dt>
              <dd class="text-right font-medium text-mint tabular">-{{ fmt.money(o.balance_used) }}</dd>
            </div>
            <div class="flex flex-col gap-1 sm:flex-row sm:items-baseline sm:justify-between sm:gap-6">
              <dt class="shrink-0 text-muted">{{ t('orders.created') }}</dt>
              <dd class="text-ink tabular sm:text-right">{{ fmt.dateTime(o.created_at) }}</dd>
            </div>
            <div v-if="o.paid_at" class="flex flex-col gap-1 sm:flex-row sm:items-baseline sm:justify-between sm:gap-6">
              <dt class="shrink-0 text-muted">{{ t('orders.paidAt') }}</dt>
              <dd class="text-ink tabular sm:text-right">{{ fmt.dateTime(o.paid_at) }}</dd>
            </div>
            <div v-if="o.status === 'refunded'" class="flex flex-col gap-1 sm:flex-row sm:items-baseline sm:justify-between sm:gap-6">
              <dt class="shrink-0 text-muted">{{ t('orders.status.refunded') }}</dt>
              <dd class="text-ink tabular sm:text-right">{{ t('orders.refunded', { amount: fmt.money(o.refund_amount) }) }}</dd>
            </div>
          </dl>

          <Alert v-if="error">{{ error }}</Alert>

          <div v-if="o.status === 'pending'" class="flex flex-wrap gap-4 pt-2">
            <Button variant="primary" class="min-h-11 max-sm:flex-1" :loading="busy === 'pay'" :disabled="!!busy" @click="pay">
              {{ t('orders.pay') }}
            </Button>
            <Button class="min-h-11 text-coral! max-sm:flex-1" :loading="busy === 'cancel'" :disabled="!!busy" @click="cancel">
              {{ t('orders.cancel') }}
            </Button>
          </div>

          <RouterLink
            v-if="o.status === 'paid'"
            :to="{ name: 'home' }"
            class="inline-flex min-h-11 items-center justify-center self-start rounded-button bg-blurple px-6 py-3 text-sm font-medium text-on-accent no-underline shadow-extruded transition-[box-shadow,background-color] duration-200 ease-out hover:bg-accent-strong hover:text-on-accent hover:shadow-hover active:shadow-pressed focus-visible:outline-2 focus-visible:outline-offset-[3px] focus-visible:outline-blurple max-sm:w-full"
          >
            {{ t('resetLink.backHome') }}
          </RouterLink>
        </Card>
      </div>
    </LoadState>
  </AppShell>
</template>
