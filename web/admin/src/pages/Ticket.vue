<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import { usePageQuery } from '@linknest/ui'
import { useQueryClient } from '@tanstack/vue-query'
import { toast } from 'vue-sonner'
import { api, errorText, fmt, type TicketDetail } from '@linknest/api'
import { Alert, Badge, Button, Card, LoadState, Section, StatusDot } from '@linknest/ui'
import ChangeDialog from '../components/ChangeDialog.vue'
import PageHeader from '../components/PageHeader.vue'
import { orderStatuses, ticketStates, userStates } from '../lib/labels'

const route = useRoute()
const qc = useQueryClient()
const id = computed(() => String(route.params.id))
const q = usePageQuery({
  queryKey: ['ticket', id],
  queryFn: () => api.get<TicketDetail>('/api/v1/tickets/{id}', { params: { id: id.value } }),
  refetchInterval: 20_000,
})
const t = computed(() => q.data.value)

const body = ref('')
const fromDraft = ref(false)
const closeAfter = ref(false)
const busy = ref(false)
const error = ref('')
// 有草稿且还没开始写时，把草稿放进编辑框
watch(
  () => t.value?.draft?.body,
  (d) => {
    if (d && !body.value) {
      body.value = d
      fromDraft.value = true
    }
  },
  { immediate: true },
)

async function send() {
  error.value = ''
  busy.value = true
  try {
    const d = await api.post<TicketDetail>('/api/v1/tickets/{id}:reply', {
      params: { id: id.value },
      body: { body: body.value.trim(), from_draft: fromDraft.value && body.value.trim() !== '', close: closeAfter.value },
    })
    qc.setQueryData(['ticket', id], d)
    qc.invalidateQueries({ queryKey: ['tickets'] })
    body.value = ''
    fromDraft.value = false
    toast.success('回复已发送，用户会收到邮件通知')
  } catch (e) {
    error.value = errorText(e)
  } finally {
    busy.value = false
  }
}

const closeOpen = ref(false)
const closeRequest = () => ({ method: 'post' as const, path: '/api/v1/tickets/{id}:close', params: { id: id.value } })
</script>

