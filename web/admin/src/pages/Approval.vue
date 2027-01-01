<script setup lang="ts">
import { computed, ref } from 'vue'
import { useRoute } from 'vue-router'
import { usePageQuery } from '@linknest/ui'
import { useQueryClient } from '@tanstack/vue-query'
import { toast } from 'vue-sonner'
import { api, errorText, fmt, type ApprovalDetail } from '@linknest/api'
import { Alert, Badge, Button, Card, Code, Dialog, LoadState, Section } from '@linknest/ui'
import PageHeader from '../components/PageHeader.vue'
import Table from '../components/Table.vue'
import { approve, passkeyError, supported } from '../lib/passkey'
import { approvalStates, entries, fieldName, fields, risks, show, subjectKinds } from '../lib/labels'

const route = useRoute()
const qc = useQueryClient()
const id = computed(() => String(route.params.id))
// CLI 运行 linknest approval approve <id> 时打开 ?via=cli，审计里记为「CLI 拉起的 passkey」
const fromCLI = computed(() => route.query.via === 'cli')
const q = usePageQuery({
  queryKey: ['approval', id],
  queryFn: () => api.get<ApprovalDetail>('/api/v1/approvals/{id}', { params: { id: id.value } }),
  refetchInterval: (query) => (query.state.data?.status === 'pending' ? 10_000 : false),
})
const busy = ref<'approve' | 'reject' | ''>('')
const error = ref('')
const rejectOpen = ref(false)
const reason = ref('')

const a = computed(() => q.data.value)
const expired = computed(() => !!a.value && a.value.status === 'pending' && new Date(a.value.expires_at) < new Date())
const status = computed(() => (expired.value ? 'expired' : a.value?.status ?? 'pending'))
const escalated = computed(() => a.value && a.value.change.declared_risk !== a.value.change.risk)
// 多人审批：已批准的人；需要一次性码的审批，码经 Telegram 私聊发给自己
const votes = computed(() => a.value?.votes ?? [])
const code = ref('')
const codeSent = ref('')
async function sendCode() {
  error.value = ''
  try {
    const r = await api.post<{ expires_at: string; note: string }>('/api/v1/approvals/{id}:send-code', { params: { id: id.value } })
    codeSent.value = r.note
    toast.success('一次性码已发到你的 Telegram')
  } catch (e) {
    error.value = errorText(e)
  }
}

async function doApprove() {
  error.value = ''
  busy.value = 'approve'
  try {
    const d = await approve(id.value, fromCLI.value ? 'cli_passkey' : 'web', a.value?.needs_code ? code.value.trim() : undefined)
    qc.setQueryData(['approval', id], d)
    qc.invalidateQueries({ queryKey: ['approvals'] })
    qc.invalidateQueries({ queryKey: ['status'] })
    code.value = ''
    if (d.status === 'pending') toast.success(`已记下你的批准（${d.votes.length}/${d.required}），还需要其他运营者批准`)
    else toast.success(d.change.status === 'applied' ? '已批准并执行' : '已批准')
  } catch (e) {
    error.value = passkeyError(e) ?? errorText(e)
    q.refetch()
  } finally {
    busy.value = ''
  }
}

async function doReject() {
  error.value = ''
  busy.value = 'reject'
  try {
    const d = await api.post<ApprovalDetail>('/api/v1/approvals/{id}:reject', { params: { id: id.value }, body: { reason: reason.value.trim() } })
    qc.setQueryData(['approval', id], d)
    qc.invalidateQueries({ queryKey: ['approvals'] })
    rejectOpen.value = false
    toast('已拒绝')
  } catch (e) {
    error.value = errorText(e)
  } finally {
    busy.value = ''
  }
}

function targetText(t: { type: string; id: number; version: number }) {
  return `${{ plan: '套餐', node: '节点', user: '用户', template: '模板', machine: '机器', order: '订单', coupon: '优惠券', ticket: '工单', webhook: 'Webhook', automation: '规则', setting: '设置' }[t.type] ?? t.type} #${t.id}，版本 ${t.version}`
}
</script>

