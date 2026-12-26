<script setup lang="ts">
import { ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useQueryClient } from '@tanstack/vue-query'
import { api, errorText } from '@linknest/api'
import { Alert, Button, Card } from '@linknest/ui'
import { CircleCheck, TriangleAlert } from 'lucide-vue-next'
import AppShell from '../components/AppShell.vue'
import SubscriptionLink from '../components/SubscriptionLink.vue'
import { useSubscription } from '../session'

const { t } = useI18n()
const qc = useQueryClient()
const { data: sub, serviceName } = useSubscription()
const newURL = ref('')
const error = ref('')
const busy = ref(false)

async function reset() {
  error.value = ''
  busy.value = true
  try {
    const r = await api.post<{ subscription_url: string }>('/api/v1/me/subscription:reset-token')
    newURL.value = r.subscription_url
    await qc.invalidateQueries({ queryKey: ['me', 'subscription'] })
  } catch (e) {
    error.value = errorText(e)
  } finally {
    busy.value = false
  }
}
</script>

<template>
  <AppShell :service-name="serviceName">
    <div class="mx-auto w-full max-w-xl">
      <Card v-if="!newURL" as="section" aria-labelledby="reset-h" class="flex flex-col gap-6 rounded-card bg-surface p-6 shadow-extruded sm:p-8">
        <div class="flex flex-col gap-4">
          <span class="inline-flex size-12 shrink-0 items-center justify-center rounded-button bg-surface text-coral shadow-inset" aria-hidden="true">
            <TriangleAlert class="size-6" />
          </span>
          <div class="flex flex-col gap-2">
            <h1 id="reset-h" class="text-lg font-semibold tracking-[-0.01em] text-ink sm:text-2xl">{{ t('resetLink.title') }}</h1>
            <p class="tabular text-base leading-relaxed text-ink">
              {{ sub && sub.devices_online > 0 ? t('resetLink.lead', { devices: sub.devices_online }) : t('resetLink.leadNoDevices') }}
            </p>
          </div>
        </div>
        <p class="rounded-input bg-surface p-4 text-sm leading-relaxed text-muted shadow-inset">{{ t('resetLink.note') }}</p>
        <Alert v-if="error">{{ error }}</Alert>
        <div class="flex flex-col gap-4 pt-2 sm:flex-row sm:flex-wrap sm:items-center">
          <Button variant="danger" class="min-h-12 max-sm:w-full" :loading="busy" @click="reset">{{ t('resetLink.submit') }}</Button>
          <RouterLink
            :to="{ name: 'home' }"
            class="inline-flex min-h-12 items-center justify-center rounded-button bg-surface px-6 text-sm font-medium text-ink no-underline shadow-extruded transition-[box-shadow,color] duration-200 ease-out hover:text-blurple hover:shadow-hover active:shadow-pressed focus-visible:outline-2 focus-visible:outline-offset-[3px] focus-visible:outline-blurple motion-reduce:transition-none max-sm:w-full"
          >
            {{ t('resetLink.cancel') }}
          </RouterLink>
        </div>
      </Card>
      <Card v-else as="section" class="flex flex-col gap-6 rounded-card bg-surface p-6 shadow-extruded sm:p-8" role="status">
        <div class="flex flex-col gap-4">
          <span class="inline-flex size-12 shrink-0 items-center justify-center rounded-button bg-surface text-mint shadow-inset" aria-hidden="true">
            <CircleCheck class="size-6" />
          </span>
          <div class="flex flex-col gap-2">
            <h1 class="text-lg font-semibold tracking-[-0.01em] text-ink sm:text-2xl">{{ t('resetLink.doneTitle') }}</h1>
            <p class="text-sm leading-relaxed text-muted">{{ t('resetLink.done') }}</p>
          </div>
        </div>
        <SubscriptionLink :url="newURL" />
        <div class="pt-2">
          <RouterLink
            :to="{ name: 'home' }"
            class="inline-flex min-h-12 items-center justify-center rounded-button bg-surface px-6 text-sm font-medium text-blurple no-underline shadow-extruded transition-[box-shadow,color] duration-200 ease-out hover:text-accent-strong hover:shadow-hover active:shadow-pressed focus-visible:outline-2 focus-visible:outline-offset-[3px] focus-visible:outline-blurple motion-reduce:transition-none max-sm:w-full"
          >
            {{ t('resetLink.backHome') }}
          </RouterLink>
        </div>
      </Card>
    </div>
  </AppShell>
</template>
