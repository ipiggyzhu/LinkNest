<script setup lang="ts">
import { ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { errorText } from '@linknest/api'
import { Alert, Button, Card } from '@linknest/ui'
import { Fingerprint } from 'lucide-vue-next'
import { login, passkeyError, supported } from '../lib/passkey'
import { useSession } from '../lib/session'
import Logo from '../components/Logo.vue'

const route = useRoute()
const router = useRouter()
const session = useSession()
const error = ref('')
const busy = ref(false)

async function go() {
  error.value = ''
  busy.value = true
  try {
    await login()
    await session.load()
    const next = typeof route.query.next === 'string' && route.query.next.startsWith('/') ? route.query.next : '/'
    router.replace(next)
  } catch (e) {
    error.value = passkeyError(e) ?? errorText(e)
  } finally {
    busy.value = false
  }
}
</script>

<template>
  <main class="flex min-h-dvh w-full items-center justify-center bg-surface px-4 py-12 sm:px-6">
    <Card class="neu-hero flex w-full max-w-[440px] flex-col gap-6 rounded-[24px] bg-surface p-6 sm:p-8">
      <div class="flex items-center justify-between gap-4">
        <Logo />
        <div class="neu-well flex size-12 shrink-0 items-center justify-center rounded-[16px] bg-surface">
          <Fingerprint class="size-6 text-blurple" aria-hidden="true" />
        </div>
      </div>

      <div class="flex flex-col gap-2">
        <span class="text-xs font-medium tracking-[0.08em] text-muted">管理后台</span>
        <h1 class="text-2xl font-semibold text-ink">运营者登录</h1>
        <p class="text-sm leading-relaxed text-muted">用注册时绑定的 passkey 登录。网页登录后才能批准敏感变更。</p>
      </div>

      <Alert v-if="!supported()" tone="warn">这个浏览器不支持 passkey，换一个较新的浏览器再试。</Alert>
      <Alert v-if="error">{{ error }}</Alert>

      <Button
        variant="primary"
        size="lg"
        block
        class="min-h-[48px]"
        :loading="busy"
        :disabled="!supported()"
        @click="go"
      >
        <Fingerprint v-if="!busy" class="size-5 shrink-0" aria-hidden="true" />
        用 passkey 登录
      </Button>

      <div class="neu-well flex flex-col gap-2 rounded-[16px] bg-surface p-4 text-xs leading-relaxed text-muted">
        <p>还没有账号？让现有运营者在服务器上运行</p>
        <div class="overflow-x-auto">
          <code class="font-mono text-xs font-medium whitespace-nowrap text-ink">linknest-server operator invite -name 名字</code>
        </div>
        <p>生成邀请链接。</p>
      </div>
    </Card>
  </main>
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
