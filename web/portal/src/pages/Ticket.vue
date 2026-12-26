<script setup lang="ts">
import { computed, ref } from 'vue'
import { useRoute } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { useQueryClient } from '@tanstack/vue-query'
import { api, errorText, fmt, type Ticket, type TicketMessage } from '@linknest/api'
import { Alert, Badge, Button, Card, LoadState, type Tone } from '@linknest/ui'
import { Headset, SendHorizontal, UserRound } from 'lucide-vue-next'
import AppShell from '../components/AppShell.vue'
import PageHeader from '../components/PageHeader.vue'
import { useAuthed, useSubscription } from '../session'

type Detail = { ticket: Ticket; messages: TicketMessage[] }
const { t } = useI18n()
const route = useRoute()
const qc = useQueryClient()
const { serviceName } = useSubscription()
const id = computed(() => String(route.params.id))
const q = useAuthed(['me', 'ticket', id], () => api.get<Detail>('/api/v1/me/tickets/{id}', { params: { id: id.value } }), { refetchInterval: 30_000 })
const tone: Record<string, Tone> = { open: 'warn', replied: 'ok', closed: 'neutral' }
const body = ref('')
const busy = ref('')
const error = ref('')

async function act(kind: 'send' | 'close') {
  error.value = ''
  busy.value = kind
  try {
    const d =
      kind === 'send'
        ? await api.post<Detail>('/api/v1/me/tickets/{id}/messages', { params: { id: id.value }, body: { body: body.value.trim() } })
        : await api.post<Detail>('/api/v1/me/tickets/{id}:close', { params: { id: id.value } })
    qc.setQueryData(['me', 'ticket', id], d)
    qc.invalidateQueries({ queryKey: ['me', 'tickets'] })
    if (kind === 'send') body.value = ''
  } catch (e) {
    error.value = errorText(e)
  } finally {
    busy.value = ''
  }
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
        <PageHeader :title="q.data.value.ticket.subject" :back="{ name: 'tickets' }" :back-label="t('tickets.back')">
          <template #action>
            <Badge :tone="tone[q.data.value.ticket.status]">
              {{ t(`tickets.status.${q.data.value.ticket.status}`) }}
            </Badge>
          </template>
        </PageHeader>

        <ol class="flex flex-col gap-8">
          <li
            v-for="m in q.data.value.messages"
            :key="m.id"
            :class="[
              'flex flex-col gap-4 sm:flex-row sm:items-start sm:gap-6',
              m.author === 'user' ? 'items-end sm:flex-row-reverse' : 'items-start',
            ]"
          >
            <div :class="['flex items-center gap-4 sm:contents', m.author === 'user' ? 'flex-row-reverse' : '']">
              <span
                aria-hidden="true"
                :class="[
                  'inline-flex size-10 shrink-0 items-center justify-center rounded-pill bg-surface sm:size-12',
                  m.author === 'user' ? 'text-blurple shadow-extruded' : 'text-mint shadow-inset',
                ]"
              >
                <component :is="m.author === 'user' ? UserRound : Headset" class="size-5" />
              </span>
              <p class="flex flex-wrap items-center gap-x-2 text-xs text-muted sm:hidden">
                <span :class="['font-medium', m.author === 'user' ? 'text-blurple' : 'text-ink']">
                  {{ m.author === 'user' ? t('tickets.you') : t('tickets.support') }}
                </span>
                <span aria-hidden="true">·</span>
                <span class="tabular">{{ fmt.dateTime(m.created_at) }}</span>
              </p>
            </div>

            <div
              :class="[
                'flex min-w-0 max-w-full flex-col gap-2 sm:max-w-[78%]',
                m.author === 'user' ? 'items-end' : 'items-start',
              ]"
            >
              <p
                :class="[
                  'hidden px-2 text-xs text-muted sm:flex sm:items-center sm:gap-2',
                  m.author === 'user' ? 'flex-row-reverse' : '',
                ]"
              >
                <span :class="['font-medium', m.author === 'user' ? 'text-blurple' : 'text-ink']">
                  {{ m.author === 'user' ? t('tickets.you') : t('tickets.support') }}
                </span>
                <span aria-hidden="true">·</span>
                <span class="tabular">{{ fmt.dateTime(m.created_at) }}</span>
              </p>
              <div
                :class="[
                  'max-w-full rounded-card bg-surface px-6 py-4 text-sm leading-relaxed text-ink whitespace-pre-wrap break-words sm:px-8 sm:py-6',
                  m.author === 'user' ? 'shadow-inset' : 'shadow-extruded',
                ]"
              >{{ m.body }}</div>
            </div>
          </li>
        </ol>

        <Alert v-if="q.data.value.ticket.status === 'closed'" tone="accent">{{ t('tickets.closed') }}</Alert>

        <Card as="form" class="flex flex-col gap-6 p-6 sm:p-8" @submit.prevent="act('send')">
          <div class="flex flex-col gap-2">
            <label class="sr-only" for="reply">{{ t('tickets.reply') }}</label>
            <textarea
              id="reply"
              v-model="body"
              rows="4"
              maxlength="5000"
              class="neu-textarea"
              :placeholder="t('tickets.reply')"
            />
            <span class="self-end text-xs text-muted tabular">{{ body.length }} / 5000</span>
          </div>

          <Alert v-if="error">{{ error }}</Alert>

          <div class="flex flex-col-reverse gap-4 sm:flex-row sm:items-center sm:justify-between">
            <Button
              v-if="q.data.value.ticket.status !== 'closed'"
              variant="ghost"
              class="neu-close-btn min-h-11 w-full sm:w-auto"
              :loading="busy === 'close'"
              @click="act('close')"
            >
              {{ t('tickets.close') }}
            </Button>
            <span v-else class="hidden sm:block" />
            <Button
              type="submit"
              variant="primary"
              class="min-h-11 w-full px-6 sm:w-auto"
              :loading="busy === 'send'"
              :disabled="!body.trim()"
            >
              <SendHorizontal v-if="busy !== 'send'" class="size-4" aria-hidden="true" />{{ t('tickets.send') }}
            </Button>
          </div>
        </Card>
      </div>
    </LoadState>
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

.neu-close-btn,
.neu-close-btn:hover {
  color: var(--color-coral);
}
</style>
