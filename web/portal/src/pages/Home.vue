<script setup lang="ts">
import { computed, type Component } from 'vue'
import { useI18n } from 'vue-i18n'
import { toast } from 'vue-sonner'
import { CalendarClock, ChevronRight, Copy, Gauge, Info, KeyRound, Laptop, MonitorSmartphone, Server, Smartphone, Sparkles } from 'lucide-vue-next'
import { errorText, fmt } from '@linknest/api'
import { Alert, Badge, Card, LoadState, Progress, StatusDot, type Tone } from '@linknest/ui'
import AppShell from '../components/AppShell.vue'
import RulePicker from '../components/RulePicker.vue'
import SubscriptionLink from '../components/SubscriptionLink.vue'
import { api } from '@linknest/api'
import { useAuthed, usePortalConfig, useSubscription } from '../session'
import { clients } from '../clients'

const { t } = useI18n()
const { data: sub, isPending, error, refetch, serviceName } = useSubscription()

const config = usePortalConfig()
const usage = useAuthed(['me', 'traffic'], () => api.get<{ items: { day: string; bytes: number }[] }>('/api/v1/me/traffic'))
const usageMax = computed(() => Math.max(1, ...(usage.data.value?.items ?? []).map((d) => d.bytes)))
const usageTotal = computed(() => (usage.data.value?.items ?? []).reduce((s, d) => s + d.bytes, 0))

const stateTone: Record<string, Tone> = { active: 'ok', expired: 'bad', over_quota: 'warn', banned: 'bad' }

const pct = computed(() => {
  const s = sub.value
  return s && s.transfer_bytes > 0 ? Math.min(100, Math.round((s.used_bytes / s.transfer_bytes) * 100)) : 0
})

const resetText = computed(() => {
  const s = sub.value
  if (!s) return ''
  return s.next_reset_at ? t('home.resetOn', { date: fmt.monthDay(s.next_reset_at) }) : t('home.noReset')
})

const expiresMain = computed(() => {
  const s = sub.value
  if (!s?.expires_at) return t('home.never')
  return s.days_left ? t('home.daysLeft', { days: s.days_left }) : t('home.today')
})
const expiresSub = computed(() => (sub.value?.expires_at ? fmt.date(sub.value.expires_at) : t('home.neverSub')))

const devicesMain = computed(() => {
  const s = sub.value
  if (!s) return ''
  return s.device_limit > 0 ? `${s.devices_online} / ${s.device_limit}` : String(s.devices_online)
})
const devicesSub = computed(() => (sub.value && sub.value.device_limit > 0 ? t('home.devicesOnline') : t('home.devicesUnlimitedShort')))

const stats = computed<{ icon: Component; label: string; value: string; sub: string }[]>(() =>
  sub.value
    ? [
        { icon: Gauge, label: t('home.left'), value: fmt.bytes(sub.value.remaining_bytes), sub: resetText.value },
        { icon: CalendarClock, label: t('home.expires'), value: expiresMain.value, sub: expiresSub.value },
        { icon: MonitorSmartphone, label: t('home.devices'), value: devicesMain.value, sub: devicesSub.value },
      ]
    : [],
)

const clientIcon = (platforms: string) => (/iPhone|iOS|Android/.test(platforms) ? Smartphone : Laptop)

function copyFor(name: string) {
  if (!sub.value) return
  navigator.clipboard.writeText(sub.value.subscription_url).then(
    () => toast.success(t('home.copiedFor', { name })),
    (e) => toast.error(errorText(e)),
  )
}
</script>

