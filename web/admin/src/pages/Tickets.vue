<script setup lang="ts">
import { computed } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useInfiniteQuery } from '@tanstack/vue-query'
import { api, errorText, fmt, type List, type Ticket } from '@linknest/api'
import { Badge, Button, Card, Empty, LoadState } from '@linknest/ui'
import CliHint from '../components/CliHint.vue'
import PageHeader from '../components/PageHeader.vue'
import Table from '../components/Table.vue'
import { ticketStates } from '../lib/labels'

const route = useRoute()
const router = useRouter()
const filters = [
  { value: 'open', label: '待回复' },
  { value: 'needs_human', label: '等你处理' },
  { value: 'replied', label: '已回复' },
  { value: 'closed', label: '已关闭' },
  { value: '', label: '全部' },
]
const filter = computed(() => (typeof route.query.status === 'string' ? route.query.status : 'open'))
const list = useInfiniteQuery({
  queryKey: ['tickets', filter],
  queryFn: ({ pageParam }) =>
    api.get<List<Ticket>>('/api/v1/tickets', {
      query: {
        status: filter.value === 'needs_human' ? undefined : filter.value,
        needs_human: filter.value === 'needs_human' ? 'true' : undefined,
        cursor: pageParam || undefined,
      },
    }),
  initialPageParam: 0,
  getNextPageParam: (last) => last.next_cursor ?? undefined,
  refetchInterval: 30_000,
})
const tickets = computed(() => list.data.value?.pages.flatMap((p) => p.items) ?? [])
</script>

<template>
  <div class="flex w-full min-w-0 flex-col gap-8">
    <PageHeader title="工单" lead="Agent 读工单、草拟回复；草稿由你在这里确认（可修改）后才发给用户。" />

    <CliHint title="让 Agent 先草拟" command="linknest ticket list && linknest ticket show <工单>">
      Agent 只能保存草稿（linknest ticket draft），回答不了的会标为「等你处理」，不会直接回复用户。
    </CliHint>

    <div role="tablist" aria-label="按状态筛选" class="neu-tabs">
      <button
        v-for="f in filters"
        :key="f.value"
        role="tab"
        type="button"
        :aria-selected="filter === f.value"
        class="neu-tab"
        @click="router.replace({ query: { status: f.value } })"
      >
        {{ f.label }}
      </button>
    </div>

    <LoadState :loading="list.isPending.value" :error="list.error.value" :message="list.error.value ? errorText(list.error.value) : undefined" @retry="list.refetch()">
      <div class="flex flex-col gap-8">
        <div class="hidden md:block">
          <Table :min-width="720" label="工单列表">
            <thead>
              <tr>
                <th>工单</th>
                <th>用户</th>
                <th>状态</th>
                <th>标记</th>
                <th class="!text-right">最近消息</th>
              </tr>
            </thead>
            <tbody>
              <tr
                v-for="t in tickets"
                :key="t.id"
                class="group cursor-pointer"
                @click="router.push({ name: 'ticket', params: { id: t.id } })"
              >
                <td class="min-w-[220px]">
                  <RouterLink
                    :to="{ name: 'ticket', params: { id: t.id } }"
                    class="font-medium text-ink transition-colors duration-200 group-hover:text-blurple"
                    @click.stop
                  >
                    {{ t.subject }}
                  </RouterLink>
                  <p class="mt-1 whitespace-nowrap font-mono text-xs text-muted tabular">t_{{ t.id }}</p>
                </td>
                <td class="break-all text-sm text-ink">{{ fmt.maskEmail(t.email ?? '') }}</td>
                <td class="whitespace-nowrap">
                  <Badge :tone="ticketStates[t.status]?.tone">{{ ticketStates[t.status]?.label }}</Badge>
                </td>
                <td>
                  <div class="flex flex-wrap items-center gap-2">
                    <Badge v-if="t.needs_human" tone="warn">等你处理</Badge>
                    <Badge v-if="t.has_draft" tone="accent">有草稿</Badge>
                  </div>
                </td>
                <td class="whitespace-nowrap text-right text-sm text-muted tabular">{{ fmt.ago(t.last_message_at) }}</td>
              </tr>
              <tr v-if="tickets.length === 0">
                <td colspan="5"><Empty title="没有工单" /></td>
              </tr>
            </tbody>
          </Table>
        </div>

        <div class="flex flex-col gap-8 md:hidden">
          <Card v-if="tickets.length === 0" class="p-6">
            <Empty title="没有工单" />
          </Card>
          <article
            v-for="t in tickets"
            :key="t.id"
            class="neu-ticket-card flex cursor-pointer flex-col gap-4 rounded-card bg-surface p-6"
            @click="router.push({ name: 'ticket', params: { id: t.id } })"
          >
            <div class="flex flex-wrap items-center justify-between gap-2">
              <span class="whitespace-nowrap font-mono text-xs text-muted tabular">t_{{ t.id }}</span>
              <div class="flex flex-wrap items-center gap-2">
                <Badge :tone="ticketStates[t.status]?.tone">{{ ticketStates[t.status]?.label }}</Badge>
                <Badge v-if="t.needs_human" tone="warn">等你处理</Badge>
                <Badge v-if="t.has_draft" tone="accent">有草稿</Badge>
              </div>
            </div>

            <RouterLink
              :to="{ name: 'ticket', params: { id: t.id } }"
              class="inline-flex min-h-11 items-center text-base font-medium text-ink break-words transition-colors duration-200 hover:text-blurple"
              @click.stop
            >
              {{ t.subject }}
            </RouterLink>

            <div class="neu-well flex flex-wrap items-center justify-between gap-2 p-4 text-xs">
              <span class="min-w-0 break-all text-ink">{{ fmt.maskEmail(t.email ?? '') }}</span>
              <span class="whitespace-nowrap text-muted tabular">{{ fmt.ago(t.last_message_at) }}</span>
            </div>
          </article>
        </div>

        <div v-if="list.hasNextPage.value" class="flex justify-center">
          <Button class="min-h-11 px-8" :loading="list.isFetchingNextPage.value" @click="list.fetchNextPage()">加载更多</Button>
        </div>
      </div>
    </LoadState>
  </div>
