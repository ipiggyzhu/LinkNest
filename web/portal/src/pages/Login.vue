<script setup lang="ts">
import { ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { useQueryClient } from '@tanstack/vue-query'
import { api, errorText, isApiError } from '@linknest/api'
import { Alert, Button, Field } from '@linknest/ui'
import AuthShell from '../components/AuthShell.vue'
import { usePortalConfig } from '../session'

const { t } = useI18n()
const route = useRoute()
const router = useRouter()
const qc = useQueryClient()
const email = ref('')
const password = ref('')
const error = ref('')
const busy = ref(false)
const config = usePortalConfig()

async function submit() {
  error.value = ''
  busy.value = true
  try {
    await api.post('/api/v1/me/session', { body: { email: email.value.trim(), password: password.value } })
    await qc.invalidateQueries({ queryKey: ['me'] })
    const next = typeof route.query.next === 'string' && route.query.next.startsWith('/') ? route.query.next : '/'
    router.replace(next)
  } catch (e) {
    error.value = isApiError(e, 'invalid_credentials') ? t('login.failed') : errorText(e)
  } finally {
    busy.value = false
  }
}
</script>

<template>
  <AuthShell>
    <header class="flex flex-col gap-2">
      <h1 class="text-2xl font-semibold tracking-[-0.01em] text-ink">{{ t('login.title') }}</h1>
      <p class="text-sm leading-relaxed text-muted">{{ t('login.lead') }}</p>
    </header>
    <form class="flex flex-col gap-6" novalidate @submit.prevent="submit">
      <div class="flex flex-col gap-4">
        <Field v-model="email" :label="t('common.email')" type="email" autocomplete="username" inputmode="email" required />
        <div class="flex flex-col gap-2">
          <Field v-model="password" :label="t('common.password')" type="password" autocomplete="current-password" required />
          <RouterLink
            :to="{ name: 'forgot', query: email ? { email } : {} }"
            class="inline-flex min-h-11 items-center self-end rounded-button px-2 text-sm font-medium text-blurple no-underline transition-colors duration-200 ease-out hover:text-accent-strong focus-visible:outline-2 focus-visible:outline-offset-[3px] focus-visible:outline-blurple motion-reduce:transition-none"
          >
            {{ t('login.forgot') }}
          </RouterLink>
        </div>
      </div>
      <Alert v-if="error">{{ error }}</Alert>
      <Button type="submit" variant="primary" size="lg" block class="min-h-12" :loading="busy" :disabled="!email || !password">{{ t('login.submit') }}</Button>
    </form>
    <div
      v-if="config.data.value?.registration"
      class="flex flex-wrap items-center justify-center gap-x-2 gap-y-1 rounded-input bg-surface px-4 py-2 text-center text-sm text-muted shadow-inset"
    >
      <span>{{ t('register.noAccount') }}</span>
      <RouterLink
        :to="{ name: 'register' }"
        class="inline-flex min-h-11 items-center rounded-button px-2 font-medium text-blurple no-underline transition-colors duration-200 ease-out hover:text-accent-strong focus-visible:outline-2 focus-visible:outline-offset-[3px] focus-visible:outline-blurple motion-reduce:transition-none"
      >
        {{ t('register.toRegisterShort') }}
      </RouterLink>
    </div>
  </AuthShell>
</template>