<template>
  <AppShell :service-name="serviceName" wide>
    <LoadState :loading="isPending" :error="error" :message="error ? errorText(error) : undefined" @retry="refetch()">
      <div v-if="sub" class="flex flex-col gap-8">
        <!-- 订阅概览 -->
        <Card as="section" aria-labelledby="plan-h" class="p-6 md:p-8">
          <div class="flex flex-col gap-8">
            <div class="flex flex-col gap-4 sm:flex-row sm:items-start sm:justify-between">
              <div class="flex min-w-0 flex-col gap-2">
                <span class="text-xs font-medium tracking-[0.08em] text-muted">{{ t('home.myPlan') }}</span>
                <div class="flex flex-wrap items-center gap-3">
                  <h1 id="plan-h" class="text-[28px] leading-[1.25] font-semibold tracking-[-0.01em] text-ink md:text-[36px] md:leading-[1.15]">
                    {{ sub.plan?.name ?? t('home.noPlan') }}
                  </h1>
                  <Badge :tone="stateTone[sub.state]" class="rounded-pill px-3 py-1">
                    <span aria-hidden="true" class="mr-1.5 size-2 rounded-pill bg-current" />{{ t(`home.state.${sub.state}`) }}
                  </Badge>
                </div>
              </div>
              <RouterLink
                v-if="config.data.value?.payment"
                :to="{ name: 'buy' }"
                class="inline-flex min-h-11 shrink-0 items-center justify-center gap-2 rounded-button bg-blurple px-6 py-3 text-sm font-medium text-on-accent no-underline shadow-extruded transition-[box-shadow,background-color] duration-200 ease-out hover:bg-accent-strong hover:text-on-accent hover:shadow-hover active:shadow-pressed focus-visible:outline-2 focus-visible:outline-offset-[3px] focus-visible:outline-blurple max-sm:w-full"
              >
                <Sparkles class="size-4 shrink-0" aria-hidden="true" />
                <span>{{ sub.plan ? t('home.renew') : t('home.buyPlan') }}</span>
              </RouterLink>
            </div>

            <Alert v-if="sub.state !== 'active'" :tone="sub.state === 'over_quota' ? 'warn' : 'bad'">
              {{ t(`home.stateHint.${sub.state}`) }}
            </Alert>

            <!-- 流量进度凹槽 -->
            <div class="flex flex-col gap-4 rounded-button bg-surface p-5 shadow-inset md:p-6">
              <div class="flex flex-wrap items-baseline justify-between gap-x-4 gap-y-2">
                <span class="text-sm font-medium text-muted">{{ t('home.traffic') }}</span>
                <span class="flex flex-wrap items-baseline gap-1.5 tabular">
                  <strong class="text-[24px] leading-tight font-semibold tracking-[-0.01em] text-ink md:text-[28px]">{{ fmt.bytes(sub.used_bytes) }}</strong>
                  <span class="text-sm text-muted">{{ t('home.trafficOf', { total: fmt.bytes(sub.transfer_bytes) }) }}</span>
                </span>
              </div>
              <Progress
                class="h-3!"
                :value="sub.used_bytes"
                :max="sub.transfer_bytes"
                :label="t('home.traffic')"
                :value-text="`${fmt.bytes(sub.used_bytes)} / ${fmt.bytes(sub.transfer_bytes)}`"
              />
              <span class="text-xs text-muted tabular">{{ t('home.usedPct', { pct }) }}</span>
            </div>

            <!-- 关键指标凹陷槽 -->
            <dl class="grid grid-cols-1 gap-6 sm:grid-cols-3">
              <div
                v-for="s in stats"
                :key="s.label"
                class="flex flex-col gap-2 rounded-button bg-surface p-5 shadow-inset"
              >
                <dt class="flex items-center gap-2 text-xs font-medium tracking-[0.04em] text-muted">
                  <component :is="s.icon" class="size-4 shrink-0 text-blurple" aria-hidden="true" />
                  <span>{{ s.label }}</span>
                </dt>
                <dd class="text-[20px] leading-[1.35] font-semibold break-words text-ink tabular">{{ s.value }}</dd>
                <dd class="text-xs leading-relaxed break-words text-muted tabular">{{ s.sub }}</dd>
              </div>
            </dl>
          </div>
        </Card>

        <!-- 主体双栏布局 -->
        <div class="grid items-start gap-8 lg:grid-cols-[minmax(0,7fr)_minmax(0,5fr)]">
          <!-- 左栏：一键导入、订阅链接、用量 -->
          <div class="flex min-w-0 flex-col gap-8">
            <!-- 一键导入 -->
            <Card as="section" aria-labelledby="import-h" class="flex flex-col gap-6 p-6 md:p-8">
              <div class="flex flex-col gap-1">
                <h2 id="import-h" class="text-[20px] leading-[1.4] font-medium text-ink">{{ t('home.import') }}</h2>
                <p class="text-sm text-muted">{{ t('home.importLead') }}</p>
              </div>
              <div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
                <template v-for="c in clients" :key="c.name">
                  <component
                    :is="c.href ? 'a' : 'button'"
                    :href="c.href ? c.href(sub.subscription_url, serviceName || sub.email) : undefined"
                    :type="c.href ? undefined : 'button'"
                    class="group flex min-h-16 w-full cursor-pointer items-center gap-3.5 rounded-button bg-surface px-4 py-3.5 text-left text-ink no-underline shadow-extruded transition-[box-shadow,color] duration-200 ease-out hover:text-ink hover:shadow-hover active:shadow-pressed focus-visible:outline-2 focus-visible:outline-offset-[3px] focus-visible:outline-blurple"
                    @click="c.href ? undefined : copyFor(c.name)"
                  >
                    <span class="inline-flex size-10 shrink-0 items-center justify-center rounded-pill text-blurple">
                      <component :is="clientIcon(c.platforms)" class="size-5" aria-hidden="true" />
                    </span>
                    <span class="flex min-w-0 flex-1 flex-col gap-0.5">
                      <span class="text-sm font-semibold text-ink">{{ c.name }}</span>
                      <span class="text-xs leading-snug break-words text-muted">
                        {{ c.href ? c.platforms : t('home.copyThenAdd', { platforms: c.platforms }) }}
                      </span>
                    </span>
                    <component
                      :is="c.href ? ChevronRight : Copy"
                      class="size-4 shrink-0 text-muted transition-colors duration-200 ease-out group-hover:text-blurple"
                      aria-hidden="true"
                    />
                  </component>
                </template>
              </div>
            </Card>

            <!-- 订阅链接 -->
            <Card as="section" aria-labelledby="link-h" class="flex flex-col gap-6 p-6 md:p-8">
              <div class="flex flex-col gap-1">
                <h2 id="link-h" class="text-[20px] leading-[1.4] font-medium text-ink">{{ t('home.link') }}</h2>
                <p class="text-sm text-muted">{{ t('home.linkLead') }}</p>
              </div>
              <SubscriptionLink :url="sub.subscription_url" />
            </Card>

            <!-- 用量 -->
            <Card v-if="usage.data.value" as="section" aria-labelledby="usage-h" class="flex flex-col gap-6 p-6 md:p-8">
              <div class="flex flex-wrap items-baseline justify-between gap-2">
                <h2 id="usage-h" class="text-[20px] leading-[1.4] font-medium text-ink">{{ t('usage.title') }}</h2>
                <span class="text-sm font-medium text-muted tabular">{{ t('usage.total', { amount: fmt.bytes(usageTotal) }) }}</span>
              </div>
              <div class="flex flex-col gap-3 rounded-button bg-surface p-4 shadow-inset md:p-6">
                <div class="flex h-32 items-end gap-[3px] sm:gap-1" role="img" :aria-label="t('usage.aria', { amount: fmt.bytes(usageTotal) })">
                  <div v-for="d in usage.data.value.items" :key="d.day" class="group relative flex h-full flex-1 items-end">
                    <div
                      class="w-full rounded-t-full bg-blurple/80 transition-[opacity,background-color] duration-200 ease-out group-hover:bg-blurple"
                      :style="{ height: d.bytes > 0 ? `max(4px, ${(d.bytes / usageMax) * 100}%)` : '3px', opacity: d.bytes > 0 ? 1 : 0.22 }"
                      :title="`${d.day}：${fmt.bytes(d.bytes)}`"
                    />
                  </div>
                </div>
                <div v-if="usage.data.value.items.length" class="flex justify-between text-xs text-muted tabular">
                  <span>{{ usage.data.value.items[0]!.day.slice(5) }}</span>
                  <span>{{ usage.data.value.items[usage.data.value.items.length - 1]!.day.slice(5) }}</span>
                </div>
              </div>
            </Card>
          </div>

          <!-- 右栏：节点列表、分流规则、安全重置、目标统计 -->
          <div class="flex min-w-0 flex-col gap-8">
            <!-- 节点 -->
            <Card as="section" aria-labelledby="nodes-h" class="flex flex-col gap-5 p-6 md:p-8">
              <div class="flex flex-wrap items-baseline justify-between gap-2">
                <h2 id="nodes-h" class="text-[20px] leading-[1.4] font-medium text-ink">{{ t('home.nodes') }}</h2>
                <span class="rounded-pill bg-surface px-3 py-1 text-xs font-medium text-muted shadow-inset tabular">
                  {{ t('home.nodesCount', { n: sub.nodes.length }) }}
                </span>
              </div>
              <div class="rounded-button bg-surface p-4 shadow-inset md:p-5">
                <ul class="flex max-h-[380px] flex-col gap-1 overflow-y-auto">
                  <li
                    v-for="n in sub.nodes"
                    :key="n.name"
                    class="flex min-h-11 items-center gap-3 px-2 py-2"
                  >
                    <Server class="size-4 shrink-0 text-blurple" aria-hidden="true" />
                    <span class="min-w-0 flex-1 text-sm font-medium break-words text-ink">{{ n.name }}</span>
                    <StatusDot :state="n.status === '正常' ? 'online' : 'maintenance'" :label="n.status" class="shrink-0 text-xs" />
                  </li>
                  <li v-if="sub.nodes.length === 0" class="px-2 py-6 text-center text-sm text-muted">
                    {{ t('home.noNodes') }}
                  </li>
                </ul>
              </div>
            </Card>

            <RulePicker />

            <!-- 链接泄露 -->
            <Card as="section" aria-labelledby="reset-h" class="flex items-start gap-4 p-6 md:p-8">
              <span class="inline-flex size-11 shrink-0 items-center justify-center rounded-button bg-surface text-coral shadow-inset">
                <KeyRound class="size-5" aria-hidden="true" />
              </span>
              <div class="flex min-w-0 flex-1 flex-col gap-2">
                <h2 id="reset-h" class="text-base font-semibold text-ink">{{ t('home.leaked') }}</h2>
                <p class="text-sm leading-relaxed text-muted">{{ t('home.leakedLead') }}</p>
                <RouterLink
                  :to="{ name: 'reset-link' }"
                  class="mt-2 inline-flex min-h-11 items-center gap-1.5 self-start rounded-button bg-surface px-5 py-2.5 text-sm font-medium text-coral no-underline shadow-extruded transition-[box-shadow,color] duration-200 ease-out hover:text-coral hover:shadow-hover active:shadow-pressed focus-visible:outline-2 focus-visible:outline-offset-[3px] focus-visible:outline-blurple"
                >
                  <span>{{ t('home.reset') }}</span>
                  <ChevronRight class="size-4 shrink-0" aria-hidden="true" />
                </RouterLink>
              </div>
            </Card>

            <!-- 目标统计告知 -->
            <Card v-if="sub.destination_stats" as="section" aria-labelledby="dest-h" class="flex items-start gap-4 p-6 md:p-8">
              <span class="inline-flex size-11 shrink-0 items-center justify-center rounded-button bg-surface text-muted shadow-inset">
                <Info class="size-5" aria-hidden="true" />
              </span>
              <div class="flex min-w-0 flex-1 flex-col gap-1.5">
                <h2 id="dest-h" class="text-base font-semibold text-ink">{{ t('home.destStats') }}</h2>
                <p class="text-sm leading-relaxed text-muted">{{ t('home.destStatsLead', { days: sub.destination_stats.retention_days }) }}</p>
              </div>
            </Card>
          </div>
        </div>
      </div>

      <Card v-else as="section" aria-labelledby="empty-plan-h" class="p-6 md:p-10">
        <div class="mx-auto flex max-w-3xl flex-col items-center gap-8 text-center">
          <div class="flex flex-col items-center gap-4">
            <span
              aria-hidden="true"
              class="inline-flex size-16 items-center justify-center rounded-pill bg-surface text-blurple shadow-inset"
            >
              <Sparkles class="size-7" />
            </span>
            <div class="flex flex-col items-center gap-2">
              <span class="text-xs font-medium tracking-[0.08em] text-muted">{{ t('home.myPlan') }}</span>
              <h1
                id="empty-plan-h"
                class="text-[28px] leading-[1.25] font-semibold tracking-[-0.01em] text-ink md:text-[32px] md:leading-[1.2]"
              >
                {{ t('home.noPlan') }}
              </h1>
              <p class="max-w-lg text-sm leading-relaxed text-muted md:text-base">
                {{ t('home.emptyLead') }}
              </p>
            </div>
          </div>

          <ul class="grid w-full grid-cols-1 gap-4 text-left md:grid-cols-3 md:gap-5">
            <li class="flex min-w-0 flex-col gap-2 rounded-button bg-surface p-5 shadow-inset">
              <span class="flex items-center gap-2 text-sm font-semibold text-ink">
                <Gauge class="size-4 shrink-0 text-blurple" aria-hidden="true" />
                <span class="break-words">{{ t('home.emptyFeatures.trafficTitle') }}</span>
              </span>
              <p class="text-xs leading-relaxed break-words text-muted">
                {{ t('home.emptyFeatures.trafficText') }}
              </p>
            </li>
            <li class="flex min-w-0 flex-col gap-2 rounded-button bg-surface p-5 shadow-inset">
              <span class="flex items-center gap-2 text-sm font-semibold text-ink">
                <Server class="size-4 shrink-0 text-blurple" aria-hidden="true" />
                <span class="break-words">{{ t('home.emptyFeatures.nodesTitle') }}</span>
              </span>
              <p class="text-xs leading-relaxed break-words text-muted">
                {{ t('home.emptyFeatures.nodesText') }}
              </p>
            </li>
            <li class="flex min-w-0 flex-col gap-2 rounded-button bg-surface p-5 shadow-inset">
              <span class="flex items-center gap-2 text-sm font-semibold text-ink">
                <Smartphone class="size-4 shrink-0 text-blurple" aria-hidden="true" />
                <span class="break-words">{{ t('home.emptyFeatures.importTitle') }}</span>
              </span>
              <p class="text-xs leading-relaxed break-words text-muted">
                {{ t('home.emptyFeatures.importText') }}
              </p>
            </li>
          </ul>

          <div class="flex w-full justify-center">
            <RouterLink
              v-if="config.data.value?.payment"
              :to="{ name: 'buy' }"
              class="inline-flex min-h-11 shrink-0 items-center justify-center gap-2 rounded-button bg-blurple px-6 py-3 text-sm font-medium text-on-accent no-underline shadow-extruded transition-[box-shadow,background-color] duration-200 ease-out hover:bg-accent-strong hover:text-on-accent hover:shadow-hover active:shadow-pressed focus-visible:outline-2 focus-visible:outline-offset-[3px] focus-visible:outline-blurple max-sm:w-full"
            >
              <Sparkles class="size-4 shrink-0" aria-hidden="true" />
              <span>{{ t('home.buyPlan') }}</span>
            </RouterLink>
            <p
              v-else
              class="inline-flex max-w-full items-center justify-center gap-2 rounded-button bg-surface px-5 py-3 text-left text-sm leading-relaxed text-muted shadow-inset max-sm:w-full"
            >
              <Info class="size-4 shrink-0 text-muted" aria-hidden="true" />
              <span class="min-w-0 break-words">{{ t('home.emptyNoPayment') }}</span>
            </p>
          </div>
        </div>
      </Card>
    </LoadState>
  </AppShell>
</template>
