<script setup lang="ts">
import { computed, ref } from 'vue'
import { usePageQuery } from '@linknest/ui'
import { toast } from 'vue-sonner'
import { api, errorText, fmt, type AutomationRule, type List, type Webhook } from '@linknest/api'
import { Badge, Button, Card, Code, Dialog, Empty, Field, LoadState, Section } from '@linknest/ui'
import ChangeDialog from '../components/ChangeDialog.vue'
import PageHeader from '../components/PageHeader.vue'
import Table from '../components/Table.vue'
import type { ChangeRequest } from '../lib/change'
import { automationActions, eventKinds } from '../lib/labels'

const hooks = usePageQuery({ queryKey: ['webhooks'], queryFn: () => api.get<List<Webhook>>('/api/v1/webhooks') })
const rules = usePageQuery({ queryKey: ['automations'], queryFn: () => api.get<List<AutomationRule>>('/api/v1/automations') })
const kindNames = (ks: string[]) => (ks.length ? ks.map((k) => eventKinds[k] ?? k).join('、') : '全部事件')

// Webhook
const hookOpen = ref(false)
const hook = ref({ name: '', url: '', kinds: [] as string[] })
function openHook() {
  hook.value = { name: '', url: '', kinds: [] }
  hookOpen.value = true
}
const hookRequest = (): ChangeRequest => ({ method: 'post', path: '/api/v1/webhooks', body: { name: hook.value.name.trim(), url: hook.value.url.trim(), kinds: hook.value.kinds } })
const deleting = ref<{ title: string; req: ChangeRequest }>()
const deleteOpen = ref(false)
function del(title: string, req: ChangeRequest) {
  deleting.value = { title, req }
  deleteOpen.value = true
}
const secret = ref('')
const secretOpen = ref(false)
async function showSecret(w: Webhook) {
  try {
    secret.value = (await api.get<{ secret: string }>('/api/v1/webhooks/{id}/secret', { params: { id: w.id } })).secret
    secretOpen.value = true
  } catch (e) {
    toast.error(errorText(e))
  }
}

// 自动处置规则
const examples: Record<string, string> = {
  email_user: JSON.stringify({ subject: '{{service}} 订阅即将到期', body: '{{email}}，{{message}}。续费：{{portal_url}}/buy' }, null, 2),
  operation: JSON.stringify({ kind: 'user.reset_token', params: { user: '{{subject_id}}' } }, null, 2),
  replace_offline_node: JSON.stringify({ standby_tag: 'standby' }, null, 2),
}
const ruleOpen = ref(false)
const rule = ref({ name: '', event: 'user_expiring', action: 'email_user', params: examples.email_user })
function openRule() {
  rule.value = { name: '', event: 'user_expiring', action: 'email_user', params: examples.email_user }
  ruleOpen.value = true
}
function ruleRequest(): ChangeRequest {
  let params: unknown
  try {
    params = JSON.parse(rule.value.params || '{}')
  } catch {
    throw new Error('动作参数不是合法 JSON')
  }
  return { method: 'post', path: '/api/v1/automations', body: { name: rule.value.name.trim(), event: rule.value.event, action: rule.value.action, params } }
}
const toggling = ref<AutomationRule>()
const toggleOpen = ref(false)
function toggle(r: AutomationRule) {
  toggling.value = r
  toggleOpen.value = true
}
const toggleRequest = (): ChangeRequest => ({ method: 'patch', path: '/api/v1/automations/{id}', params: { id: toggling.value!.id }, body: { enabled: !toggling.value!.enabled } })
const eventList = computed(() => Object.entries(eventKinds))
const placeholderHelp = '邮件可用 {{email}} {{message}} {{service}} {{portal_url}}；变更参数可用 {{subject_id}} 和 {{payload.字段}}。'
</script>

