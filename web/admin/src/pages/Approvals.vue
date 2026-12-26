<script setup lang="ts">
import { computed } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useQuery } from '@tanstack/vue-query'
import { api, errorText, fmt, type ApprovalItem, type List } from '@linknest/api'
import { Badge, Empty, LoadState } from '@linknest/ui'
import PageHeader from '../components/PageHeader.vue'
import Table from '../components/Table.vue'
import { approvalStates, risks } from '../lib/labels'

const route = useRoute()
const router = useRouter()
const tabs = [
  { value: 'pending', label: '待审批' },
  { value: 'approved', label: '已批准' },
  { value: 'rejected', label: '已拒绝' },
  { value: '', label: '全部' },
]
const status = computed(() => (typeof route.query.status === 'string' ? route.query.status : 'pending'))
const q = useQuery({
  queryKey: ['approvals', status],
  queryFn: () => api.get<List<ApprovalItem>>('/api/v1/approvals', { query: { status: status.value, limit: 100 } }),
  refetchInterval: 15_000,
})
</script>

<template>
  <div class="flex min-w-0 flex-col gap-8 sm:gap-10">
    <PageHeader title="审批" lead="敏感变更要运营者用 passkey 批准后才会执行。Telegram 卡片和这里的审批是同一份。" />

    <div class="flex flex-col gap-4 sm:flex-row sm:flex-wrap sm:items-center sm:justify-between">
      <div role="tablist" aria-label="按状态筛选" class="neu-tablist">
        <button
          v-for="t in tabs"
          :key="t.value"
          role="tab"
          type="button"
          :aria-selected="status === t.value"
          class="neu-tab"
          @click="router.replace({ query: { status: t.value } })"
        >
          {{ t.label }}
        </button>
      </div>
      <div v-if="q.data.value" class="neu-pill tabular">
        <span
          class="neu-dot"
          :class="status === 'approved' ? 'bg-mint' : status === 'rejected' ? 'bg-coral' : 'bg-blurple'"
          aria-hidden="true"
        />
        <span class="whitespace-nowrap">共 {{ fmt.num(q.data.value.items.length) }} 条</span>
      </div>
    </div>

    <LoadState :loading="q.isPending.value" :error="q.error.value" :message="q.error.value ? errorText(q.error.value) : undefined" @retry="q.refetch()">
      <Table :min-width="800" label="审批列表">
        <thead>
          <tr>
            <th>变更</th>
            <th>风险</th>
            <th class="!text-right">影响用户</th>
            <th>发起方</th>
            <th>状态</th>
            <th class="!text-right">时间</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="a in q.data.value?.items ?? []" :key="a.approval_id">
            <td class="max-w-[360px]">
              <RouterLink :to="{ name: 'approval', params: { id: a.approval_id } }" class="font-medium">{{ a.summary }}</RouterLink>
              <p v-if="a.risk_reason" class="mt-1 text-xs leading-relaxed text-muted">{{ a.risk_reason }}</p>
            </td>
            <td class="whitespace-nowrap"><Badge :tone="risks[a.risk]?.tone">{{ risks[a.risk]?.label ?? a.risk }}</Badge></td>
            <td class="whitespace-nowrap text-right font-medium tabular">{{ fmt.num(a.impact?.users) }}</td>
            <td>{{ a.actor_claim || a.requester }}</td>
            <td class="whitespace-nowrap"><Badge :tone="approvalStates[a.status]?.tone">{{ approvalStates[a.status]?.label ?? a.status }}</Badge></td>
            <td class="whitespace-nowrap text-right text-muted tabular">{{ a.status === 'pending' ? fmt.until(a.expires_at) + '过期' : fmt.dateTime(a.created_at) }}</td>
          </tr>
          <tr v-if="(q.data.value?.items ?? []).length === 0">
            <td colspan="6"><Empty :title="status === 'pending' ? '没有待审批的变更' : '没有记录'">Agent 或 CLI 发起的敏感变更会出现在这里。</Empty></td>
          </tr>
        </tbody>
      </Table>
    </LoadState>
  </div>
</template>

<style scoped>
.neu-dot {
  display: inline-block;
  width: 8px;
  height: 8px;
  flex-shrink: 0;
  border-radius: 999px;
}

.neu-tablist {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
  width: fit-content;
  max-width: 100%;
  padding: 8px;
  border-radius: 24px;
  background: var(--color-surface);
  box-shadow: var(--shadow-inset);
}

.neu-tab {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  min-height: 44px;
  padding: 8px 16px;
  border: none;
  border-radius: 16px;
  background: transparent;
  color: var(--color-muted);
  font-size: var(--text-sm);
  font-weight: 500;
  line-height: 1.4;
  cursor: pointer;
  transition: box-shadow 200ms ease-out, color 200ms ease-out, background-color 200ms ease-out;
}

.neu-tab:hover {
  background: var(--color-surface);
  color: var(--color-ink);
  box-shadow: var(--shadow-hover);
}

.neu-tab:active {
  background: var(--color-surface);
  box-shadow: var(--shadow-pressed);
}

.neu-tab[aria-selected="true"] {
  background: var(--color-surface);
  color: var(--color-blurple);
  font-weight: 600;
  box-shadow: var(--shadow-extruded);
}

.neu-tab[aria-selected="true"]:hover {
  box-shadow: var(--shadow-hover);
}

.neu-tab[aria-selected="true"]:active {
  box-shadow: var(--shadow-pressed);
}

.neu-tab:focus-visible {
  outline: 2px solid var(--color-blurple);
  outline-offset: 3px;
}

.neu-pill {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  width: fit-content;
  min-height: 36px;
  padding: 6px 16px;
  border-radius: 999px;
  background: var(--color-surface);
  box-shadow: var(--shadow-inset);
  color: var(--color-muted);
  font-size: var(--text-xs);
  font-weight: 500;
}

@media (prefers-reduced-motion: reduce) {
  .neu-tab {
    transition: none;
  }
}
</style>
