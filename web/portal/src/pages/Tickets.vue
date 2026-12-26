<script setup lang="ts">
import { computed, ref } from 'vue'
import { useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { api, errorText, fmt, type List, type Ticket } from '@linknest/api'
import { Alert, Badge, Button, Card, Empty, Field, LoadState, type Tone } from '@linknest/ui'
import { ChevronRight, MessageSquareText, Plus } from 'lucide-vue-next'
import AppShell from '../components/AppShell.vue'
import PageHeader from '../components/PageHeader.vue'
import { useAuthed, useSubscription } from '../session'

const { t } = useI18n()
const router = useRouter()
const { serviceName } = useSubscription()
const list = useAuthed(['me', 'tickets'], () => api.get<List<Ticket>>('/api/v1/me/tickets'))
const tone: Record<string, Tone> = { open: 'warn', replied: 'ok', closed: 'neutral' }

const items = computed(() => list.data.value?.items ?? [])
const summary = computed(() => {
  let open = 0
  let replied = 0
  let closed = 0
  for (const x of items.value) {
    if (x.status === 'open') open++
    else if (x.status === 'replied') replied++
    else if (x.status === 'closed') closed++
  }
  return [
    { key: 'open', label: t('tickets.status.open'), count: open, dot: 'bg-blurple' },
    { key: 'replied', label: t('tickets.status.replied'), count: replied, dot: 'bg-mint' },
    { key: 'closed', label: t('tickets.status.closed'), count: closed, dot: 'bg-muted' },
  ]
})

const creating = ref(false)
const subject = ref('')
const body = ref('')
const busy = ref(false)
const error = ref('')
async function submit() {
  error.value = ''
  busy.value = true
  try {
    const d = await api.post<{ ticket: Ticket }>('/api/v1/me/tickets', { body: { subject: subject.value.trim(), body: body.value.trim() } })
    router.push({ name: 'ticket', params: { id: d.ticket.id } })
  } catch (e) {
    error.value = errorText(e)
  } finally {
    busy.value = false
  }
}
</script>

<template>
  <AppShell :service-name="serviceName">
    <div class="flex flex-col gap-8">
      <PageHeader :title="t('tickets.title')" :lead="t('tickets.lead')">
        <template #action>
          <Button v-if="!creating" variant="primary" class="min-h-11 px-6" @click="creating = true">
            <Plus class="size-4" aria-hidden="true" />{{ t('tickets.new') }}
          </Button>
        </template>
      </PageHeader>

      <Card v-if="creating" as="form" class="flex flex-col gap-6 p-6 sm:p-8" @submit.prevent="submit">
        <div class="flex items-center gap-4">
          <span class="flex size-12 shrink-0 items-center justify-center rounded-control bg-surface text-blurple shadow-inset" aria-hidden="true">
            <Plus class="size-5" />
          </span>
          <h2 class="text-lg font-semibold text-ink">{{ t('tickets.new') }}</h2>
        </div>

        <Field v-model="subject" :label="t('tickets.subject')" required />

        <label class="flex flex-col gap-2">
          <span class="flex items-baseline justify-between gap-4">
            <span class="text-xs font-medium tracking-[0.08em] text-muted">{{ t('tickets.body') }}</span>
            <span class="text-xs text-muted tabular">{{ body.length }} / 5000</span>
          </span>
          <textarea
            v-model="body"
            rows="6"
            maxlength="5000"
            class="neu-textarea"
            :placeholder="t('tickets.bodyHint')"
          />
        </label>

        <Alert v-if="error">{{ error }}</Alert>

        <div class="flex flex-col-reverse gap-4 pt-2 sm:flex-row sm:items-center sm:justify-end">
          <Button class="min-h-11 w-full sm:w-auto" @click="creating = false">{{ t('resetLink.cancel') }}</Button>
          <Button
            type="submit"
            variant="primary"
            class="min-h-11 w-full px-6 sm:w-auto"
            :loading="busy"
            :disabled="!subject.trim() || !body.trim()"
          >
            {{ t('tickets.submit') }}
          </Button>
        </div>
      </Card>

      <LoadState
        :loading="list.isPending.value"
        :error="list.error.value"
        :message="list.error.value ? errorText(list.error.value) : undefined"
        @retry="list.refetch()"
      >
        <div class="flex flex-col gap-8">
          <Card v-if="items.length > 0" as="section" class="p-6 sm:p-8">
            <dl class="grid grid-cols-1 gap-4 sm:grid-cols-3 sm:gap-6">
              <div
                v-for="s in summary"
                :key="s.key"
                class="flex min-w-0 items-center justify-between gap-4 rounded-control bg-surface p-4 shadow-inset sm:flex-col sm:items-start sm:gap-2 sm:p-6"
              >
                <dt class="flex items-center gap-2 text-xs font-medium tracking-[0.08em] text-muted">
                  <span :class="['size-2 shrink-0 rounded-pill', s.dot]" aria-hidden="true" />
                  <span>{{ s.label }}</span>
                </dt>
                <dd class="text-lg font-semibold text-ink tabular sm:text-2xl">{{ s.count }}</dd>
              </div>
            </dl>
          </Card>

          <ul v-if="items.length > 0" class="flex flex-col gap-8">
            <li v-for="x in items" :key="x.id">
              <RouterLink
                :to="{ name: 'ticket', params: { id: x.id } }"
                class="neu-card-link group flex flex-col gap-4 p-6 text-ink no-underline sm:flex-row sm:items-center sm:gap-6 sm:p-8"
              >
                <div class="flex min-w-0 flex-1 items-start gap-4 sm:items-center">
                  <span
                    :class="[
                      'flex size-12 shrink-0 items-center justify-center rounded-control bg-surface shadow-inset',
                      x.status === 'replied' ? 'text-mint' : x.status === 'open' ? 'text-blurple' : 'text-muted',
                    ]"
                    aria-hidden="true"
                  >
                    <MessageSquareText class="size-5" />
                  </span>
                  <span class="flex min-w-0 flex-1 flex-col gap-2">
                    <span class="text-base font-semibold leading-snug text-ink break-words">{{ x.subject }}</span>
                    <span class="text-xs text-muted tabular">{{ fmt.dateTime(x.last_message_at) }}</span>
                  </span>
                </div>

                <div class="flex shrink-0 items-center justify-between gap-4 pt-2 sm:justify-end sm:pt-0">
                  <Badge :tone="tone[x.status]">{{ t(`tickets.status.${x.status}`) }}</Badge>
                  <span
                    class="inline-flex size-10 shrink-0 items-center justify-center rounded-pill bg-surface text-muted shadow-inset transition-colors duration-200 group-hover:text-blurple"
                    aria-hidden="true"
                  >
                    <ChevronRight class="size-4" />
                  </span>
                </div>
              </RouterLink>
            </li>
          </ul>

          <Card v-else class="p-8 sm:p-12">
            <Empty :title="t('tickets.none')">{{ t('tickets.noneHint') }}</Empty>
          </Card>
        </div>
      </LoadState>
    </div>
  </AppShell>