<template>
  <div class="flex w-full min-w-0 flex-col gap-12">
    <PageHeader title="集成" lead="事件推送到外部系统（例如常驻的 Agent 运行器），以及系统自动执行的处置规则。两者都会长期生效，新建需要审批。" />

    <Section title="Webhook" meta="每次推送带 X-LinkNest-Signature: sha256=HMAC(密钥, 时间戳.请求体)">
      <template #action>
        <Button size="sm" variant="primary" class="min-h-11 px-5" @click="openHook">新建 Webhook</Button>
      </template>

      <LoadState
        :loading="hooks.isPending.value"
        :error="hooks.error.value"
        :message="hooks.error.value ? errorText(hooks.error.value) : undefined"
        @retry="hooks.refetch()"
      >
        <div class="hidden md:block">
          <Table :min-width="760" label="Webhook">
            <thead>
              <tr>
                <th>名称</th>
                <th>地址</th>
                <th>事件</th>
                <th>最近推送</th>
                <th class="!text-right" />
              </tr>
            </thead>
            <tbody>
              <tr v-for="w in hooks.data.value?.items ?? []" :key="w.id">
                <td class="whitespace-nowrap font-medium text-ink">{{ w.name }}</td>
                <td class="min-w-[200px] font-mono text-xs text-ink break-all">{{ w.url }}</td>
                <td class="text-sm text-ink">{{ kindNames(w.kinds) }}</td>
                <td class="whitespace-nowrap text-sm text-muted tabular">
                  {{ w.last_status || '—' }}<template v-if="w.last_delivery_at">，{{ fmt.ago(w.last_delivery_at) }}</template>
                </td>
                <td class="whitespace-nowrap text-right">
                  <div class="inline-flex items-center justify-end gap-2">
                    <Button size="sm" variant="ghost" class="min-h-11" @click="showSecret(w)">签名密钥</Button>
                    <Button
                      size="sm"
                      variant="ghost"
                      class="neu-danger-btn min-h-11"
                      @click="del(`删除 Webhook ${w.name}`, { method: 'delete', path: '/api/v1/webhooks/{id}', params: { id: w.id } })"
                    >
                      删除
                    </Button>
                  </div>
                </td>
              </tr>
              <tr v-if="(hooks.data.value?.items ?? []).length === 0">
                <td colspan="5"><Empty title="没有 Webhook" /></td>
              </tr>
            </tbody>
          </Table>
        </div>

        <div class="flex flex-col gap-8 md:hidden">
          <Card v-if="(hooks.data.value?.items ?? []).length === 0" class="p-6">
            <Empty title="没有 Webhook" />
          </Card>
          <article
            v-for="w in hooks.data.value?.items ?? []"
            :key="w.id"
            class="flex flex-col gap-4 rounded-card bg-surface p-6 shadow-extruded"
          >
            <div class="flex flex-wrap items-baseline justify-between gap-2">
              <h3 class="text-base font-medium text-ink break-words">{{ w.name }}</h3>
              <span class="whitespace-nowrap text-xs text-muted tabular">
                {{ w.last_status || '—' }}<template v-if="w.last_delivery_at">，{{ fmt.ago(w.last_delivery_at) }}</template>
              </span>
            </div>

            <dl class="neu-well flex flex-col gap-4 p-4 text-xs">
              <div class="flex flex-col gap-2">
                <dt class="text-muted">地址</dt>
                <dd class="font-mono text-ink break-all">{{ w.url }}</dd>
              </div>
              <div class="flex flex-col gap-2">
                <dt class="text-muted">事件</dt>
                <dd class="text-ink">{{ kindNames(w.kinds) }}</dd>
              </div>
            </dl>

            <div class="flex flex-wrap items-center justify-end gap-4">
              <Button size="sm" variant="ghost" class="min-h-11" @click="showSecret(w)">签名密钥</Button>
              <Button
                size="sm"
                variant="ghost"
                class="neu-danger-btn min-h-11"
                @click="del(`删除 Webhook ${w.name}`, { method: 'delete', path: '/api/v1/webhooks/{id}', params: { id: w.id } })"
              >
                删除
              </Button>
            </div>
          </article>
        </div>
      </LoadState>
    </Section>

    <Section title="自动处置规则" meta="以系统身份走变更计划：动作被判为敏感时只生成审批，由人批准">
      <template #action>
        <Button size="sm" variant="primary" class="min-h-11 px-5" @click="openRule">新建规则</Button>
      </template>

      <LoadState
        :loading="rules.isPending.value"
        :error="rules.error.value"
        :message="rules.error.value ? errorText(rules.error.value) : undefined"
        @retry="rules.refetch()"
      >
        <div class="hidden md:block">
          <Table :min-width="780" label="自动处置规则">
            <thead>
              <tr>
                <th>规则</th>
                <th>事件</th>
                <th>动作</th>
                <th>状态</th>
                <th>最近结果</th>
                <th class="!text-right" />
              </tr>
            </thead>
            <tbody>
              <tr v-for="r in rules.data.value?.items ?? []" :key="r.id">
                <td class="whitespace-nowrap font-medium text-ink">{{ r.name }}</td>
                <td class="whitespace-nowrap text-sm text-ink">{{ eventKinds[r.event] ?? r.event }}</td>
                <td class="whitespace-nowrap text-sm text-ink">{{ automationActions[r.action] ?? r.action }}</td>
                <td class="whitespace-nowrap">
                  <Badge :tone="r.enabled ? 'ok' : 'neutral'">{{ r.enabled ? '启用' : '停用' }}</Badge>
                </td>
                <td class="text-sm text-muted tabular">
                  {{ r.last_result || '还没触发过' }}<template v-if="r.last_fired_at">（{{ fmt.ago(r.last_fired_at) }}）</template>
                </td>
                <td class="whitespace-nowrap text-right">
                  <div class="inline-flex items-center justify-end gap-2">
                    <Button size="sm" variant="ghost" class="min-h-11" @click="toggle(r)">{{ r.enabled ? '停用' : '启用' }}</Button>
                    <Button
                      size="sm"
                      variant="ghost"
                      class="neu-danger-btn min-h-11"
                      @click="del(`删除规则 ${r.name}`, { method: 'delete', path: '/api/v1/automations/{id}', params: { id: r.id } })"
                    >
                      删除
                    </Button>
                  </div>
                </td>
              </tr>
              <tr v-if="(rules.data.value?.items ?? []).length === 0">
                <td colspan="6">
                  <Empty title="没有规则">例如：用户即将到期时发提醒邮件；节点掉线时用同地区的备用节点顶上。</Empty>
                </td>
              </tr>
            </tbody>
          </Table>
        </div>

        <div class="flex flex-col gap-8 md:hidden">
          <Card v-if="(rules.data.value?.items ?? []).length === 0" class="p-6">
            <Empty title="没有规则">例如：用户即将到期时发提醒邮件；节点掉线时用同地区的备用节点顶上。</Empty>
          </Card>
          <article
            v-for="r in rules.data.value?.items ?? []"
            :key="r.id"
            class="flex flex-col gap-4 rounded-card bg-surface p-6 shadow-extruded"
          >
            <div class="flex flex-wrap items-center justify-between gap-2">
              <h3 class="text-base font-medium text-ink break-words">{{ r.name }}</h3>
              <Badge :tone="r.enabled ? 'ok' : 'neutral'">{{ r.enabled ? '启用' : '停用' }}</Badge>
            </div>

            <dl class="neu-well grid grid-cols-[auto_1fr] gap-x-4 gap-y-2 p-4 text-xs">
              <dt class="text-muted">事件</dt>
              <dd class="min-w-0 text-ink">{{ eventKinds[r.event] ?? r.event }}</dd>
              <dt class="text-muted">动作</dt>
              <dd class="min-w-0 text-ink">{{ automationActions[r.action] ?? r.action }}</dd>
              <dt class="text-muted">最近结果</dt>
              <dd class="min-w-0 text-muted tabular">
                {{ r.last_result || '还没触发过' }}<template v-if="r.last_fired_at">（{{ fmt.ago(r.last_fired_at) }}）</template>
              </dd>
            </dl>

            <div class="flex flex-wrap items-center justify-end gap-4">
              <Button size="sm" variant="ghost" class="min-h-11" @click="toggle(r)">{{ r.enabled ? '停用' : '启用' }}</Button>
              <Button
                size="sm"
                variant="ghost"
                class="neu-danger-btn min-h-11"
                @click="del(`删除规则 ${r.name}`, { method: 'delete', path: '/api/v1/automations/{id}', params: { id: r.id } })"
              >
                删除
              </Button>
            </div>
          </article>
        </div>
      </LoadState>
    </Section>

    <ChangeDialog v-model:open="hookOpen" title="新建 Webhook" description="事件内容含用户邮箱等数据，外发数据需要审批。" :request="hookRequest">
      <Field v-model="hook.name" label="名称" required />
      <Field v-model="hook.url" label="接收地址" placeholder="https://agent.example.com/linknest" required />
      <fieldset class="flex flex-col gap-4">
        <legend class="text-xs font-medium tracking-[0.08em] text-muted">事件（不选为全部）</legend>
        <div class="neu-well grid grid-cols-1 gap-2 p-4 sm:grid-cols-2">
          <label
            v-for="[k, v] in eventList"
            :key="k"
            class="flex min-h-11 cursor-pointer items-center gap-4 rounded-button px-2 text-sm text-ink select-none"
          >
            <input v-model="hook.kinds" type="checkbox" :value="k" class="neu-checkbox" />
            <span>{{ v }}</span>
          </label>
        </div>
      </fieldset>
    </ChangeDialog>

    <ChangeDialog v-model:open="ruleOpen" title="新建自动处置规则" :request="ruleRequest">
      <Field v-model="rule.name" label="名称" required />
      <label class="flex flex-col gap-2">
        <span class="text-xs font-medium tracking-[0.08em] text-muted">事件</span>
        <select v-model="rule.event" class="neu-field neu-select">
          <option v-for="[k, v] in eventList" :key="k" :value="k">{{ v }}</option>
        </select>
      </label>
      <label class="flex flex-col gap-2">
        <span class="text-xs font-medium tracking-[0.08em] text-muted">动作</span>
        <select v-model="rule.action" class="neu-field neu-select" @change="rule.params = examples[rule.action]">
          <option v-for="(v, k) in automationActions" :key="k" :value="k">{{ v }}</option>
        </select>
      </label>
      <label class="flex flex-col gap-2">
        <span class="text-xs font-medium tracking-[0.08em] text-muted">动作参数（JSON）</span>
        <textarea v-model="rule.params" rows="6" class="neu-field resize-y font-mono leading-relaxed" />
        <span class="text-xs leading-relaxed text-muted">{{ placeholderHelp }}</span>
      </label>
    </ChangeDialog>

    <ChangeDialog v-if="toggling" v-model:open="toggleOpen" :title="`${toggling.enabled ? '停用' : '启用'}规则 ${toggling.name}`" :request="toggleRequest" confirm-only />
    <ChangeDialog v-if="deleting" v-model:open="deleteOpen" :title="deleting.title" :request="() => deleting!.req" confirm-only />

    <Dialog v-model:open="secretOpen" title="签名密钥" description="拿到它就能伪造推送，只配置在接收方，不要发给别人。">
      <Code :text="secret" block />
    </Dialog>
  </div>