<template>
  <LoadState :loading="q.isPending.value" :error="q.error.value" :message="q.error.value ? errorText(q.error.value) : undefined" @retry="q.refetch()">
    <div v-if="a" class="flex min-w-0 flex-col gap-8 sm:gap-10">
      <PageHeader :title="a.change.summary">
        <template #crumbs>
          <p class="text-xs text-muted">
            <RouterLink :to="{ name: 'approvals' }">审批</RouterLink> / <span class="font-mono tabular">{{ a.approval_id }}</span>
          </p>
          <div class="flex flex-wrap items-center gap-3">
            <Badge :tone="risks[a.change.risk]?.tone">{{ risks[a.change.risk]?.label }}</Badge>
            <span v-if="escalated" class="text-xs text-muted">接口声明为{{ risks[a.change.declared_risk]?.label }}，因影响面升级</span>
            <Badge v-if="status !== 'pending'" :tone="approvalStates[status]?.tone">{{ approvalStates[status]?.label }}</Badge>
          </div>
        </template>
      </PageHeader>

      <div class="flex flex-wrap items-start gap-8">
        <div class="flex min-w-0 flex-[2_1_520px] flex-col gap-8 sm:gap-10">
          <Section title="影响范围">
            <div class="flex flex-col gap-8">
              <dl class="grid grid-cols-1 gap-8 sm:grid-cols-2">
                <Card class="flex flex-col gap-3 p-6 sm:p-8">
                  <dt class="text-xs font-medium tracking-[0.08em] text-muted">受影响用户</dt>
                  <dd class="whitespace-nowrap text-2xl font-semibold text-ink tabular">{{ fmt.num(a.change.impact.users) }}</dd>
                </Card>
                <Card class="flex flex-col gap-3 p-6 sm:p-8">
                  <dt class="text-xs font-medium tracking-[0.08em] text-muted">涉及节点</dt>
                  <dd class="whitespace-nowrap text-2xl font-semibold text-ink tabular">{{ fmt.num(a.change.impact.nodes) }}</dd>
                </Card>
              </dl>
              <Card v-if="a.change.risk_reason" as="dl" class="flex flex-col gap-2 p-6 sm:p-8">
                <dt class="flex items-center gap-2 text-xs font-medium tracking-[0.08em] text-muted">
                  <span class="neu-dot bg-coral" aria-hidden="true" />
                  升级原因
                </dt>
                <dd class="text-sm leading-relaxed text-ink">{{ a.change.risk_reason }}</dd>
              </Card>
            </div>
          </Section>

          <Section class="min-w-0" title="变更内容" meta="来自预演结果，批准后按这份计划执行">
            <Table :min-width="600" label="变更内容">
              <thead>
                <tr>
                  <th scope="col">字段</th>
                  <th scope="col">现在</th>
                  <th scope="col">批准后</th>
                </tr>
              </thead>
              <tbody>
                <tr v-for="d in a.change.diff ?? []" :key="d.field">
                  <th scope="row" class="w-36 !border-b-0 !text-sm !font-medium !text-ink">{{ fieldName(d.field) }}</th>
                  <td v-for="(v, i) in [d.before, d.after]" :key="i" :class="i === 0 ? 'text-muted' : 'text-ink'">
                    <dl v-if="fields(v)" class="grid grid-cols-[auto_1fr] gap-x-4 gap-y-1">
                      <template v-for="[k, x] in fields(v)" :key="k">
                        <dt class="text-muted">{{ k }}</dt>
                        <dd class="tabular">{{ x }}</dd>
                      </template>
                    </dl>
                    <template v-else>{{ show(v) }}</template>
                  </td>
                </tr>
                <tr v-if="a.change.targets?.length">
                  <th scope="row" class="w-36 !border-b-0 !text-sm !font-medium !text-ink">版本校验</th>
                  <td class="text-muted">
                    <span v-for="t in a.change.targets" :key="t.type + t.id" class="block tabular">{{ targetText(t) }}</span>
                  </td>
                  <td>执行时版本必须仍一致，否则作废</td>
                </tr>
              </tbody>
            </Table>
          </Section>

          <Section title="执行步骤">
            <Card as="ol" class="flex list-none flex-col gap-4 p-6 sm:p-8">
              <li v-for="(s, i) in a.change.plan" :key="i" class="flex items-start gap-4">
                <span class="neu-step-num tabular" aria-hidden="true">{{ i + 1 }}</span>
                <span class="pt-0.5 text-sm leading-relaxed text-ink">{{ s }}</span>
              </li>
            </Card>
          </Section>

          <Section v-if="a.change.result || a.change.error" title="执行结果">
            <Alert v-if="a.change.error">{{ a.change.error }}</Alert>
            <Code v-else :text="JSON.stringify(a.change.result, null, 2)" block />
          </Section>
        </div>

        <aside aria-label="审批信息" class="flex min-w-0 flex-[1_1_320px] flex-col gap-8 lg:sticky lg:top-8">
          <Card as="section" aria-labelledby="decide-h" class="flex flex-col gap-5 p-6 sm:p-8">
            <div class="flex flex-col gap-1">
              <h2 id="decide-h" class="flex items-center gap-2 text-lg font-semibold text-ink">
                <span
                  class="neu-dot"
                  :class="status === 'approved' ? 'bg-mint' : status === 'pending' ? 'bg-blurple' : 'bg-coral'"
                  aria-hidden="true"
                />
                {{ status === 'pending' ? '你的决定' : '结果' }}
              </h2>
              <p v-if="status === 'pending'" class="text-xs text-muted tabular">{{ fmt.until(a.expires_at) }}过期（{{ fmt.time(a.expires_at) }}）</p>
            </div>

            <template v-if="status === 'pending'">
              <Alert v-if="fromCLI" tone="accent">这是 linknest CLI 拉起的确认页。批准后回到终端，CLI 会自动继续。</Alert>
              <Alert v-if="!supported()" tone="warn">这个浏览器不支持 passkey，用 Telegram 卡片批准。</Alert>

              <div v-if="a.required > 1" class="neu-well flex flex-col gap-2 p-4 text-xs">
                <p class="font-medium text-ink tabular">需要 {{ a.required }} 名运营者批准，已批准 {{ votes.length }} 名</p>
                <p v-for="v in votes" :key="v.operator" class="text-muted tabular">{{ v.operator }}，经{{ entries[v.via] ?? v.via }}，{{ fmt.dateTime(v.at) }}</p>
              </div>

              <div v-if="a.needs_code" class="neu-well flex flex-col gap-4 p-4">
                <p class="text-xs leading-relaxed text-ink">这类操作除了 passkey，还要输入私聊发到你 Telegram 的一次性码。码只在这里输入，不要告诉任何人或 Agent。</p>
                <div class="flex flex-col gap-3 sm:flex-row sm:items-center">
                  <label class="sr-only" for="otp">一次性码</label>
                  <input id="otp" v-model="code" inputmode="numeric" autocomplete="one-time-code" maxlength="6" placeholder="6 位数字" class="neu-input min-w-0 flex-1 font-mono tracking-widest tabular" />
                  <Button class="shrink-0" @click="sendCode">发送一次性码</Button>
                </div>
                <p v-if="codeSent" class="text-xs text-muted">{{ codeSent }}</p>
              </div>

              <Alert v-if="error">{{ error }}</Alert>

              <div class="flex flex-col gap-4">
                <Button variant="primary" size="lg" block :loading="busy === 'approve'" :disabled="!!busy || !supported() || (a.needs_code && code.trim().length !== 6)" @click="doApprove">用 passkey 批准</Button>
                <Button size="lg" block :disabled="!!busy" @click="rejectOpen = true">拒绝</Button>
              </div>

              <p class="text-xs leading-relaxed text-muted">这次批准只对这一个变更有效。执行时如果相关对象已被改过，批准会作废，需要重新发起。</p>

              <div class="neu-divider" aria-hidden="true" />

              <div class="flex flex-col gap-2 text-xs leading-relaxed text-muted">
                <p>{{ a.needs_code ? '这类审批不能在 Telegram 卡片里批准。' : '不在电脑前？Telegram 里的审批卡片同样可以批准。' }}在终端里也可以运行：</p>
                <Code :text="`linknest approval approve ${a.approval_id}`" block />
              </div>
            </template>

            <template v-else>
              <p class="text-sm leading-relaxed text-ink">
                {{ approvalStates[status]?.label }}<template v-if="a.decided_by">，由 {{ a.decided_by }} 经{{ entries[a.decided_via ?? ''] ?? a.decided_via }}操作</template>
                <template v-if="a.decided_at">（<span class="tabular">{{ fmt.dateTime(a.decided_at) }}</span>）</template>
              </p>
              <p v-if="a.reason" class="neu-well p-4 text-xs leading-relaxed text-muted">原因：{{ a.reason }}</p>
              <p v-if="status === 'expired'" class="text-xs leading-relaxed text-muted">审批已过期，变更没有执行。需要的话让发起方重新预演。</p>
            </template>
          </Card>

          <Card as="section" aria-labelledby="who-h" class="flex flex-col gap-5 p-6 sm:p-8">
            <h2 id="who-h" class="text-lg font-semibold text-ink">发起方</h2>
            <figure v-if="a.instruction" class="flex flex-col gap-2">
              <figcaption class="text-xs font-medium tracking-[0.08em] text-muted">原始指令</figcaption>
              <blockquote class="neu-well p-4 text-sm leading-relaxed text-ink">{{ a.instruction }}</blockquote>
            </figure>
            <dl class="grid grid-cols-[auto_1fr] gap-x-5 gap-y-3 text-sm">
              <dt class="text-muted">凭证</dt>
              <dd class="text-ink">{{ subjectKinds[a.requester.kind] ?? a.requester.kind }}，{{ a.requester.label }}</dd>
              <template v-if="a.requester.actor_claim">
                <dt class="text-muted">调用方自报</dt>
                <dd class="text-ink">{{ a.requester.actor_claim }}</dd>
              </template>
              <dt class="text-muted">入口</dt>
              <dd class="text-ink">{{ entries[a.requester.entry] ?? a.requester.entry }}</dd>
              <dt class="text-muted">变更计划</dt>
              <dd class="break-all font-mono text-xs text-ink tabular">{{ a.change.change_id }}</dd>
              <dt class="text-muted">发起时间</dt>
              <dd class="flex flex-wrap gap-x-2 text-ink tabular">
                <span class="whitespace-nowrap">{{ fmt.date(a.created_at) }}</span>
                <span class="whitespace-nowrap">{{ fmt.time(a.created_at, true) }}</span>
              </dd>
            </dl>
          </Card>
        </aside>
      </div>

      <Dialog v-model:open="rejectOpen" title="拒绝这个变更？" description="变更不会执行。发起的会话会收到拒绝结果和你写的原因。">
        <form class="flex flex-col gap-5" @submit.prevent="doReject">
          <label class="flex flex-col gap-2">
            <span class="text-sm font-medium text-ink">原因（可选）</span>
            <textarea v-model="reason" rows="3" maxlength="500" class="neu-textarea" />
          </label>
          <Alert v-if="error">{{ error }}</Alert>
          <div class="flex flex-wrap justify-end gap-4">
            <Button @click="rejectOpen = false">取消</Button>
            <Button type="submit" variant="danger" :loading="busy === 'reject'">拒绝</Button>
          </div>
        </form>
      </Dialog>
    </div>
  </LoadState>
