<script setup lang="ts">
// 分流规则：用户从管理员允许自选的规则里选一个，或跟随套餐默认。客户端下次更新订阅时生效。
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useQueryClient } from '@tanstack/vue-query'
import { toast } from 'vue-sonner'
import { api, errorText, type MyRuleProfiles } from '@linknest/api'
import { Check, Split } from 'lucide-vue-next'
import { useAuthed } from '../session'

const { t } = useI18n()
const qc = useQueryClient()
const q = useAuthed(['me', 'rule-profiles'], () => api.get<MyRuleProfiles>('/api/v1/me/rule-profiles'))
const choice = ref('')
watch(() => q.data.value?.selected, (v) => (choice.value = v ?? ''), { immediate: true })

const followName = computed(() => q.data.value?.plan_default?.name ?? t('rules.builtin'))

type RuleOption = {
  code: string
  label: string
  description?: string | null
  groups: string[]
}

const options = computed<RuleOption[]>(() => {
  const data = q.data.value
  if (!data?.items.length) return []
  return [
    {
      code: '',
      label: t('rules.follow', { name: followName.value }),
      description: data.plan_default?.description,
      groups: data.plan_default?.groups ?? [],
    },
    ...data.items.map((r) => ({
      code: r.code,
      label: r.name,
      description: r.description,
      groups: r.groups ?? [],
    })),
  ]
})

const dirty = computed(() => choice.value !== (q.data.value?.selected ?? ''))
const busy = ref(false)

function onOptionKeydown(e: KeyboardEvent, index: number) {
  const list = options.value
  if (!list.length) return
  let nextIndex = -1
  if (e.key === 'ArrowRight' || e.key === 'ArrowDown') {
    nextIndex = (index + 1) % list.length
  } else if (e.key === 'ArrowLeft' || e.key === 'ArrowUp') {
    nextIndex = (index - 1 + list.length) % list.length
  }
  if (nextIndex < 0) return
  e.preventDefault()
  choice.value = list[nextIndex]!.code
  const group = (e.currentTarget as HTMLElement | null)?.closest('[role="radiogroup"]')
  const radios = group?.querySelectorAll<HTMLButtonElement>('[role="radio"]')
  radios?.[nextIndex]?.focus()
}

async function save() {
  busy.value = true
  try {
    await api.put('/api/v1/me/rule-profile', { body: { rule_profile: choice.value } })
    await qc.invalidateQueries({ queryKey: ['me'] })
    toast.success(t('rules.saved'))
  } catch (e) {
    toast.error(errorText(e))
  } finally {
    busy.value = false
  }
}
</script>

<template>
  <section
    v-if="q.data.value && (q.data.value.items.length || q.data.value.effective)"
    aria-labelledby="rules-h"
    class="flex flex-col gap-6 rounded-card bg-surface p-6 shadow-extruded sm:p-8"
  >
    <div class="flex items-start gap-4">
      <span
        class="inline-flex size-12 shrink-0 items-center justify-center rounded-button bg-surface text-blurple shadow-inset"
      >
        <Split class="size-5" aria-hidden="true" />
      </span>
      <div class="flex min-w-0 flex-col gap-2">
        <h2 id="rules-h" class="text-lg leading-[1.4] font-semibold text-ink">{{ t('rules.title') }}</h2>
        <p class="text-sm leading-relaxed text-muted">{{ t('rules.lead') }}</p>
      </div>
    </div>

    <template v-if="options.length">
      <div role="radiogroup" aria-labelledby="rules-h" class="grid grid-cols-1 gap-8 md:grid-cols-2">
        <button
          v-for="(opt, idx) in options"
          :key="opt.code"
          type="button"
          role="radio"
          :aria-checked="choice === opt.code"
          :class="[
            'group flex min-h-14 w-full flex-col gap-2 rounded-card bg-surface p-6 text-left transition-[box-shadow,color,transform] duration-200 ease-out focus-visible:outline-2 focus-visible:outline-offset-[3px] focus-visible:outline-blurple motion-reduce:transition-none motion-reduce:transform-none',
            choice === opt.code
              ? 'shadow-inset'
              : 'shadow-extruded hover:-translate-y-0.5 hover:shadow-hover active:translate-y-0 active:shadow-pressed',
          ]"
          @click="choice = opt.code"
          @keydown="onOptionKeydown($event, idx)"
        >
          <div class="flex w-full items-center justify-between gap-4">
            <span
              :class="[
                'min-w-0 text-base leading-snug font-semibold break-words transition-colors duration-200',
                choice === opt.code ? 'text-blurple' : 'text-ink group-hover:text-blurple',
              ]"
            >
              {{ opt.label }}
            </span>
            <span
              aria-hidden="true"
              :class="[
                'inline-flex size-7 shrink-0 items-center justify-center rounded-full bg-surface transition-[box-shadow,color] duration-200',
                choice === opt.code ? 'text-blurple shadow-extruded' : 'shadow-pressed',
              ]"
            >
              <Check v-if="choice === opt.code" class="size-4" :stroke-width="2.25" />
            </span>
          </div>

          <p v-if="opt.description" class="text-sm leading-relaxed text-muted">
            {{ opt.description }}
          </p>

          <p v-if="opt.groups.length" class="text-xs leading-relaxed text-muted">
            {{ t('rules.groups', { groups: opt.groups.join('、') }) }}
          </p>
        </button>
      </div>

      <div v-if="dirty" class="flex flex-col gap-4 pt-2">
        <button
          type="button"
          class="inline-flex min-h-11 items-center justify-center self-start rounded-button bg-surface px-6 py-2 text-sm font-semibold text-blurple shadow-extruded transition-[box-shadow,color,opacity] duration-200 ease-out hover:shadow-hover active:shadow-pressed focus-visible:outline-2 focus-visible:outline-offset-[3px] focus-visible:outline-blurple disabled:pointer-events-none disabled:opacity-50 motion-reduce:transition-none"
          :disabled="busy"
          @click="save"
        >
          {{ t('rules.save') }}
        </button>
        <p class="text-sm leading-relaxed text-muted">{{ t('rules.hint') }}</p>
      </div>
    </template>

    <p v-else class="rounded-input bg-surface p-4 text-sm leading-relaxed text-ink shadow-inset">
      {{ t('rules.current', { name: q.data.value.effective?.name }) }}
    </p>
  </section>
</template>
