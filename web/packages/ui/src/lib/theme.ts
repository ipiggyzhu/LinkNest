// StyleKit 新拟物派固定浅色主题（无深色模式）。
// 保留既有导出签名以兼容调用方；<html data-theme> 恒为 light，theme-color 恒为 #e0e5ec。
import { ref } from 'vue'

export type ThemePref = 'system' | 'light' | 'dark'

export interface ThemeOptions {
  /** 兼容保留；新拟物派固定同步 theme-color 为 #e0e5ec。 */
  themeColor?: { light: string; dark: string }
}

const THEME_COLOR = '#e0e5ec'

export const themePref = ref<ThemePref>('light')
export const isDark = ref(false)

/** 在 app 入口调用一次：固定应用浅色主题与 theme-color。 */
export function initTheme(_options: ThemeOptions = {}) {
  themePref.value = 'light'
  isDark.value = false
  if (typeof document !== 'undefined') {
    document.documentElement.dataset.theme = 'light'
    document
      .querySelector('meta[name="theme-color"]')
      ?.setAttribute('content', THEME_COLOR)
  }
}

/** 兼容保留：新拟物派固定浅色，保持 light 不切换。 */
export function cycleTheme() {
  themePref.value = 'light'
  isDark.value = false
}