</template>

<style scoped>
.neu-dot {
  display: inline-block;
  width: 8px;
  height: 8px;
  flex-shrink: 0;
  border-radius: 999px;
}

.neu-well {
  border-radius: 16px;
  background: var(--color-surface);
  box-shadow: var(--shadow-inset);
}

.neu-step-num {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 28px;
  height: 28px;
  flex-shrink: 0;
  border-radius: 999px;
  background: var(--color-surface);
  box-shadow: var(--shadow-inset);
  color: var(--color-blurple);
  font-size: var(--text-xs);
  font-weight: 600;
}

.neu-divider {
  width: 100%;
  height: 2px;
  border-radius: 999px;
  box-shadow: inset 1px 1px 2px #b8bcc2, inset -1px -1px 2px #ffffff;
}

.neu-input,
.neu-textarea {
  width: 100%;
  border: none;
  border-radius: 16px;
  background: var(--color-surface);
  color: var(--color-ink);
  font-size: var(--text-sm);
  line-height: 1.6;
  box-shadow: var(--shadow-inset);
  transition: box-shadow 200ms ease-out;
}

.neu-input {
  min-height: 44px;
  padding: 12px 16px;
}

.neu-textarea {
  padding: 12px 16px;
  resize: vertical;
}

.neu-input::placeholder,
.neu-textarea::placeholder {
  color: var(--color-muted);
}

.neu-input:focus,
.neu-textarea:focus {
  outline: none;
  box-shadow: inset 8px 8px 16px rgb(109 93 252 / 0.3), inset -8px -8px 16px #ffffff;
}

.neu-input:focus-visible,
.neu-textarea:focus-visible {
  outline: 2px solid var(--color-blurple);
  outline-offset: 3px;
}

@media (prefers-reduced-motion: reduce) {
  .neu-input,
  .neu-textarea {
    transition: none;
  }
}
</style>
