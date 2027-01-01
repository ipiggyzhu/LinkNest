<script setup lang="ts">
import { computed, ref } from 'vue'
import { useRoute } from 'vue-router'
import { usePageQuery } from '@linknest/ui'
import { api, errorText, fmt, type CLIGrant } from '@linknest/api'
import { Alert, Badge, Button, Card, LoadState } from '@linknest/ui'
import { Terminal } from 'lucide-vue-next'

const route = useRoute()
const code = computed(() => (typeof route.query.code === 'string' ? route.query.code : ''))
const q = usePageQuery({
  queryKey: ['cli-grant', code],
  queryFn: () => api.get<CLIGrant>('/api/v1/auth/cli/grants/{id}', { params: { id: code.value } }),
  enabled: computed(() => !!code.value),
})
const busy = ref<'approve' | 'deny' | ''>('')
const error = ref('')

async function decide(approve: boolean) {
  error.value = ''
  busy.value = approve ? 'approve' : 'deny'
  try {
    await api.post(approve ? '/api/v1/auth/cli/grants/{id}:approve' : '/api/v1/auth/cli/grants/{id}:deny', { params: { id: code.value } })
    await q.refetch()
  } catch (e) {
    error.value = errorText(e)
  } finally {
    busy.value = ''
  }
}

const g = computed(() => q.data.value)
const scopes = { read: '只读：查询状态、预演', write: '可写：查询、预演和执行常规变更；敏感变更仍需你审批' }
</script>

<template>
  <div class="mx-auto flex w-full max-w-[540px] flex-col items-center justify-center py-8 sm:py-12">
    <Card class="neu-hero flex w-full flex-col gap-6 rounded-[24px] bg-surface p-6 sm:p-8">
      <div class="flex items-start justify-between gap-4">
        <div class="flex min-w-0 flex-col gap-2">
          <span class="text-xs font-medium tracking-[0.08em] text-muted">终端授权</span>
          <h1 class="text-2xl font-semibold text-ink">授权 linknest CLI</h1>
          <p class="text-sm leading-relaxed text-muted">终端里的 linknest auth login 正在请求一个 token。先核对短码和终端里显示的一致。</p>
        </div>
        <div class="neu-well flex size-12 shrink-0 items-center justify-center rounded-[16px] bg-surface">
          <Terminal class="size-5 text-blurple" aria-hidden="true" />
        </div>
      </div>

      <Alert v-if="!code">链接里没有授权码。请从终端打印的链接打开这一页。</Alert>

      <LoadState
        v-else
        :loading="q.isPending.value"
        :error="q.error.value"
        :message="q.error.value ? errorText(q.error.value) : undefined"
        @retry="q.refetch()"
      >
        <div v-if="g" class="flex flex-col gap-6">
          <div class="neu-well flex flex-col items-center justify-center gap-2 rounded-[16px] bg-surface px-4 py-6 text-center">
            <span class="text-xs font-medium tracking-[0.08em] text-muted">短码</span>
            <span class="tabular font-mono text-2xl font-semibold tracking-[0.2em] break-all text-ink sm:text-4xl">{{ g.user_code }}</span>
          </div>

          <dl class="neu-well flex flex-col gap-4 rounded-[16px] bg-surface p-4 text-sm sm:p-6">
            <div class="flex flex-col gap-2 sm:grid sm:grid-cols-[80px_1fr] sm:items-baseline sm:gap-4">
              <dt class="text-xs font-medium text-muted">客户端</dt>
              <dd class="min-w-0 font-medium break-words text-ink">{{ g.client_name || 'linknest CLI' }}</dd>
            </div>
            <div class="flex flex-col gap-2 sm:grid sm:grid-cols-[80px_1fr] sm:items-baseline sm:gap-4">
              <dt class="text-xs font-medium text-muted">权限</dt>
              <dd class="min-w-0 leading-relaxed text-ink">{{ scopes[g.scope] }}</dd>
            </div>
            <div class="flex flex-col gap-2 sm:grid sm:grid-cols-[80px_1fr] sm:items-baseline sm:gap-4">
              <dt class="text-xs font-medium text-muted">有效期</dt>
              <dd class="tabular whitespace-nowrap text-ink">{{ fmt.until(g.expires_at) }}过期</dd>
            </div>
          </dl>

          <Alert v-if="error">{{ error }}</Alert>

          <template v-if="g.status === 'pending'">
            <div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
              <Button
                variant="primary"
                size="lg"
                block
                class="min-h-[48px]"
                :loading="busy === 'approve'"
                :disabled="!!busy"
                @click="decide(true)"
              >
                批准
              </Button>
              <Button
                size="lg"
                block
                class="min-h-[48px]"
                :loading="busy === 'deny'"
                :disabled="!!busy"
                @click="decide(false)"
              >
                拒绝
              </Button>
            </div>
            <p class="text-xs leading-relaxed text-muted">短码对不上、或者不是你刚刚发起的，点拒绝。token 可以随时在「账户与凭证」里吊销。</p>
          </template>

          <div v-else class="neu-well flex flex-wrap items-center gap-4 rounded-[16px] bg-surface p-4">
            <Badge :tone="g.status === 'approved' || g.status === 'used' ? 'ok' : 'neutral'">
              {{ { approved: '已批准', used: '已批准', denied: '已拒绝', expired: '已过期', pending: '' }[g.status] }}
            </Badge>
            <span class="text-sm text-muted">
              {{ g.status === 'approved' || g.status === 'used' ? '回到终端，CLI 会自动拿到 token。' : '这次授权已结束。' }}
            </span>
          </div>
        </div>
      </LoadState>
    </Card>
  </div>
</template>

<style scoped>
.neu-hero {
  border: none;
  box-shadow: var(--shadow-extruded);
}

.neu-well {
  border: none;
  box-shadow: var(--shadow-inset);
}
</style>