<template>
  <LoadState :loading="q.isPending.value" :error="q.error.value" :message="q.error.value ? errorText(q.error.value) : undefined" @retry="q.refetch()">
    <div v-if="t" class="flex w-full min-w-0 flex-col gap-8">
      <PageHeader :title="t.ticket.subject">
        <template #crumbs>
          <p class="flex flex-wrap items-center gap-2 text-sm text-muted">
            <RouterLink :to="{ name: 'tickets' }" class="inline-flex min-h-11 items-center font-medium">工单</RouterLink>
            <span aria-hidden="true">/</span>
            <span class="whitespace-nowrap font-mono text-xs text-ink tabular">t_{{ t.ticket.id }}</span>
          </p>
          <div class="flex flex-wrap items-center gap-2">
            <Badge :tone="ticketStates[t.ticket.status]?.tone">{{ ticketStates[t.ticket.status]?.label }}</Badge>
            <Badge v-if="t.ticket.needs_human" tone="warn">等你处理</Badge>
          </div>
        </template>
        <Button v-if="t.ticket.status !== 'closed'" class="neu-danger-btn min-h-11 px-5" @click="closeOpen = true">关闭工单</Button>
      </PageHeader>

      <div class="grid grid-cols-1 items-start gap-8 lg:grid-cols-12">
        <div class="flex min-w-0 flex-col gap-8 lg:col-span-8">
          <Alert v-if="t.ticket.needs_human" tone="warn">Agent 标为等你处理：{{ t.ticket.needs_human_reason }}</Alert>

          <ol class="flex flex-col gap-8">
            <li v-for="m in t.messages" :key="m.id" :class="['flex', m.author === 'operator' ? 'justify-end' : 'justify-start']">
              <Card class="flex w-full max-w-[94%] flex-col gap-4 p-6 sm:max-w-[85%] md:p-8">
                <p class="flex flex-wrap items-center gap-2 text-xs text-muted">
                  <span v-if="m.author === 'operator'" class="inline-flex items-center gap-2 font-medium text-blurple">
                    <span class="size-2 shrink-0 rounded-pill bg-blurple" aria-hidden="true" />
                    运营者 {{ m.operator ?? '' }}
                  </span>
                  <span v-else class="font-medium text-ink">用户</span>
                  <span aria-hidden="true">·</span>
                  <span class="whitespace-nowrap tabular">{{ fmt.dateTime(m.created_at) }}</span>
                  <template v-if="m.drafted_by">
                    <span aria-hidden="true">·</span>
                    <span>草稿来自 {{ m.drafted_by }}</span>
                  </template>
                </p>
                <p class="whitespace-pre-wrap break-words text-sm leading-relaxed text-ink">{{ m.body }}</p>
              </Card>
            </li>
          </ol>

          <Card as="section" aria-labelledby="reply-h" class="flex flex-col gap-6 p-6 md:p-8">
            <div class="flex flex-wrap items-baseline justify-between gap-2">
              <h2 id="reply-h" class="text-lg font-semibold text-ink">回复</h2>
              <span v-if="t.draft" class="text-xs text-muted tabular">草稿由 {{ t.draft.drafted_by }} 于 {{ fmt.dateTime(t.draft.updated_at) }} 保存</span>
            </div>

            <div v-if="t.draft?.basis?.length" class="neu-well flex flex-col gap-2 p-4 text-sm text-ink">
              <p class="text-xs font-medium tracking-[0.08em] text-muted">草稿依据</p>
              <ul class="list-disc space-y-1 pl-5 text-sm">
                <li v-for="b in t.draft.basis" :key="b" class="break-words">{{ b }}</li>
              </ul>
            </div>

            <div class="flex flex-col gap-2">
              <label class="sr-only" for="reply-body">回复内容</label>
              <textarea
                id="reply-body"
                v-model="body"
                rows="7"
                maxlength="5000"
                class="neu-field resize-y"
                placeholder="写给用户的回复"
              />
              <p v-if="fromDraft" class="text-xs text-muted">内容来自 Agent 草稿，发送前请核对：不要承诺需要审批的结果（退款、改价）。</p>
            </div>

            <label class="inline-flex min-h-11 cursor-pointer items-center gap-4 self-start select-none text-sm text-ink">
              <input v-model="closeAfter" type="checkbox" class="neu-toggle" />
              <span>发送后关闭工单</span>
            </label>

            <Alert v-if="error">{{ error }}</Alert>

            <div class="flex justify-end">
              <Button variant="primary" class="min-h-11 w-full px-6 sm:w-auto" :loading="busy" :disabled="!body.trim()" @click="send">发送给用户</Button>
            </div>
          </Card>
        </div>

        <aside aria-label="用户上下文" class="flex min-w-0 flex-col gap-8 lg:col-span-4">
          <Card as="section" class="flex flex-col gap-6 p-6 md:p-8">
            <div class="flex flex-wrap items-start justify-between gap-4">
              <h2 class="min-w-0 flex-1 text-base font-semibold text-ink break-all">{{ t.context.user.email }}</h2>
              <Badge :tone="userStates[t.context.user.state]?.tone">{{ userStates[t.context.user.state]?.label }}</Badge>
            </div>

            <dl class="neu-well grid grid-cols-[auto_1fr] gap-x-4 gap-y-2 p-4 text-sm">
              <dt class="text-muted">套餐</dt>
              <dd class="min-w-0 text-ink break-words">{{ t.context.user.plan?.name ?? '无' }}</dd>
              <dt class="text-muted">到期</dt>
              <dd class="min-w-0 whitespace-nowrap text-ink tabular">{{ t.context.user.expires_at ? fmt.date(t.context.user.expires_at) : '长期' }}</dd>
              <dt class="text-muted">本月流量</dt>
              <dd class="min-w-0 text-ink tabular">
                <span class="whitespace-nowrap">{{ fmt.bytes(t.context.user.used_bytes) }}</span>
                <span class="mx-1 text-muted">/</span>
                <span class="whitespace-nowrap">{{ fmt.bytes(t.context.user.transfer_bytes) }}</span>
              </dd>
              <dt class="text-muted">余额</dt>
              <dd class="min-w-0 whitespace-nowrap font-medium text-ink tabular">{{ fmt.money(t.context.balance) }}</dd>
            </dl>

            <RouterLink :to="{ name: 'users', query: { id: String(t.context.user.id) } }" class="neu-link-btn">
              查看用户
            </RouterLink>
          </Card>

          <Section title="最近订单">
            <Card class="p-6">
              <ul class="flex flex-col gap-4 text-sm">
                <li
                  v-for="o in t.context.orders"
                  :key="o.id"
                  class="neu-well flex flex-col gap-2 p-4"
                >
                  <div class="flex flex-wrap items-center justify-between gap-2">
                    <RouterLink :to="{ name: 'orders', query: { id: o.trade_no } }" class="font-mono text-xs font-medium break-all tabular">
                      {{ o.trade_no }}
                    </RouterLink>
                    <Badge :tone="orderStatuses[o.status]?.tone">{{ orderStatuses[o.status]?.label }}</Badge>
                  </div>
                  <p class="text-sm text-ink">
                    {{ o.plan_name }} {{ o.period_name }}，<span class="whitespace-nowrap font-medium tabular">{{ fmt.money(o.total) }}</span>
                  </p>
                </li>
                <li v-if="t.context.orders.length === 0" class="text-sm text-muted">没有订单</li>
              </ul>
            </Card>
          </Section>

          <Section title="套餐里的节点">
            <Card class="p-6">
              <ul v-if="t.context.plan_nodes.length > 0" class="neu-well flex flex-col gap-2 p-2 text-sm">
                <li v-for="n in t.context.plan_nodes" :key="n.code">
                  <RouterLink
                    :to="{ name: 'node', params: { id: n.code } }"
                    class="neu-node-link flex min-h-11 items-center justify-between gap-4 rounded-button px-4 py-2 text-ink"
                  >
                    <span class="min-w-0 break-words font-medium">{{ n.name }}</span>
                    <StatusDot :state="n.state" />
                  </RouterLink>
                </li>
              </ul>
              <p v-else class="text-sm text-muted">没有节点</p>
            </Card>
          </Section>
        </aside>
      </div>

      <ChangeDialog v-model:open="closeOpen" title="关闭工单" :request="closeRequest" confirm-only />
    </div>
  </LoadState>
