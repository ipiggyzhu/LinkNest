<script setup lang="ts">
import { computed, ref } from 'vue'
import { useRoute } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { api, errorText } from '@linknest/api'
import { Alert, Button, Field } from '@linknest/ui'
import { CircleCheck } from 'lucide-vue-next'
import AuthShell from '../components/AuthShell.vue'

const { t } = useI18n()
const route = useRoute()
const token = computed(() => (typeof route.query.token === 'string' ? route.query.token : ''))
const password = ref('')
const confirm = ref('')
const touched = ref(false)
const error = ref('')
const busy = ref(false)
const done = ref(false)

const shortError = computed(() => (touched.value && password.value.length > 0 && password.value.length < 8 ? t('newPassword.tooShort') : ''))
// 确认框输到和新密码一样长还不一致就提示，不必等到提交
const mismatch = computed(() =>
  confirm.value !== '' && (touched.value || confirm.value.length >= password.value.length) && confirm.value !== password.value ? t('newPassword.mismatch') : '',
)

async function submit() {
  touched.value = true
  if (password.value.length < 8 || password.value !== confirm.value) return
  error.value = ''
  busy.value = true
  try {
    await api.post('/api/v1/me/password:reset', { body: { token: token.value, password: password.value } })
    done.value = true
  } catch (e) {
    error.value = errorText(e)
  } finally {
    busy.value = false
  }
}
</script>

<template>
  <AuthShell>
    <header class="flex flex-col gap-2">
      <h1 class="text-2xl font-semibold tracking-[-0.01em] text-ink">{{ done ? t('newPassword.doneTitle') : t('newPassword.title') }}</h1>
    </header>
    <Alert v-if="!token">{{ t('newPassword.missingToken') }}</Alert>
    <section v-else-if="done" class="flex flex-col gap-6" role="status">
      <div class="flex items-start gap-4 rounded-card bg-surface p-6 shadow-inset">
        <CircleCheck class="mt-0.5 size-5 shrink-0 text-mint" aria-hidden="true" />
        <p class="min-w-0 flex-1 text-sm leading-relaxed text-ink">{{ t('newPassword.done') }}</p>
      </div>
      <RouterLink
        :to="{ name: 'login' }"
        class="inline-flex min-h-12 w-full items-center justify-center rounded-button bg-blurple px-6 text-sm font-medium text-on-accent no-underline shadow-extruded transition-[box-shadow,color] duration-200 ease-out hover:text-on-accent hover:shadow-hover active:shadow-pressed focus-visible:outline-2 focus-visible:outline-offset-[3px] focus-visible:outline-blurple motion-reduce:transition-none sm:w-auto sm:self-start"
      >
        {{ t('newPassword.toLogin') }}
      </RouterLink>
    </section>
    <form v-else class="flex flex-col gap-6" novalidate @submit.prevent="submit">
      <div class="flex flex-col gap-4">
        <Field v-model="password" :label="t('newPassword.password')" type="password" autocomplete="new-password" :hint="t('newPassword.hint')" :error="shortError" />
        <Field v-model="confirm" :label="t('newPassword.confirm')" type="password" autocomplete="new-password" :error="mismatch" />
      </div>
      <Alert v-if="error">{{ error }}</Alert>
      <Button type="submit" variant="primary" size="lg" block class="min-h-12" :loading="busy">{{ t('newPassword.submit') }}</Button>
      <p class="text-sm leading-relaxed text-muted">{{ t('newPassword.note') }}</p>
    </form>
  </AuthShell>
</template>
