<template>
  <div class="login-container" :style="bgStyle">
    <div class="login-box">
      <div class="login-title">
        <h1>{{ siteName }}</h1>
        <p>{{ siteDesc }}</p>
      </div>

      <a-form
        :model="formState"
        :rules="rules"
        ref="formRef"
        @finish="handleSubmit"
        layout="vertical"
      >
        <a-form-item name="username">
          <a-input
            v-model:value="formState.username"
            size="large"
            placeholder="用户名"
            aria-label="用户名"
            autocomplete="username"
            :prefix="h(UserOutlined)"
          />
        </a-form-item>

        <a-form-item name="password">
          <a-input-password
            v-model:value="formState.password"
            size="large"
            placeholder="密码"
            aria-label="密码"
            autocomplete="current-password"
            :prefix="h(LockOutlined)"
          />
        </a-form-item>

        <!-- 验证码 -->
        <a-form-item name="captchaText" v-if="captchaEnabled">
          <a-input
            v-model:value="formState.captchaText"
            size="large"
            placeholder="验证码"
            aria-label="验证码"
            :readonly="!captchaImage"
            autocomplete="off"
            :prefix="h(SafetyOutlined)"
          >
            <template #suffix>
              <button type="button" class="captcha-refresh" :disabled="captchaBusy || loading"
                :aria-label="captchaImage ? '刷新验证码' : '重新加载验证码'" @click="fetchCaptcha">
                <img v-if="captchaImage" class="captcha-img" :src="captchaImage" alt="验证码"
                  title="看不清？点击刷新" @error="clearCaptcha" />
                <span v-else aria-live="polite">{{ captchaBusy ? '加载中…' : '加载失败，重试' }}</span>
              </button>
            </template>
          </a-input>
        </a-form-item>

        <a-form-item v-if="loginError">
          <a-alert type="error" :message="loginError" show-icon :closable="false" />
        </a-form-item>

        <a-form-item>
          <a-button
            type="primary"
            size="large"
            block
            :loading="loading"
            :disabled="!ready"
            html-type="submit"
          >
            登录
          </a-button>
        </a-form-item>
      </a-form>

      <div class="login-footer">
        <a-checkbox v-model:checked="rememberMe">记住用户名</a-checkbox>
        <a @click="forgotPassword">忘记密码？</a>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, h, computed, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { message } from 'ant-design-vue'
import { UserOutlined, LockOutlined, SafetyOutlined } from '@ant-design/icons-vue'
import { useUserStore } from '@/stores/user'
import { commonApi } from '@/api/common'
import { captchaApi } from '@/api/auth'

const router = useRouter()
const userStore = useUserStore()

// 状态
const loading = ref(false)
// 登录失败原因常驻在表单里：后端区分验证码错误、密码错误、账号锁定并给出各自文案，
// 只用 3 秒消失的 toast 展示，用户很容易错过真正的原因
const loginError = ref('')
const rememberMe = ref(false)
const REMEMBER_KEY = 'adminx_remember_username' 
const captchaEnabled = ref(false)
const captchaImage = ref('')
const captchaId = ref('')
const captchaBusy = ref(false)
const siteLoaded = ref(false)
const ready = computed(() => siteLoaded.value && (!captchaEnabled.value || (!captchaBusy.value && !!captchaId.value)))
const formRef = ref()
const siteName = ref('AdminX')
const siteDesc = ref('企业级 Admin 框架')
const loginBgImage = ref('')

// 表单状态
const formState = reactive({
  username: '',
  password: '',
  captchaText: '',
})

// 表单验证规则（用 computed 使 captchaText 的 required 随 captchaEnabled 动态变化，
// 否则 rules 在 setup 求值一次后不再更新）
const rules = computed(() => ({
  username: [{ required: true, message: '请输入用户名', trigger: 'blur' }],
  password: [{ required: true, message: '请输入密码', trigger: 'blur' }],
  captchaText: [{ required: captchaEnabled.value, message: '请输入验证码', trigger: 'blur' }],
}))

function clearCaptcha() {
  captchaId.value = ''
  captchaImage.value = ''
  formState.captchaText = ''
}

// 首次加载、手动换图和失败后的重试共用同一入口；旧图和输入必须一起失效。
async function fetchCaptcha() {
  if (captchaBusy.value) return
  captchaBusy.value = true
  clearCaptcha()
  try {
    const res = await captchaApi.getCaptcha()
    if (!res.image || !res.captchaId) return
    captchaId.value = res.captchaId
    captchaImage.value = res.image
  } catch {
    // 失败后保留可操作的重试按钮，无需重新输入账号和密码。
  } finally {
    captchaBusy.value = false
  }
}