</template>

<style scoped>
.neu-danger-btn {
  color: var(--color-coral);
}

.neu-danger-btn:hover {
  color: var(--color-coral);
}

.neu-field {
  width: 100%;
  border: 0;
  border-radius: var(--radius-input);
  background-color: var(--color-surface);
  color: var(--color-ink);
  font-size: var(--text-sm);
  line-height: 1.6;
  padding: 12px 16px;
  box-shadow: var(--shadow-inset);
  outline: none;
  transition: box-shadow 200ms ease-out;
}

.neu-field::placeholder {
  color: var(--color-muted);
  opacity: 0.78;
}

.neu-field:focus {
  box-shadow:
    inset 8px 8px 16px rgb(109 93 252 / 0.3),
    inset -8px -8px 16px var(--color-shadow-light);
}

.neu-field:focus-visible {
  outline: 2px solid var(--color-blurple);
  outline-offset: 3px;
}

.neu-well {
  border-radius: var(--radius-input);
  background-color: var(--color-surface);
  box-shadow: var(--shadow-inset);
}

.neu-toggle {
  appearance: none;
  position: relative;
  width: 52px;
  height: 32px;
  flex-shrink: 0;
  border: 0;
  border-radius: var(--radius-input);
  background-color: var(--color-surface);
  box-shadow: var(--shadow-inset);
  cursor: pointer;
  transition: box-shadow 200ms ease-out;
}

.neu-toggle::after {
  content: "";
  position: absolute;
  top: 4px;
  left: 4px;
  width: 24px;
  height: 24px;
  border-radius: var(--radius-pill);
  background-color: var(--color-surface);
  box-shadow: var(--shadow-extruded);
  transition: transform 200ms ease-out, background-color 200ms ease-out, box-shadow 200ms ease-out;
}

.neu-toggle:checked::after {
  transform: translateX(20px);
  background-color: var(--color-blurple);
  box-shadow: var(--shadow-hover);
}

.neu-toggle:focus-visible {
  outline: 2px solid var(--color-blurple);
  outline-offset: 3px;
}

.neu-link-btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  min-height: 44px;
  padding: 0 20px;
  border-radius: var(--radius-button);
  background-color: var(--color-surface);
  color: var(--color-blurple);
  font-size: var(--text-sm);
  font-weight: 500;
  text-decoration: none;
  box-shadow: var(--shadow-extruded);
  transition: box-shadow 200ms ease-out, color 200ms ease-out;
}

.neu-link-btn:hover {
  color: var(--color-blurple);
  box-shadow: var(--shadow-hover);
}

.neu-link-btn:active {
  box-shadow: var(--shadow-pressed);
}

.neu-link-btn:focus-visible {
  outline: 2px solid var(--color-blurple);
  outline-offset: 3px;
}

.neu-node-link {
  background-color: transparent;
  box-shadow: none;
  text-decoration: none;
  transition: box-shadow 200ms ease-out, color 200ms ease-out, background-color 200ms ease-out;
}

.neu-node-link:hover {
  background-color: var(--color-surface);
  color: var(--color-blurple);
  box-shadow: var(--shadow-hover);
}

.neu-node-link:active {
  background-color: var(--color-surface);
  box-shadow: var(--shadow-pressed);
}

.neu-node-link:focus-visible {
  outline: 2px solid var(--color-blurple);
  outline-offset: 3px;
}
</style>
