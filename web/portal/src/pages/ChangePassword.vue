<script setup lang="ts">
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { api, errorText } from '@linknest/api'
import { Alert, Button, Card, Field } from '@linknest/ui'
import AppShell from '../components/AppShell.vue'
import PageHeader from '../components/PageHeader.vue'
import { useSubscription } from '../session'

const { t } = useI18n()
const { serviceName } = useSubscription()
const current = ref('')
const next = ref('')
const confirm = ref('')
const submitted = ref(false)
const error = ref('')
const done = ref(false)
const busy = ref(false)
const shortError = computed(() => (submitted.value && next.value.length < 8 ? t('newPassword.tooShort') : ''))
const mismatch = computed(() => (confirm.value && confirm.value !== next.value ? t('newPassword.mismatch') : ''))

async function submit() {
  submitted.value = true
  if (next.value.length < 8 || next.value !== confirm.value) return
  error.value = ''
  busy.value = true
  try {
    await api.put('/api/v1/me/password', { body: { current_password: current.value, new_password: next.value } })
    done.value = true
    current.value = next.value = confirm.value = ''
    submitted.value = false
  } catch (e) {
    error.value = errorText(e)
  } finally {
    busy.value = false
  }
}
</script>

<template>
  <AppShell :service-name="serviceName">
    <div class="mx-auto flex w-full max-w-xl flex-col gap-8">
      <PageHeader :title="t('changePassword.title')" :lead="t('changePassword.lead')" />
      <Card as="section" class="flex flex-col gap-6 rounded-card bg-surface p-6 shadow-extruded sm:p-8">
        <Alert v-if="done" tone="ok">{{ t('changePassword.done') }}</Alert>
        <form class="flex flex-col gap-6" novalidate @submit.prevent="submit">
          <div class="flex flex-col gap-4">
            <Field v-model="current" :label="t('changePassword.current')" type="password" autocomplete="current-password" />
            <Field v-model="next" :label="t('newPassword.password')" type="password" autocomplete="new-password" :hint="t('newPassword.hint')" :error="shortError" />
            <Field v-model="confirm" :label="t('newPassword.confirm')" type="password" autocomplete="new-password" :error="mismatch" />
          </div>
          <Alert v-if="error">{{ error }}</Alert>
          <div class="pt-2">
            <Button type="submit" variant="primary" size="lg" class="min-h-12 w-full sm:w-auto" :loading="busy" :disabled="!current || !next">{{ t('changePassword.submit') }}</Button>
          </div>
        </form>
      </Card>
    </div>
  </AppShell>
</template>