// 提交登录
const handleSubmit = async () => {
  // 在输入框按回车走原生 form submit，绕过按钮的 loading 禁用；第二次提交会复用
  // 已被消费的一次性验证码，必然失败并闪一次“验证码错误”。必须在置 loading 之前拦住。
  if (loading.value || !ready.value) return
  loading.value = true
  loginError.value = ''
  try {
    await userStore.login(
      formState.username,
      formState.password,
      captchaEnabled.value ? captchaId.value : undefined,
      captchaEnabled.value ? formState.captchaText : undefined
    )

    await Promise.all([userStore.fetchUserInfo(), userStore.fetchSiteInfo()])
    // 记住我：仅记住用户名（密码绝不落盘）
    try {
      if (rememberMe.value) localStorage.setItem(REMEMBER_KEY, formState.username)
      else localStorage.removeItem(REMEMBER_KEY)
    } catch { /* 隐私模式忽略 */ }
    message.success('登录成功')
    router.push(userStore.user?.home_page || '/')
  } catch (e) {
    // 拦截器 reject 的 Error.message 就是后端 msg；axios 自身的英文错误不进内联提示
    const reason = e instanceof Error ? e.message : ''
    loginError.value =
      reason && !reason.startsWith('Request failed') && reason !== 'Network Error'
        ? reason
        : '登录失败，请检查网络后重试'
    // 验证码一次性消费：失败后必须换一张，同时清空输入框里上一张的字符。
    // 只换图不清空的话，用户接着点登录提交的还是旧字符，必然再报一次验证码错误。
    if (captchaEnabled.value) fetchCaptcha()
  } finally {
    loading.value = false
  }
}

// 忘记密码
const forgotPassword = () => {
  message.info('请联系管理员重置密码')
}

// 计算背景样式
const bgStyle = computed(() => {
  if (loginBgImage.value) {
    return {
      background: `url(${loginBgImage.value}) center / cover no-repeat`,
    }
  }
  // 为空时使用 CSS 中定义的默认渐变
  return {}
})

// 挂载时读站点信息里的验证码开关（公共端点返回，后端默认开启）。
// 读不到时按“需要”处理：登录页宁可多显示一次验证码，也不能漏掉这层防爆破校验。
onMounted(async () => {
  // 清除残留的旧 token
  userStore.clearToken()
  // 回填记住的用户名
  try {
    const remembered = localStorage.getItem(REMEMBER_KEY)
    if (remembered) {
      rememberMe.value = true
      formState.username = remembered
    }
  } catch { /* ignore */ }
  // 站点名称/背景图/验证码开关以配置中心为唯一事实源
  // （此前本地 localStorage 值会覆盖服务端配置）
  let captchaRequired = true
  try {
    const res = await commonApi.getSiteInfo()
    siteName.value = res.site_name
    siteDesc.value = res.site_desc
    loginBgImage.value = res.login_bg_image || ''
    if (typeof res.login_captcha_required === 'boolean') captchaRequired = res.login_captcha_required
  } catch (e) {
    // 使用默认值（含验证码默认开启）
  }
  captchaEnabled.value = captchaRequired
  siteLoaded.value = true
  if (captchaRequired) await fetchCaptcha()
})
</script>

<style scoped>
.login-container {
  min-height: 100vh;
  display: flex;
  align-items: center;
  justify-content: center;
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
}

.login-box {
  width: 400px;
  padding: 40px;
  background: #fff;
  border-radius: 8px;
  box-shadow: 0 8px 24px rgba(0, 0, 0, 0.15);
}

.login-title {
  text-align: center;
  margin-bottom: 32px;
}

.login-title h1 {
  font-size: 28px;
  color: #333;
  margin-bottom: 8px;
}

.login-title p {
  color: #666;
  font-size: 14px;
}

.captcha-refresh {
  border: 0;
  padding: 0;
  background: transparent;
  color: var(--ant-color-primary);
  font-size: 14px;
  cursor: pointer;
}
.captcha-refresh:disabled { cursor: wait; }
.captcha-img {
  width: 120px;
  height: 40px;
  object-fit: cover;
  border-radius: 4px;
  cursor: pointer;
  display: block;
}

.login-footer {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-top: 16px;
}

@media (max-width: 576px) {
  .login-box {
    width: 90%;
    padding: 24px;
  }
}
</style>