</template>

<style scoped>
.neu-textarea {
  width: 100%;
  border: 0;
  border-radius: var(--radius-input);
  background-color: var(--color-surface);
  color: var(--color-ink);
  box-shadow: var(--shadow-inset);
  padding: 16px;
  font-size: var(--text-sm);
  line-height: 1.6;
  resize: vertical;
  transition: box-shadow 200ms ease-out;
}

.neu-textarea::placeholder {
  color: var(--color-muted);
  opacity: 0.72;
}

.neu-textarea:focus {
  outline: none;
  box-shadow:
    inset 8px 8px 16px rgb(109 93 252 / 0.3),
    inset -8px -8px 16px var(--color-shadow-light);
}

.neu-textarea:focus-visible {
  outline: 2px solid var(--color-blurple);
  outline-offset: 3px;
}

.neu-card-link {
  background-color: var(--color-surface);
  border-radius: var(--radius-card);
  box-shadow: var(--shadow-extruded);
  transition: box-shadow 200ms ease-out, transform 200ms ease-out;
}

.neu-card-link:hover {
  color: var(--color-ink);
  box-shadow: var(--shadow-hover);
  transform: translateY(-2px);
}

.neu-card-link:active {
  box-shadow: var(--shadow-pressed);
  transform: translateY(0);
}

.neu-card-link:focus-visible {
  outline: 2px solid var(--color-blurple);
  outline-offset: 3px;
}

@media (prefers-reduced-motion: reduce) {
  .neu-card-link:hover {
    transform: none;
  }
}
</style>
