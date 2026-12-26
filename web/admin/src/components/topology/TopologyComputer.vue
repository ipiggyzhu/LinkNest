<script setup lang="ts">
import { useId } from 'vue'

const prefix = `computer-${useId().replace(/:/g, '')}`
</script>

<template>
  <div class="computer">
    <svg viewBox="0 0 260 224" role="img" aria-label="显示器、立式主机箱、键盘和鼠标">
      <defs>
        <linearGradient :id="`${prefix}-case`" x1="0" y1="0" x2="1" y2="1">
          <stop stop-color="#f3f6fa" /><stop offset=".55" stop-color="#e0e5ec" /><stop offset="1" stop-color="#cbd5e1" />
        </linearGradient>
        <linearGradient :id="`${prefix}-side`" x1="0" x2="1">
          <stop stop-color="#b9c9d9" /><stop offset="1" stop-color="#dce4ee" />
        </linearGradient>
        <linearGradient :id="`${prefix}-screen`" x1="0" y1="0" x2="0" y2="1">
          <stop stop-color="#c8d8e6" /><stop offset="1" stop-color="#e4edf3" />
        </linearGradient>
        <filter :id="`${prefix}-shadow`" x="-40%" y="-30%" width="190%" height="190%">
          <feDropShadow dx="5" dy="7" stdDeviation="5" flood-color="#aebdcd" flood-opacity=".6" />
          <feDropShadow dx="-4" dy="-4" stdDeviation="4" flood-color="#fff" flood-opacity=".95" />
        </filter>
      </defs>
      <g :filter="`url(#${prefix}-shadow)`" stroke="#f4f8fc" stroke-width="1.2" stroke-linejoin="round">
        <path d="M91 158 85 184H122L115 158" :fill="`url(#${prefix}-side)`" />
        <path d="M77 183H130L141 190H66Z" :fill="`url(#${prefix}-case)`" />
        <rect x="12" y="55" width="174" height="112" rx="9" :fill="`url(#${prefix}-case)`" />
        <rect x="20" y="63" width="158" height="91" rx="4" fill="#b8cadb" />
        <rect x="24" y="67" width="150" height="83" rx="2" :fill="`url(#${prefix}-screen)`" />
        <rect x="35" y="80" width="128" height="56" rx="5" fill="#e2eaf1" />
        <path d="M35 91H163" fill="none" stroke="#c6d4e0" />
        <g fill="none" stroke="#8eafbe" stroke-width="1.5">
          <path d="M63 113H88Q94 113 94 107V104H113M88 113Q94 113 94 119V123H113" />
          <rect x="49" y="106" width="16" height="15" rx="4" fill="#d5e0e9" />
          <rect x="113" y="99" width="28" height="9" rx="3" fill="#d5e0e9" stroke="#b6c8d9" />
          <rect x="113" y="119" width="28" height="9" rx="3" fill="#d5e0e9" stroke="#b6c8d9" />
        </g>
        <path d="M202 63 213 69V215L202 222Z" :fill="`url(#${prefix}-side)`" />
        <rect x="187" y="62" width="17" height="158" rx="4" :fill="`url(#${prefix}-case)`" />
        <path d="M191 72H200M191 78H200" stroke="#a8bbce" stroke-width="2" />
        <circle cx="195.5" cy="99" r="4" fill="#c4d2df" stroke="#a6bacc" />
        <path d="M195.5 94V99" stroke="#839db4" />
        <path d="M191 126H194M197 126H200" stroke="#9db5c8" stroke-width="2" />
        <path d="M191 149H200M191 156H200M191 163H200M191 170H200M191 177H200M191 184H200" stroke="#b4c6d7" />
        <path d="M31 196H143L154 214H19Z" :fill="`url(#${prefix}-case)`" />
        <path d="M35 200H140M31 205H144M26 210H149M46 198 42 209M61 198 58 209M76 198 74 209M91 198V209M106 198 108 209M121 198 125 209" fill="none" stroke="#b9cada" />
        <path d="M59 210H110" stroke="#b9cada" stroke-width="2" />
        <path d="M166 194C158 194 156 215 166 216S177 194 166 194Z" :fill="`url(#${prefix}-case)`" />
        <path d="M166 195V202M161 203H171" fill="none" stroke="#b4c6d7" />
      </g>
      <g fill="#89aaa9"><circle cx="57" cy="113" r="2" /><circle cx="195.5" cy="114" r="1.7" /></g>
      <g fill="#a4b9cd"><circle cx="42" cy="86" r="1" /><circle cx="47" cy="86" r="1" /><circle cx="99" cy="159" r="1.5" /></g>
    </svg>
    <strong>我的电脑<span> · 墙内</span></strong>
    <span class="computer-port" data-port="computer" aria-hidden="true" />
  </div>
</template>

<style scoped>
.computer { position: relative; width: 100%; color: #3d526b; text-align: center; }
svg { display: block; width: 100%; overflow: visible; }
strong { display: block; margin-top: 20px; font-size: 15px; font-weight: 650; }
.computer-port { position: absolute; top: 57%; right: 12%; width: 6px; height: 6px; border-radius: 50%; background: #eaffff; box-shadow: 0 0 8px #8fbecb; }
@media (max-width: 640px) {
  strong { margin-top: 7px; font-size: 10px; line-height: 1.35; }
  strong span { display: block; }
}
</style>
