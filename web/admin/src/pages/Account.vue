<script setup lang="ts">
import { ref } from 'vue'
import { usePageQuery } from '@linknest/ui'
import { toast } from 'vue-sonner'
import { api, errorText, fmt, isApiError, type List } from '@linknest/api'
import { Alert, Badge, Button, Card, Code, Empty, LoadState, Section } from '@linknest/ui'
import { Fingerprint, Send } from 'lucide-vue-next'
import PageHeader from '../components/PageHeader.vue'
import Table from '../components/Table.vue'
import { addPasskey, passkeyError } from '../lib/passkey'
import { useSession } from '../lib/session'

interface Token { id: number; name: string; scope: string; created_at: string; last_used_at: string | null }
const session = useSession()
const tokens = usePageQuery({ queryKey: ['tokens'], queryFn: () => api.get<List<Token>>('/api/v1/auth/tokens') })
const busy = ref('')
const bind = ref<{ code: string; how: string } | null>(null)
const bindError = ref('')

async function revoke(t: Token) {
  if (!confirm(`吊销「${t.name}」？用它的 CLI 或 Agent 会立即失去访问权限。`)) return
  busy.value = 'revoke' + t.id
  try {
    await api.delete('/api/v1/auth/tokens/{id}', { params: { id: t.id } })
    toast.success('已吊销')
    tokens.refetch()
  } catch (e) {
    toast.error(errorText(e))
  } finally {
    busy.value = ''
  }
}

async function add() {
  busy.value = 'passkey'
  try {
    await addPasskey()
    toast.success('已添加新的 passkey')
  } catch (e) {
    toast.error(passkeyError(e) ?? errorText(e))
  } finally {
    busy.value = ''
  }
}

async function telegram() {
  bindError.value = ''
  busy.value = 'tg'
  try {
    bind.value = await api.post<{ code: string; how: string }>('/api/v1/auth/telegram:bind')
  } catch (e) {
    bindError.value = isApiError(e, 'telegram_not_configured') ? '服务端还没有配置 Telegram 机器人。' : errorText(e)
  } finally {
    busy.value = ''
  }
}
</script>

