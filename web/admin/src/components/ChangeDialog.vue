<script setup lang="ts">
// 手动操作的对话框：填表 → 预演（看计划、影响面、风险）→ 执行。敏感操作执行后转到审批页。
import { ref, watch } from 'vue'
import { useRouter } from 'vue-router'
import { useQueryClient } from '@tanstack/vue-query'
import { toast } from 'vue-sonner'
import { errorText, fmt, type ChangePlan } from '@linknest/api'
import { Alert, Badge, Button, Dialog } from '@linknest/ui'
import { apply, preview, type ChangeRequest } from '../lib/change'
import { fieldName, risks, show } from '../lib/labels'

const props = defineProps<{
  title: string
  description?: string
  /** 生成请求；表单不合法时抛出错误，错误文字直接显示。 */
  request: () => ChangeRequest
  /** 跳过表单，打开就预演（只需要确认的操作）。 */
  confirmOnly?: boolean
  formatError?: (error: unknown) => string
  previewNote?: string
}>()
const emit = defineEmits<{ done: [plan: ChangePlan] }>()
const open = defineModel<boolean>('open', { default: false })
const router = useRouter()
const qc = useQueryClient()

const stage = ref<'form' | 'preview'>('form')
const plan = ref<ChangePlan>()
const busy = ref(false)
const error = ref('')
const errorMessage = (value: unknown) => props.formatError?.(value) ?? errorText(value)

watch(open, (v) => {
  if (!v) return
  stage.value = 'form'
  plan.value = undefined
  error.value = ''
  if (props.confirmOnly) doPreview()
})

async function doPreview() {
  error.value = ''
  busy.value = true
  try {
    plan.value = await preview(props.request())
    stage.value = 'preview'
  } catch (e) {
    error.value = errorMessage(e)
  } finally {
    busy.value = false
  }
}

async function doApply() {
  if (!plan.value) return
  error.value = ''
  busy.value = true
  try {
    const p = await apply(plan.value.change_id)
    qc.invalidateQueries()
    open.value = false
    emit('done', p)
    if (p.status === 'pending_approval' && p.approval_id) {
      toast('已发起审批，批准后执行')
      router.push({ name: 'approval', params: { id: p.approval_id } })
    } else if (p.status === 'applied') {
      toast.success('已执行：' + p.summary)
    } else {
      toast.error(`变更${p.status === 'stale' ? '已作废' : '没有执行'}：${p.error ?? p.status}`)
    }
  } catch (e) {
    error.value = errorMessage(e)
  } finally {
    busy.value = false
  }
}
</script>

<template>
  <Dialog v-model:open="open" :title="title" :description="stage === 'form' ? description : undefined">
    <form v-if="stage === 'form'" class="flex flex-col gap-6" @submit.prevent="doPreview">
      <div class="flex flex-col gap-4">
        <slot />
      </div>
      <Alert v-if="error">{{ error }}</Alert>
      <div class="flex flex-col-reverse gap-4 pt-2 sm:flex-row sm:justify-end">
        <Button type="button" class="min-h-[44px]" @click="open = false">取消</Button>
        <Button type="submit" variant="primary" class="min-h-[44px]" :loading="busy">预演</Button>
      </div>
    </form>

    <div v-else-if="plan" class="flex flex-col gap-6">
      <Alert v-if="previewNote" tone="warn">{{ previewNote }}</Alert>
      <div class="flex flex-col gap-4">
        <div class="flex flex-wrap items-center justify-between gap-4">
          <span class="text-base font-semibold text-ink">{{ plan.summary }}</span>
          <Badge :tone="risks[plan.risk]?.tone">{{ risks[plan.risk]?.label }}</Badge>
        </div>
        <div class="neu-well rounded-[16px] bg-surface p-4">
          <p class="tabular text-sm leading-relaxed text-muted">
            影响
            <span class="font-semibold whitespace-nowrap text-ink">{{ fmt.num(plan.impact.users) }}</span>
            名用户、
            <span class="font-semibold whitespace-nowrap text-ink">{{ fmt.num(plan.impact.nodes) }}</span>
            个节点<template v-if="plan.risk_reason">。{{ plan.risk_reason }}</template>
          </p>
        </div>
      </div>

      <div class="flex flex-col gap-2">
        <span class="text-xs font-medium tracking-[0.08em] text-muted">执行计划</span>
        <ol class="neu-well flex flex-col gap-2 rounded-[16px] bg-surface p-4 text-sm leading-relaxed text-ink">
          <li v-for="(s, i) in plan.plan" :key="i" class="flex items-start gap-2">
            <span class="tabular shrink-0 font-medium text-blurple">{{ i + 1 }}.</span>
            <span class="min-w-0 flex-1 break-words">{{ s }}</span>
          </li>
        </ol>
      </div>

      <div v-if="plan.diff?.length" class="flex flex-col gap-2">
        <span class="text-xs font-medium tracking-[0.08em] text-muted">字段变更</span>
        <dl class="neu-well flex flex-col gap-4 rounded-[16px] bg-surface p-4 text-xs">
          <div
            v-for="d in plan.diff"
            :key="d.field"
            class="flex flex-col gap-2 sm:grid sm:grid-cols-[minmax(88px,auto)_1fr] sm:items-baseline sm:gap-x-6"
          >
            <dt class="font-medium text-muted">{{ fieldName(d.field) }}</dt>
            <dd class="min-w-0 font-mono leading-relaxed break-all text-ink">
              <span class="text-muted">{{ show(d.before) }}</span>
              <span class="mx-2 text-blurple" aria-hidden="true">→</span>
              <span class="font-medium text-ink">{{ show(d.after) }}</span>
            </dd>
          </div>
        </dl>
      </div>

      <Alert v-if="plan.risk === 'sensitive'" tone="warn">这是敏感操作：执行后生成审批，需要用 passkey 批准后才生效。</Alert>
      <Alert v-if="error">{{ error }}</Alert>

      <div class="flex flex-col-reverse gap-4 pt-2 sm:flex-row sm:justify-end">
        <Button v-if="!confirmOnly" type="button" class="min-h-[44px]" @click="stage = 'form'">返回修改</Button>
        <Button v-else type="button" class="min-h-[44px]" @click="open = false">取消</Button>
        <Button type="button" variant="primary" class="min-h-[44px]" :loading="busy" @click="doApply">
          {{ plan.risk === 'sensitive' ? '发起审批' : '执行' }}
        </Button>
      </div>
    </div>

    <div v-else class="flex flex-col gap-6">
      <Alert v-if="error">{{ error }}</Alert>
      <div v-else class="neu-well flex items-center justify-center gap-4 rounded-[16px] bg-surface p-6 text-sm text-muted">
        <span class="size-2.5 shrink-0 rounded-full bg-blurple motion-safe:animate-pulse" aria-hidden="true" />
        <span>正在预演…</span>
      </div>
      <div class="flex justify-end">
        <Button type="button" class="min-h-[44px]" @click="open = false">关闭</Button>
      </div>
    </div>
  </Dialog>
</template>

<style scoped>
.neu-well {
  border: none;
  box-shadow: var(--shadow-inset);
}
</style>
