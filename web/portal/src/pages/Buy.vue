<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { api, errorText, fmt, type MyOrder, type MyPlans, type Quote } from '@linknest/api'
import { Alert, Badge, Button, Card, Empty, LoadState } from '@linknest/ui'
import { Check, ChevronDown, Gauge, Lock, MonitorSmartphone, TicketPercent, Zap } from 'lucide-vue-next'
import AppShell from '../components/AppShell.vue'
import { useAuthed, useSubscription } from '../session'

const { t } = useI18n()
const router = useRouter()
const { serviceName } = useSubscription()
const plans = useAuthed(['me', 'plans'], () => api.get<MyPlans>('/api/v1/me/plans'))

const plan = ref('')
const period = ref('')
const coupon = ref('')
const appliedCoupon = ref('')
const useBalance = ref(true)
const method = ref('')
const quote = ref<Quote>()
const quoteError = ref('')
const busy = ref(false)
const error = ref('')

// 默认选当前套餐（续费），否则第一个
watch(
  () => plans.data.value,
  (d) => {
    if (!d || plan.value) return
    const cur = d.items.find((p) => p.current) ?? d.items[0]
    if (cur) {
      plan.value = cur.code
      period.value = cur.prices.find((p) => p.period !== 'reset_traffic')?.period ?? cur.prices[0]?.period ?? ''
    }
    method.value = d.methods[0]?.code ?? ''
  },
  { immediate: true },
)
const selected = computed(() => plans.data.value?.items.find((p) => p.code === plan.value))
// 「起」价不算流量重置包，它不是一个可以单独购买的套餐周期
const fromPrice = (prices: { period: string; price: number }[]) => {
  const own = prices.filter((x) => x.period !== 'reset_traffic')
  return Math.min(...(own.length ? own : prices).map((x) => x.price))
}
function pick(code: string) {
  plan.value = code
  const p = plans.data.value?.items.find((x) => x.code === code)
  if (p && !p.prices.some((x) => x.period === period.value)) period.value = p.prices[0]?.period ?? ''
}

// 价格以服务端试算为准：优惠码、余额抵扣、灰度价格都在服务端算
let seq = 0
async function refresh() {
  if (!plan.value || !period.value) return
  const n = ++seq
  quoteError.value = ''
  try {
    const q = await api.post<Quote>('/api/v1/me/orders:quote', { body: { plan: plan.value, period: period.value, coupon: appliedCoupon.value, use_balance: useBalance.value } })
    if (n === seq) quote.value = q
  } catch (e) {
    if (n !== seq) return
    quote.value = undefined
    quoteError.value = errorText(e)
    if (appliedCoupon.value) appliedCoupon.value = ''
  }
}
watch([plan, period, appliedCoupon, useBalance], refresh)
watch(() => plans.data.value, refresh)

async function submit() {
  error.value = ''
  busy.value = true
  try {
    const r = await api.post<{ order: MyOrder; pay_url: string }>('/api/v1/me/orders', {
      body: { plan: plan.value, period: period.value, coupon: appliedCoupon.value, use_balance: useBalance.value, method: method.value },
    })
    if (r.pay_url) window.location.assign(r.pay_url)
    else router.push({ name: 'order', params: { no: r.order.trade_no } })
  } catch (e) {
    error.value = errorText(e)
    busy.value = false
  }
}
</script>