</template>

<style scoped>
.neu-tabs {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  padding: 8px;
  border-radius: var(--radius-card);
  background-color: var(--color-surface);
  box-shadow: var(--shadow-inset);
}

@media (min-width: 768px) {
  .neu-tabs {
    display: inline-flex;
    align-self: flex-start;
  }
}

.neu-tab {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  min-height: 44px;
  padding: 0 20px;
  border: 0;
  border-radius: var(--radius-button);
  background-color: transparent;
  color: var(--color-muted);
  font-size: var(--text-sm);
  font-weight: 500;
  cursor: pointer;
  white-space: nowrap;
  box-shadow: none;
  transition: box-shadow 200ms ease-out, color 200ms ease-out, background-color 200ms ease-out;
}

.neu-tab:hover {
  color: var(--color-ink);
}

.neu-tab[aria-selected="true"] {
  background-color: var(--color-surface);
  color: var(--color-blurple);
  box-shadow: var(--shadow-extruded);
}

.neu-tab[aria-selected="true"]:hover {
  box-shadow: var(--shadow-hover);
}

.neu-tab:active {
  background-color: var(--color-surface);
  box-shadow: var(--shadow-pressed);
}

.neu-tab:focus-visible {
  outline: 2px solid var(--color-blurple);
  outline-offset: 3px;
}

.neu-ticket-card {
  box-shadow: var(--shadow-extruded);
  transition: box-shadow 200ms ease-out, transform 200ms ease-out;
}

.neu-ticket-card:hover {
  box-shadow: var(--shadow-hover);
  transform: translateY(-2px);
}

.neu-ticket-card:active {
  box-shadow: var(--shadow-pressed);
  transform: translateY(0);
}

.neu-well {
  border-radius: var(--radius-input);
  background-color: var(--color-surface);
  box-shadow: var(--shadow-inset);
}

@media (prefers-reduced-motion: reduce) {
  .neu-ticket-card:hover {
    transform: none;
  }
}
</style>
