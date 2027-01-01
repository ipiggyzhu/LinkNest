import { createApp } from 'vue'
import { VueQueryPlugin } from '@tanstack/vue-query'
import { initTheme } from '@linknest/ui'
import App from './App.vue'
import { router } from './router'
import { i18n } from './i18n'
import { queryClient } from './lib/query-client'
import './main.css'

// 颜色与 main.css 的 --color-bg（浅色 / 深色）一致
initTheme({ themeColor: { light: '#f5f7fb', dark: '#0b1120' } })

createApp(App).use(router).use(i18n).use(VueQueryPlugin, { queryClient }).mount('#app')