</template>

<style scoped>
.neu-danger-btn {
  color: var(--color-coral);
}

.neu-danger-btn:hover {
  color: var(--color-coral);
}

.neu-well {
  border-radius: var(--radius-input);
  background-color: var(--color-surface);
  box-shadow: var(--shadow-inset);
}

.neu-field {
  width: 100%;
  min-height: 44px;
  border: 0;
  border-radius: var(--radius-input);
  background-color: var(--color-surface);
  color: var(--color-ink);
  font-size: var(--text-sm);
  line-height: 1.55;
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

.neu-select {
  appearance: none;
  cursor: pointer;
  padding-right: 40px;
  background-image: url("data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' width='16' height='16' viewBox='0 0 16 16' fill='none'%3E%3Cpath d='M4 6l4 4 4-4' stroke='%233d4451' stroke-width='1.5' stroke-linecap='round' stroke-linejoin='round'/%3E%3C/svg%3E");
  background-repeat: no-repeat;
  background-position: right 14px center;
  background-size: 16px 16px;
}

.neu-select option {
  background-color: var(--color-surface);
  color: var(--color-ink);
}

.neu-checkbox {
  appearance: none;
  position: relative;
  width: 24px;
  height: 24px;
  flex-shrink: 0;
  border: 0;
  border-radius: var(--radius-pill);
  background-color: var(--color-surface);
  box-shadow: var(--shadow-hover);
  cursor: pointer;
  transition: background-color 200ms ease-out, box-shadow 200ms ease-out;
}

.neu-checkbox:active {
  box-shadow: var(--shadow-pressed);
}

.neu-checkbox:checked {
  background-color: var(--color-blurple);
  box-shadow: var(--shadow-hover);
  background-image: url("data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' width='12' height='12' viewBox='0 0 12 12' fill='none'%3E%3Cpath d='M2.5 6.2L5 8.7L9.5 3.5' stroke='%23ffffff' stroke-width='1.75' stroke-linecap='round' stroke-linejoin='round'/%3E%3C/svg%3E");
  background-repeat: no-repeat;
  background-position: center;
  background-size: 12px 12px;
}

.neu-checkbox:focus-visible {
  outline: 2px solid var(--color-blurple);
  outline-offset: 3px;
}
</style>