<template>
  <div class="flex flex-col gap-8">
    <PageHeader title="账户与凭证" :lead="`${session.me?.operator.name ?? ''}，这里管理你的 passkey、CLI token 和 Telegram 审批。`" />

    <Section title="CLI 与 Agent 的 token" meta="由 linknest auth login 授权签发">
      <LoadState :loading="tokens.isPending.value" :error="tokens.error.value" @retry="tokens.refetch()">
        <div class="hidden md:block">
          <Table :min-width="600" label="token 列表">
            <thead>
              <tr>
                <th>名称</th>
                <th>权限</th>
                <th>签发</th>
                <th>最近使用</th>
                <th />
              </tr>
            </thead>
            <tbody>
              <tr v-for="t in tokens.data.value?.items ?? []" :key="t.id">
                <td class="font-medium text-ink">{{ t.name }}</td>
                <td>
                  <Badge :tone="t.scope === 'write' ? 'accent' : 'neutral'">
                    {{ t.scope === 'write' ? '可写' : '只读' }}
                  </Badge>
                </td>
                <td class="tabular whitespace-nowrap text-ink">{{ fmt.date(t.created_at) }}</td>
                <td class="tabular whitespace-nowrap text-muted">{{ t.last_used_at ? fmt.ago(t.last_used_at) : '没用过' }}</td>
                <td class="text-right">
                  <Button
                    size="sm"
                    variant="danger"
                    class="min-h-[44px]"
                    :loading="busy === 'revoke' + t.id"
                    @click="revoke(t)"
                  >
                    吊销
                  </Button>
                </td>
              </tr>
              <tr v-if="(tokens.data.value?.items ?? []).length === 0">
                <td colspan="5">
                  <Empty title="没有 token">在终端运行 linknest auth login 授权一台电脑。</Empty>
                </td>
              </tr>
            </tbody>
          </Table>
        </div>

        <div class="flex flex-col gap-8 md:hidden">
          <Card v-if="(tokens.data.value?.items ?? []).length === 0" class="neu-card rounded-[24px] bg-surface p-6">
            <Empty title="没有 token">在终端运行 linknest auth login 授权一台电脑。</Empty>
          </Card>

          <Card
            v-for="t in tokens.data.value?.items ?? []"
            :key="t.id"
            as="article"
            class="neu-card flex flex-col gap-4 rounded-[24px] bg-surface p-6"
          >
            <div class="flex items-start justify-between gap-4">
              <h3 class="min-w-0 text-base font-semibold break-words text-ink">{{ t.name }}</h3>
              <Badge class="shrink-0" :tone="t.scope === 'write' ? 'accent' : 'neutral'">
                {{ t.scope === 'write' ? '可写' : '只读' }}
              </Badge>
            </div>

            <dl class="neu-well flex flex-wrap gap-x-8 gap-y-4 rounded-[16px] bg-surface p-4 text-xs">
              <div class="flex flex-col gap-2">
                <dt class="text-muted">签发</dt>
                <dd class="tabular font-medium whitespace-nowrap text-ink">{{ fmt.date(t.created_at) }}</dd>
              </div>
              <div class="flex flex-col gap-2">
                <dt class="text-muted">最近使用</dt>
                <dd class="tabular font-medium whitespace-nowrap text-ink">{{ t.last_used_at ? fmt.ago(t.last_used_at) : '没用过' }}</dd>
              </div>
            </dl>

            <Button
              size="sm"
              variant="danger"
              block
              class="min-h-[44px]"
              :loading="busy === 'revoke' + t.id"
              @click="revoke(t)"
            >
              吊销
            </Button>
          </Card>
        </div>
      </LoadState>
    </Section>

    <div class="grid grid-cols-1 gap-8 md:grid-cols-2">
      <Card as="section" class="neu-card flex flex-col justify-between gap-6 rounded-[24px] bg-surface p-6 sm:p-8">
        <div class="flex flex-col gap-4">
          <div class="flex items-center gap-4">
            <div class="neu-well flex size-12 shrink-0 items-center justify-center rounded-[16px] bg-surface">
              <Fingerprint class="size-5 text-blurple" aria-hidden="true" />
            </div>
            <div class="flex min-w-0 flex-col gap-2">
              <span class="text-xs font-medium tracking-[0.08em] text-muted">身份凭证</span>
              <h2 class="text-lg font-semibold text-ink">passkey</h2>
            </div>
          </div>
          <p class="text-sm leading-relaxed text-muted">再添加一把备用 passkey，比如另一台电脑或手机。丢了一台设备也能登录和审批。</p>
        </div>

        <Button
          variant="primary"
          class="min-h-[44px] w-full sm:w-auto sm:self-start"
          :loading="busy === 'passkey'"
          @click="add"
        >
          添加 passkey
        </Button>
      </Card>

      <Card as="section" class="neu-card flex flex-col justify-between gap-6 rounded-[24px] bg-surface p-6 sm:p-8">
        <div class="flex flex-col gap-4">
          <div class="flex items-center gap-4">
            <div class="neu-well flex size-12 shrink-0 items-center justify-center rounded-[16px] bg-surface">
              <Send class="size-5 text-blurple" aria-hidden="true" />
            </div>
            <div class="flex min-w-0 flex-col gap-2">
              <span class="text-xs font-medium tracking-[0.08em] text-muted">移动审批</span>
              <h2 class="text-lg font-semibold text-ink">Telegram 审批</h2>
            </div>
          </div>
          <p class="text-sm leading-relaxed text-muted">绑定后，敏感变更的审批卡片会推送到 Telegram，可以直接点按钮批准或拒绝。</p>
          <Alert v-if="bindError">{{ bindError }}</Alert>
          <div v-if="bind" class="neu-well flex flex-col gap-4 rounded-[16px] bg-surface p-4">
            <p class="text-sm text-ink">10 分钟内在 Telegram 里给机器人发送：</p>
            <Code :text="`/bind ${bind.code}`" block />
          </div>
        </div>

        <Button
          v-if="!bind"
          variant="primary"
          class="min-h-[44px] w-full sm:w-auto sm:self-start"
          :loading="busy === 'tg'"
          @click="telegram"
        >
          生成绑定码
        </Button>
      </Card>
    </div>
  </div>
</template>

<style scoped>
.neu-card {
  border: none;
  box-shadow: var(--shadow-extruded);
}

.neu-well {
  border: none;
  box-shadow: var(--shadow-inset);
}
</style>