<template>
  <AppShell :service-name="serviceName" wide>
    <div class="flex flex-col gap-8">
      <header class="flex flex-col gap-2">
        <h1 class="text-[28px] leading-[1.25] font-semibold tracking-[-0.01em] text-ink md:text-[36px] md:leading-[1.15]">
          {{ t('buy.title') }}
        </h1>
        <p class="text-base text-muted">{{ t('buy.lead') }}</p>
      </header>

      <LoadState :loading="plans.isPending.value" :error="plans.error.value" :message="plans.error.value ? errorText(plans.error.value) : undefined" @retry="plans.refetch()">
        <template v-if="plans.data.value">
          <div class="flex flex-col gap-8">
            <Alert v-if="plans.data.value.methods.length === 0" tone="warn">{{ t('buy.unavailable') }}</Alert>

            <Card v-if="plans.data.value.items.length === 0" class="p-6 md:p-8">
              <Empty :title="t('buy.none')" />
            </Card>

            <div v-else class="grid items-start gap-8 lg:grid-cols-[minmax(0,7fr)_minmax(340px,5fr)]">
              <!-- 左栏：步骤 1 选套餐 & 步骤 2 选周期 -->
              <div class="flex min-w-0 flex-col gap-8">
                <!-- 步骤 1：选择套餐 -->
                <section aria-labelledby="plans-h" class="flex flex-col gap-6">
                  <div class="flex items-center gap-3">
                    <span
                      aria-hidden="true"
                      class="inline-flex size-8 shrink-0 items-center justify-center rounded-pill bg-surface text-xs font-semibold text-blurple shadow-inset tabular"
                    >
                      1
                    </span>
                    <h2 id="plans-h" class="text-[20px] leading-[1.4] font-medium text-ink">{{ t('buy.choosePlan') }}</h2>
                  </div>

                  <div role="radiogroup" aria-labelledby="plans-h" class="grid grid-cols-1 gap-8 sm:grid-cols-2">
                    <button
                      v-for="p in plans.data.value.items"
                      :key="p.code"
                      type="button"
                      role="radio"
                      :aria-checked="plan === p.code"
                      :class="[
                        'relative flex cursor-pointer flex-col gap-5 rounded-card bg-surface p-6 text-left transition-[box-shadow,transform] duration-200 ease-out focus-visible:outline-2 focus-visible:outline-offset-[3px] focus-visible:outline-blurple md:p-8',
                        plan === p.code
                          ? 'shadow-inset'
                          : 'shadow-extruded hover:-translate-y-0.5 hover:shadow-hover active:translate-y-0 active:shadow-pressed',
                      ]"
                      @click="pick(p.code)"
                    >
                      <span class="flex items-start justify-between gap-3">
                        <span class="flex min-w-0 flex-wrap items-center gap-2">
                          <span :class="['text-[20px] leading-[1.4] font-medium', plan === p.code ? 'text-blurple' : 'text-ink']">
                            {{ p.name }}
                          </span>
                          <Badge v-if="p.current" tone="accent" class="rounded-pill">{{ t('buy.current') }}</Badge>
                        </span>
                        <span
                          aria-hidden="true"
                          :class="[
                            'inline-flex size-7 shrink-0 items-center justify-center rounded-pill transition-[box-shadow,background-color,color] duration-200 ease-out',
                            plan === p.code
                              ? 'bg-blurple text-on-accent shadow-hover'
                              : 'bg-surface text-transparent shadow-inset',
                          ]"
                        >
                          <Check v-if="plan === p.code" class="size-4" :stroke-width="2.5" />
                        </span>
                      </span>

                      <span class="flex flex-wrap items-baseline gap-1.5">
                        <span class="text-[28px] leading-[1.2] font-semibold tracking-[-0.01em] text-ink tabular">
                          {{ fmt.money(fromPrice(p.prices)) }}
                        </span>
                        <span class="text-xs font-medium text-muted">{{ t('buy.fromSuffix') }}</span>
                      </span>

                      <ul class="flex flex-col gap-2.5 pt-2 text-sm text-ink">
                        <li class="flex items-center gap-2.5">
                          <Gauge class="size-4 shrink-0 text-blurple" aria-hidden="true" />
                          <span class="tabular">{{ t('buy.transfer', { traffic: fmt.bytes(p.transfer_bytes) }) }}</span>
                        </li>
                        <li class="flex items-center gap-2.5">
                          <MonitorSmartphone class="size-4 shrink-0 text-blurple" aria-hidden="true" />
                          <span class="tabular">{{ p.device_limit ? t('buy.devices', { n: p.device_limit }) : t('buy.devicesUnlimited') }}</span>
                        </li>
                        <li v-if="p.speed_limit_mbps" class="flex items-center gap-2.5">
                          <Zap class="size-4 shrink-0 text-blurple" aria-hidden="true" />
                          <span class="tabular">{{ t('buy.speed', { n: p.speed_limit_mbps }) }}</span>
                        </li>
                      </ul>
                    </button>
                  </div>
                </section>

                <!-- 步骤 2：选择周期 -->
                <Card v-if="selected" as="section" aria-labelledby="period-h" class="p-6 md:p-8">
                  <fieldset class="m-0 min-w-0 border-0 p-0">
                    <legend id="period-h" class="mb-6 flex items-center gap-3 p-0">
                      <span
                        aria-hidden="true"
                        class="inline-flex size-8 shrink-0 items-center justify-center rounded-pill bg-surface text-xs font-semibold text-blurple shadow-inset tabular"
                      >
                        2
                      </span>
                      <span class="text-[20px] leading-[1.4] font-medium text-ink">{{ t('buy.period') }}</span>
                    </legend>
                    <div class="grid grid-cols-2 gap-4 sm:grid-cols-3">
                      <label
                        v-for="pr in selected.prices"
                        :key="pr.period"
                        :class="[
                          'flex min-h-[76px] cursor-pointer flex-col justify-center gap-1 rounded-button bg-surface px-3.5 py-3.5 transition-[box-shadow,color] duration-200 ease-out has-[:focus-visible]:outline-2 has-[:focus-visible]:outline-offset-[3px] has-[:focus-visible]:outline-blurple sm:px-4',
                          period === pr.period
                            ? 'shadow-inset'
                            : 'shadow-extruded hover:shadow-hover active:shadow-pressed',
                        ]"
                      >
                        <input v-model="period" type="radio" :value="pr.period" class="sr-only" />
                        <span :class="['text-xs font-medium', period === pr.period ? 'text-blurple' : 'text-muted']">{{ pr.name }}</span>
                        <span :class="['text-base leading-snug font-semibold tabular sm:text-[20px]', period === pr.period ? 'text-blurple' : 'text-ink']">
                          {{ fmt.money(pr.price) }}
                        </span>
                      </label>
                    </div>
                  </fieldset>
                </Card>
              </div>

              <!-- 右栏：结算汇总 -->
              <Card as="section" aria-labelledby="pay-h" class="flex min-w-0 flex-col gap-6 p-6 lg:sticky lg:top-24 md:p-8">
                <div class="flex flex-col gap-1">
                  <h2 id="pay-h" class="text-[20px] leading-[1.4] font-medium text-ink">
                    {{ quote ? t(`buy.kind.${quote.kind}`) : t('buy.summary') }}
                  </h2>
                  <p v-if="selected" class="text-sm text-muted">
                    {{ selected.name }} · {{ selected.prices.find((x) => x.period === period)?.name }}
                  </p>
                </div>

                <!-- 优惠码凹槽表单 -->
                <form class="flex flex-col gap-3 sm:flex-row" @submit.prevent="appliedCoupon = coupon.trim()">
                  <label class="sr-only" for="coupon">{{ t('buy.coupon') }}</label>
                  <div class="relative min-w-0 flex-1">
                    <TicketPercent class="pointer-events-none absolute top-1/2 left-4 size-4 -translate-y-1/2 text-muted" aria-hidden="true" />
                    <input
                      id="coupon"
                      v-model="coupon"
                      :placeholder="t('buy.coupon')"
                      autocomplete="off"
                      class="min-h-12 w-full rounded-input border-0 bg-surface py-3 pr-4 pl-10 text-sm text-ink shadow-inset transition-shadow duration-200 ease-out placeholder:text-muted focus:shadow-[inset_8px_8px_16px_rgb(109_93_252_/_0.3),inset_-8px_-8px_16px_#ffffff] focus:outline-none focus-visible:outline-2 focus-visible:outline-offset-[3px] focus-visible:outline-blurple"
                    />
                  </div>
                  <Button type="submit" class="min-h-12 shrink-0 px-5" :disabled="!coupon.trim()">
                    {{ t('buy.couponApply') }}
                  </Button>
                </form>

                <!-- 余额开关（Soft Toggle） -->
                <label
                  v-if="plans.data.value.balance > 0"
                  class="flex min-h-12 cursor-pointer items-center justify-between gap-4 rounded-button py-1 has-[:focus-visible]:outline-2 has-[:focus-visible]:outline-offset-[3px] has-[:focus-visible]:outline-blurple"
                >
                  <span class="text-sm font-medium text-ink tabular">
                    {{ t('buy.useBalance', { amount: fmt.money(plans.data.value.balance) }) }}
                  </span>
                  <span class="relative inline-flex h-8 w-14 shrink-0 items-center rounded-button bg-surface p-1 shadow-inset">
                    <input v-model="useBalance" type="checkbox" class="sr-only" />
                    <span
                      aria-hidden="true"
                      :class="[
                        'size-6 rounded-pill shadow-hover transition-[transform,background-color] duration-200 ease-out',
                        useBalance ? 'translate-x-6 bg-blurple' : 'translate-x-0 bg-surface',
                      ]"
                    />
                  </span>
                </label>

                <!-- 支付方式下拉选择 -->
                <label v-if="plans.data.value.methods.length > 1" class="flex flex-col gap-2">
                  <span class="text-xs font-medium tracking-[0.04em] text-muted">{{ t('buy.method') }}</span>
                  <span class="relative block">
                    <select
                      v-model="method"
                      class="min-h-12 w-full appearance-none rounded-input border-0 bg-surface py-3 pr-10 pl-4 text-sm text-ink shadow-inset transition-shadow duration-200 ease-out focus:shadow-[inset_8px_8px_16px_rgb(109_93_252_/_0.3),inset_-8px_-8px_16px_#ffffff] focus:outline-none focus-visible:outline-2 focus-visible:outline-offset-[3px] focus-visible:outline-blurple"
                    >
                      <option v-for="m in plans.data.value.methods" :key="m.code" :value="m.code">{{ m.name }}</option>
                    </select>
                    <ChevronDown class="pointer-events-none absolute top-1/2 right-4 size-4 -translate-y-1/2 text-muted" aria-hidden="true" />
                  </span>
                </label>

                <Alert v-if="quoteError" tone="warn">{{ quoteError }}</Alert>

                <!-- 金额明细凹槽 -->
                <dl v-if="quote" class="flex flex-col gap-3 rounded-button bg-surface p-5 shadow-inset">
                  <div class="flex items-baseline justify-between gap-4 text-sm">
                    <dt class="text-muted">{{ t('buy.amount') }}</dt>
                    <dd class="font-medium text-ink tabular">{{ fmt.money(quote.amount) }}</dd>
                  </div>
                  <div v-if="quote.discount" class="flex items-baseline justify-between gap-4 text-sm">
                    <dt class="text-muted">{{ t('buy.discount') }}</dt>
                    <dd class="font-medium text-mint tabular">-{{ fmt.money(quote.discount) }}</dd>
                  </div>
                  <div v-if="quote.balance_used" class="flex items-baseline justify-between gap-4 text-sm">
                    <dt class="text-muted">{{ t('buy.balance') }}</dt>
                    <dd class="font-medium text-mint tabular">-{{ fmt.money(quote.balance_used) }}</dd>
                  </div>
                  <div class="mt-2 flex flex-wrap items-baseline justify-between gap-4 pt-3">
                    <dt class="text-sm font-semibold text-ink">{{ t('buy.total') }}</dt>
                    <dd class="text-[28px] leading-none font-semibold tracking-[-0.01em] text-ink tabular">
                      {{ fmt.money(quote.total) }}
                    </dd>
                  </div>
                </dl>

                <ul v-if="quote?.notes.length" class="flex list-disc flex-col gap-1.5 pl-5 text-xs leading-relaxed text-muted">
                  <li v-for="n in quote.notes" :key="n">{{ n }}</li>
                </ul>

                <Alert v-if="error">{{ error }}</Alert>

                <Button variant="primary" size="lg" block :loading="busy" :disabled="!quote || (quote.total > 0 && !method)" @click="submit">
                  <Lock v-if="!busy" class="size-4" aria-hidden="true" />
                  <span>{{ quote && quote.total === 0 ? t('buy.submitFree') : t('buy.submit') }}</span>
                </Button>
              </Card>
            </div>
          </div>
        </template>
      </LoadState>
    </div>
  </AppShell>
</template>
