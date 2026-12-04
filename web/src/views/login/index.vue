<template>
  <div class="login-page">
    <div class="login-split">
      <header class="login-topbar">
        <div class="brand">
          <span class="brand-tile">
            <img src="@/assets/images/isme.png" alt="" class="brand-image">
          </span>
          <span class="brand-name">{{ title }}</span>
        </div>

        <button
          class="theme-button"
          type="button"
          aria-label="切换主题"
          @click="toggleTheme"
        >
          <ToggleTheme class="theme-toggle" />
        </button>
      </header>

      <section class="visual">
        <!-- 图片占位：接入图片后给 .visual 设置 background-image，并移除 .image-placeholder 与虚线框 -->
        <div class="image-placeholder" aria-hidden="true">
          <i class="i-fe:image" />
          <span>Image</span>
        </div>

        <div class="visual-copy">
          <span class="copy-mark" aria-hidden="true" />
          <span class="poem-line line-a">所见清晰</span>
          <span class="poem-line line-b">所行从容</span>
          <span class="poem-caption cap-a">把复杂留给系统，</span>
          <span class="poem-caption cap-b">把从容留给你。</span>
        </div>
      </section>

      <section class="login-panel" aria-labelledby="login-title">
        <div class="panel-body">
          <div class="login-box">
            <span class="login-mark" aria-hidden="true" />
            <h1 id="login-title">
              登录控制台
            </h1>

            <form class="login-form" @submit.prevent="handleLogin">
              <div class="field">
                <label class="field-label" for="login-account">账号</label>
                <n-input
                  v-model:value="loginInfo.account"
                  class="login-input"
                  placeholder="请输入用户名"
                  :maxlength="20"
                  :input-props="{ id: 'login-account', autocomplete: 'username' }"
                >
                  <template #prefix>
                    <i class="field-icon i-fe:user" />
                  </template>
                </n-input>
              </div>

              <div class="field">
                <label class="field-label" for="login-password">密码</label>
                <n-input
                  v-model:value="loginInfo.password"
                  class="login-input"
                  :type="passwordVisible ? 'text' : 'password'"
                  placeholder="请输入密码"
                  :maxlength="20"
                  :input-props="{ id: 'login-password', autocomplete: 'current-password' }"
                >
                  <template #prefix>
                    <i class="field-icon i-fe:lock" />
                  </template>
                  <template #suffix>
                    <button
                      class="password-toggle"
                      type="button"
                      :aria-label="passwordVisible ? '隐藏密码' : '显示密码'"
                      @mousedown.prevent
                      @click="passwordVisible = !passwordVisible"
                    >
                      <i :class="passwordVisible ? 'i-fe:eye-off' : 'i-fe:eye'" />
                    </button>
                  </template>
                </n-input>
              </div>

              <div class="form-meta">
                <n-checkbox
                  class="login-checkbox"
                  :checked="isRemember"
                  label="记住我"
                  :on-update:checked="(val: boolean) => (isRemember = val)"
                />
              </div>

              <n-button
                class="login-button"
                type="primary"
                attr-type="submit"
                :loading="loading"
                :disabled="loading"
              >
                <template #icon>
                  <i class="i-fe:log-in" />
                </template>
                登录
              </n-button>
            </form>
          </div>
        </div>

        <footer class="login-footer">
          © {{ year }} {{ title }}
        </footer>
      </section>
    </div>
  </div>
</template>

