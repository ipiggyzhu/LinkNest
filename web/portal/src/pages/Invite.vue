<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { toast } from 'vue-sonner'
import { api, errorText, fmt, type MyReferral } from '@linknest/api'
import { Alert, Badge, Button, Card, Empty, LoadState, type Tone } from '@linknest/ui'
import { Copy, Gift } from 'lucide-vue-next'
import AppShell from '../components/AppShell.vue'
import PageHeader from '../components/PageHeader.vue'
import { useAuthed, useSubscription } from '../session'

const { t } = useI18n()
const { serviceName } = useSubscription()
const q = useAuthed(['me', 'referral'], () => api.get<MyReferral>('/api/v1/me/referral'))
const tone: Record<string, Tone> = { pending: 'idle', frozen: 'warn', settled: 'ok', cancelled: 'neutral' }

const stats = computed(() => {
  const d = q.data.value
  if (!d) return []
  return [
    { key: 'invited', label: t('invite.invited'), value: String(d.invited), dot: '', valueTone: 'text-ink' },
    { key: 'pending', label: t('invite.pending'), value: fmt.money(d.pending), dot: 'bg-muted', valueTone: 'text-ink' },
    { key: 'settled', label: t('invite.settled'), value: fmt.money(d.settled), dot: 'bg-mint', valueTone: 'text-ink' },
    { key: 'balance', label: t('invite.balance'), value: fmt.money(d.balance), dot: 'bg-blurple', valueTone: 'text-blurple' },
  ]
})

function copy(text: string) {
  navigator.clipboard.writeText(text).then(() => toast.success(t('common.copied')), (e) => toast.error(errorText(e)))
}
</script>

<template>
  <AppShell :service-name="serviceName">
    <LoadState
      :loading="q.isPending.value"
      :error="q.error.value"
      :message="q.error.value ? errorText(q.error.value) : undefined"
      @retry="q.refetch()"
    >
      <div v-if="q.data.value" class="flex flex-col gap-8">
        <PageHeader
          :title="t('invite.title')"
          :lead="q.data.value.enabled ? t('invite.lead', { rate: q.data.value.rate_percent, days: q.data.value.wait_days }) : undefined"
        />

        <Alert v-if="!q.data.value.enabled" tone="accent">{{ t('invite.disabled') }}</Alert>

        <Card as="section" aria-labelledby="link-h" class="flex flex-col gap-6 p-6 sm:p-8">
          <div class="flex flex-col gap-4 sm:flex-row sm:items-center sm:justify-between">
            <div class="flex min-w-0 items-center gap-4">
              <span class="flex size-12 shrink-0 items-center justify-center rounded-control bg-surface text-blurple shadow-inset" aria-hidden="true">
                <Gift class="size-5" />
              </span>
              <h2 id="link-h" class="text-lg font-semibold text-ink">{{ t('invite.link') }}</h2>
            </div>

            <button
              type="button"
              :aria-label="`${t('common.copy')} ${t('invite.code')} ${q.data.value.invite_code}`"
              class="neu-code-pill inline-flex min-h-11 max-w-full items-center gap-4 self-start px-6 py-2 text-sm text-muted sm:self-auto"
              @click="copy(q.data.value.invite_code)"
            >
              <span class="shrink-0 text-xs font-medium tracking-[0.08em]">{{ t('invite.code') }}</span>
              <span class="font-mono font-semibold text-ink break-all">{{ q.data.value.invite_code }}</span>
              <Copy class="size-4 shrink-0 text-blurple" aria-hidden="true" />
            </button>
          </div>

          <div v-if="q.data.value.invite_url" class="flex flex-col gap-4 sm:flex-row sm:items-stretch sm:gap-6">
            <p class="flex min-w-0 flex-1 items-center rounded-input bg-surface p-4 font-mono text-sm leading-relaxed text-ink shadow-inset break-all">
              {{ q.data.value.invite_url }}
            </p>
            <Button variant="primary" class="min-h-12 w-full shrink-0 px-6 sm:w-auto" @click="copy(q.data.value.invite_url)">
              <Copy class="size-4" aria-hidden="true" />{{ t('common.copy') }}
            </Button>
          </div>
          <p v-else class="rounded-input bg-surface p-4 text-sm text-muted shadow-inset">{{ t('invite.noLink') }}</p>
        </Card>

        <dl class="grid grid-cols-1 gap-8 sm:grid-cols-2">
          <Card v-for="s in stats" :key="s.key" class="flex flex-col gap-4 p-6 sm:p-8">
            <dt class="flex items-center gap-2 text-xs font-medium tracking-[0.08em] text-muted">
              <span v-if="s.dot" :class="['size-2 shrink-0 rounded-pill', s.dot]" aria-hidden="true" />
              <span>{{ s.label }}</span>
            </dt>
            <dd :class="['text-2xl font-semibold tracking-tight tabular break-words', s.valueTone]">
              {{ s.value }}
            </dd>
          </Card>
        </dl>

        <section aria-labelledby="rec-h" class="flex flex-col gap-6 pt-4">
          <div class="flex items-center justify-between gap-4 px-2">
            <h2 id="rec-h" class="text-lg font-semibold text-ink">{{ t('invite.records') }}</h2>
            <span
              v-if="q.data.value.items.length > 0"
              class="inline-flex min-w-10 items-center justify-center rounded-pill bg-surface px-4 py-2 text-xs font-medium text-muted shadow-inset tabular"
            >
              {{ q.data.value.items.length }}
            </span>
          </div>

          <ul v-if="q.data.value.items.length > 0" class="flex flex-col gap-8">
            <li v-for="c in q.data.value.items" :key="c.id">
              <Card class="flex flex-col gap-4 p-6 sm:flex-row sm:items-center sm:justify-between sm:gap-6 sm:p-8">
                <div class="flex min-w-0 flex-1 flex-col gap-2">
                  <span class="text-base font-medium text-ink break-all sm:break-words">{{ c.invitee_email }}</span>
                  <span class="text-xs text-muted tabular">{{ fmt.dateTime(c.created_at) }}</span>
                </div>

                <div class="flex shrink-0 items-center justify-between gap-4 pt-2 sm:flex-col sm:items-end sm:gap-2 sm:pt-0">
                  <span class="text-lg font-semibold text-ink tabular">{{ fmt.money(c.amount) }}</span>
                  <Badge :tone="tone[c.status]">{{ t(`invite.state.${c.status}`) }}</Badge>
                </div>
              </Card>
            </li>
          </ul>

          <Card v-else class="p-8 sm:p-12">
            <Empty :title="t('invite.none')" />
          </Card>
        </section>
      </div>
    </LoadState>
  </AppShell>
</template>

<style scoped>
.neu-code-pill {
  border: 0;
  border-radius: var(--radius-pill);
  background-color: var(--color-surface);
  box-shadow: var(--shadow-extruded);
  cursor: pointer;
  transition: box-shadow 200ms ease-out;
}

.neu-code-pill:hover {
  box-shadow: var(--shadow-hover);
}

.neu-code-pill:active {
  box-shadow: var(--shadow-pressed);
}

.neu-code-pill:focus-visible {
  outline: 2px solid var(--color-blurple);
  outline-offset: 3px;
}
</style>
