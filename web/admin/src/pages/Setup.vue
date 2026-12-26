<script setup lang="ts">
import { computed, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { errorText } from '@linknest/api'
import { Alert, Button, Card } from '@linknest/ui'
import { KeyRound } from 'lucide-vue-next'
import { passkeyError, register, supported } from '../lib/passkey'
import { useSession } from '../lib/session'
import Logo from '../components/Logo.vue'

const route = useRoute()
const router = useRouter()
const session = useSession()
const invite = computed(() => (typeof route.query.invite === 'string' ? route.query.invite : ''))
const error = ref('')
const busy = ref(false)

async function go() {
  error.value = ''
  busy.value = true
  try {
    await register(invite.value)
    await session.load()
    router.replace({ name: 'overview' })
  } catch (e) {
    error.value = passkeyError(e) ?? errorText(e)
  } finally {
    busy.value = false
  }
}
</script>

<template>
  <main class="flex min-h-dvh w-full items-center justify-center bg-surface px-4 py-12 sm:px-6">
    <Card class="neu-hero flex w-full max-w-[460px] flex-col gap-6 rounded-[24px] bg-surface p-6 sm:p-8">
      <div class="flex items-center justify-between gap-4">
        <Logo />
        <div class="neu-well flex size-12 shrink-0 items-center justify-center rounded-[16px] bg-surface">
          <KeyRound class="size-5 text-blurple" aria-hidden="true" />
        </div>
      </div>

      <div class="flex flex-col gap-2">
        <span class="text-xs font-medium tracking-[0.08em] text-muted">运营者注册</span>
        <h1 class="text-2xl font-semibold text-ink">注册 passkey</h1>
        <p class="text-sm leading-relaxed text-muted">这条邀请链接 24 小时内有效，只能用一次。注册后用这把 passkey 登录 Admin、批准敏感变更。</p>
      </div>

      <Alert v-if="!invite">链接里没有邀请码。请打开 <code class="font-mono">linknest-server operator invite</code> 输出的完整链接。</Alert>
      <Alert v-else-if="!supported()" tone="warn">这个浏览器不支持 passkey，换一个较新的浏览器再试。</Alert>
      <Alert v-if="error">{{ error }}</Alert>

      <Button
        variant="primary"
        size="lg"
        block
        class="min-h-[48px]"
        :loading="busy"
        :disabled="!invite || !supported()"
        @click="go"
      >
        <KeyRound v-if="!busy" class="size-5 shrink-0" aria-hidden="true" />
        创建 passkey
      </Button>

      <div class="neu-well rounded-[16px] bg-surface p-4 text-xs leading-relaxed text-muted">
        建议注册后在「账户与凭证」里再添加一把备用 passkey，丢了设备也能登录。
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