<script setup lang="ts">
import type { LoginPayload, TokenPayload } from '@/types/app'
import { useStorage } from '@vueuse/core'
import { reactive, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import api from '@/api/auth'
import { ToggleTheme } from '@/components'
import { useAuthStore } from '@/store'
import { lStorage } from '@/utils'

const authStore = useAuthStore()
const router = useRouter()
const route = useRoute()
const title = import.meta.env.VITE_TITLE || 'Gin Layout'
const year = new Date().getFullYear()

const loginInfo = reactive<LoginPayload>({
  account: '',
  password: '',
})

const localLoginInfo = lStorage.get(
  'loginInfo',
) as Partial<LoginPayload> | null
if (localLoginInfo) {
  loginInfo.account = localLoginInfo.account || ''
  loginInfo.password = localLoginInfo.password || ''
}

const isRemember = useStorage('isRemember', true)
const loading = ref(false)
const passwordVisible = ref(false)

function toggleTheme(event: MouseEvent) {
  const icon = document.getElementById('toggleTheme')
  if (icon && event.target !== icon)
    icon.click()
}

async function handleLogin() {
  if (loading.value)
    return
  const { account, password } = loginInfo
  if (!account || !password)
    return $message.warning('请输入用户名和密码')
  try {
    loading.value = true
    $message.loading('正在验证，请稍后...', { key: 'login' })
    const data = await api.login({
      account,
      password: password.toString(),
    })
    if (isRemember.value)
      lStorage.set('loginInfo', { account, password }, undefined)
    else lStorage.remove('loginInfo')
    onLoginSuccess(data)
  }
  catch (error) {
    $message.destroy('login')
    console.error(error)
  }
  loading.value = false
}

async function onLoginSuccess(data: TokenPayload = {}) {
  authStore.setToken(data)
  $message.loading('登录中...', { key: 'login' })
  try {
    $message.success('登录成功', { key: 'login' })
    if (route.query.redirect) {
      const { redirect, ...query } = route.query
      router.push({ path: String(redirect), query })
    }
    else {
      router.push('/')
    }
  }
  catch (error) {
    console.error(error)
    $message.destroy('login')
  }
}
</script>

<style scoped>
.login-page {
  --auth-panel: #ffffff;
  --auth-border: #e4ebe9;
  --auth-text: #1f2d33;
  --auth-muted: #5d6d6c;
  --auth-subtle: #7d8d91;
  --auth-field: #f7faf9;
  --auth-visual-1: #e9f2ee;
  --auth-visual-2: #dfeae5;
  --auth-visual-3: #eef5f2;
  --auth-scrim-top: rgba(251, 253, 252, 0.8);
  --auth-scrim: rgba(251, 253, 252, 0.55);
  --auth-scrim-strong: rgba(251, 253, 252, 0.72);
  --auth-halo: rgba(251, 253, 252, 0.62);
  --auth-dash: rgba(49, 108, 114, 0.16);
  --auth-placeholder: rgba(49, 108, 114, 0.36);
  --auth-icon-bg: rgba(255, 255, 255, 0.7);
  --auth-icon-border: rgba(49, 108, 114, 0.12);
  --auth-copy-accent: #7b9691;
  --auth-copy-shadow: 0 4px 24px rgba(31, 45, 51, 0.08);
  position: relative;
  height: 100%;
  overflow-y: auto;
  color: var(--auth-text);
  background: var(--auth-panel);
}

.dark .login-page {
  --auth-panel: #1a2329;
  --auth-border: #2a353b;
  --auth-text: #e7edee;
  --auth-muted: #9aa8ac;
  --auth-subtle: #74858a;
  --auth-field: #141d22;
  --auth-visual-1: #182422;
  --auth-visual-2: #14201e;
  --auth-visual-3: #1c2a27;
  --auth-scrim-top: rgba(20, 29, 32, 0.7);
  --auth-scrim: rgba(20, 29, 32, 0.55);
  --auth-scrim-strong: rgba(20, 29, 32, 0.72);
  --auth-halo: rgba(10, 18, 18, 0.55);
  --auth-dash: rgba(154, 178, 175, 0.16);
  --auth-placeholder: rgba(154, 178, 175, 0.32);
  --auth-icon-bg: rgba(26, 35, 41, 0.7);
  --auth-icon-border: rgba(255, 255, 255, 0.12);
  --auth-copy-accent: #8aa39f;
  --auth-copy-shadow: 0 4px 24px rgba(0, 0, 0, 0.35);
}

.login-split {
  position: relative;
  display: grid;
  grid-template-columns: 1.4fr 1fr;
  height: 100%;
  min-height: 700px;
}

.login-topbar {
  position: absolute;
  top: 0;
  right: 0;
  left: 0;
  z-index: 5;
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 34px 46px;
  pointer-events: none;
}

.login-topbar > * {
  pointer-events: auto;
}

.brand {
  display: flex;
  align-items: center;
  gap: 11px;
  color: var(--auth-text);
  font-size: 14px;
  font-weight: 600;
  letter-spacing: 0.01em;
  line-height: 1.2;
}

.brand-tile {
  display: grid;
  place-items: center;
  width: 34px;
  height: 34px;
  border-radius: 9px;
  background: rgb(var(--primary-color));
  box-shadow: 0 8px 18px rgba(var(--primary-color), 0.18);
}

.brand-image {
  width: 21px;
  height: 21px;
  object-fit: contain;
}

.theme-button {
  display: grid;
  place-items: center;
  width: 34px;
  height: 34px;
  padding: 0;
  border: 1px solid var(--auth-icon-border);
  border-radius: 50%;
  color: var(--auth-muted);
  background: var(--auth-icon-bg);
  cursor: pointer;
  font-size: 17px;
  transition:
    color 0.2s ease,
    border-color 0.2s ease;
}

.theme-button:hover {
  color: rgb(var(--primary-color));
  border-color: rgba(var(--primary-color), 0.35);
}

.theme-button:focus-visible {
  outline: 2px solid rgba(var(--primary-color), 0.45);
  outline-offset: 2px;
}

.theme-toggle {
  margin-right: 0;
  font-size: 17px;
  pointer-events: none;
}

.visual {
  position: relative;
  overflow: hidden;
  background: linear-gradient(145deg, var(--auth-visual-1) 0%, var(--auth-visual-2) 54%, var(--auth-visual-3) 100%);
}

.visual::before {
  position: absolute;
  inset: 24px;
  z-index: 1;
  content: '';
  border: 1px dashed var(--auth-dash);
  border-radius: 16px;
  pointer-events: none;
}

.visual::after {
  position: absolute;
  inset: 0;
  z-index: 1;
  content: '';
  background:
    radial-gradient(460px 240px at 6% 0%, var(--auth-scrim-top), transparent 70%),
    linear-gradient(180deg, transparent 40%, var(--auth-scrim) 74%, var(--auth-scrim-strong) 100%);
  pointer-events: none;
}

.image-placeholder {
  position: absolute;
  top: 44%;
  left: 50%;
  z-index: 1;
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 10px;
  color: var(--auth-placeholder);
  transform: translate(-50%, -50%);
}

.image-placeholder i {
  font-size: 30px;
}

.image-placeholder span {
  font-size: 9px;
  letter-spacing: 0.22em;
  text-transform: uppercase;
}

.visual-copy {
  position: absolute;
  bottom: 72px;
  left: 64px;
  z-index: 2;
  animation: floaty 9s ease-in-out infinite;
  will-change: transform;
}

.visual-copy::before {
  position: absolute;
  inset: -64px -90px -54px -70px;
  z-index: -1;
  content: '';
  background: radial-gradient(58% 62% at 42% 52%, var(--auth-halo), transparent 76%);
  filter: blur(16px);
}

.copy-mark {
  display: block;
  width: 30px;
  height: 2px;
  border-radius: 2px;
  background: rgb(var(--primary-color));
  opacity: 0.5;
}

.poem-line {
  display: block;
  font-weight: 400;
  white-space: nowrap;
  text-shadow: var(--auth-copy-shadow);
}

.line-a {
  color: var(--auth-text);
  font-size: clamp(38px, 3.4vw, 50px);
  letter-spacing: 0.16em;
  line-height: 1.35;
}

.line-b {
  margin: 8px 0 0 94px;
  color: var(--auth-copy-accent);
  font-size: clamp(30px, 2.8vw, 42px);
  letter-spacing: 0.2em;
  line-height: 1.35;
}

.poem-caption {
  display: block;
  color: var(--auth-muted);
  font-size: 13px;
  letter-spacing: 0.08em;
  line-height: 2;
  text-shadow: var(--auth-copy-shadow);
}

.cap-a {
  margin-top: 22px;
}

.cap-b {
  margin-left: 94px;
}

@keyframes floaty {
  0%,
  100% {
    transform: translate3d(0, 0, 0);
  }

  50% {
    transform: translate3d(0, -9px, 0);
  }
}

.login-panel {
  display: flex;
  flex-direction: column;
  padding: 0 48px;
  border-left: 1px solid var(--auth-border);
  background: var(--auth-panel);
}

.panel-body {
  display: grid;
  flex: 1;
  place-items: center;
}

.login-box {
  width: 100%;
  max-width: 420px;
}

.login-mark {
  display: block;
  width: 26px;
  height: 2px;
  border-radius: 2px;
  background: rgb(var(--primary-color));
  opacity: 0.5;
}

.login-box h1 {
  margin: 20px 0 0;
  color: var(--auth-text);
  font-size: 24px;
  font-weight: 500;
  letter-spacing: 0.08em;
  line-height: 1.4;
}

.login-form {
  display: grid;
  gap: 20px;
  margin-top: 34px;
}

.field {
  display: grid;
  gap: 9px;
}

.field-label {
  color: var(--auth-muted);
  font-size: 12px;
  font-weight: 500;
  letter-spacing: 0.08em;
  transition: color 0.2s ease;
}

.field:focus-within .field-label {
  color: rgb(var(--primary-color));
}

.login-input.n-input {
  --n-height: 44px !important;
  --n-font-size: 14px !important;
  --n-border-radius: 8px !important;
  --n-color: var(--auth-field) !important;
  --n-color-focus: var(--auth-panel) !important;
  --n-text-color: var(--auth-text) !important;
  --n-caret-color: rgb(var(--primary-color)) !important;
  --n-placeholder-color: var(--auth-subtle) !important;
  --n-border: 1px solid var(--auth-border) !important;
  --n-border-hover: 1px solid rgba(var(--primary-color), 0.4) !important;
  --n-border-focus: 1px solid rgba(var(--primary-color), 0.55) !important;
  --n-box-shadow-focus: 0 0 0 3px rgba(var(--primary-color), 0.1) !important;
  --n-line-height-textarea: 44px !important;
}

.login-input :deep(.n-input-wrapper) {
  align-items: center;
  padding-left: 12px;
  padding-right: 10px;
}

.login-input :deep(.n-input__input-el) {
  height: 44px;
  line-height: 44px;
}

.field-icon {
  margin-right: 8px;
  color: var(--auth-subtle);
  font-size: 15px;
  transition: color 0.2s ease;
}

.field:focus-within .field-icon {
  color: rgb(var(--primary-color));
}

.password-toggle {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 28px;
  height: 28px;
  padding: 0;
  border: 0;
  border-radius: 6px;
  color: var(--auth-subtle);
  background: transparent;
  cursor: pointer;
  font-size: 15px;
  transition:
    color 0.2s ease,
    background-color 0.2s ease;
}

.password-toggle:hover {
  color: rgb(var(--primary-color));
  background: rgba(var(--primary-color), 0.07);
}

.password-toggle:focus-visible {
  outline: 2px solid rgba(var(--primary-color), 0.45);
  outline-offset: 1px;
}

.form-meta {
  display: flex;
  align-items: center;
  min-height: 22px;
}

.login-checkbox :deep(.n-checkbox__label) {
  color: var(--auth-muted);
  font-size: 12px;
}

.login-button {
  width: 100%;
  height: 46px;
  border-radius: 8px;
  font-size: 13px;
  font-weight: 500;
  letter-spacing: 0.18em;
}

.login-button :deep(.n-button__content) {
  gap: 8px;
}

.login-footer {
  padding: 0 0 28px;
  color: var(--auth-subtle);
  font-size: 11px;
  letter-spacing: 0.04em;
  text-align: center;
}

@media (prefers-reduced-motion: reduce) {
  .visual-copy {
    animation: none;
  }

  .theme-toggle,
  .field-label,
  .field-icon,
  .password-toggle {
    transition: none;
  }
}

@media (max-width: 900px) {
  .login-split {
    display: flex;
    flex-direction: column;
    height: auto;
    min-height: 100%;
  }

  .visual {
    min-height: 44vh;
    flex-shrink: 0;
  }

  .visual::before {
    inset: 16px;
  }

  .visual-copy {
    right: 24px;
    bottom: 28px;
    left: 24px;
  }

  .line-a {
    font-size: 30px;
    letter-spacing: 0.12em;
  }

  .line-b {
    margin: 5px 0 0 56px;
    font-size: 25px;
    letter-spacing: 0.16em;
  }

  .poem-caption {
    font-size: 12px;
  }

  .cap-a {
    margin-top: 14px;
  }

  .cap-b {
    margin-left: 56px;
  }

  .copy-mark {
    width: 24px;
  }

  .image-placeholder {
    top: 38%;
  }

  .image-placeholder i {
    font-size: 24px;
  }

  .login-panel {
    flex: 1;
    padding: 30px 24px 22px;
    border-left: 0;
    border-top: 1px solid var(--auth-border);
  }

  .login-box {
    max-width: 420px;
    margin: 0 auto;
  }

  .login-box h1 {
    font-size: 22px;
  }

  .login-form {
    margin-top: 28px;
  }

  .login-footer {
    padding-top: 24px;
  }

  .login-topbar {
    padding: 20px 22px;
  }
}
</style>
