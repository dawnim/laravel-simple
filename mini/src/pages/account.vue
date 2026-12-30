<script setup lang="ts">
  import { ref, reactive } from 'vue'
  import Taro from '@tarojs/taro'
  import { bbs, colors, loadProfile, notice, setSession, t, theme, usePage } from '../forum'
  import coast from '../../../resources/js/images/coast.svg?raw'

  usePage('账号')
  const account = reactive({ name: '', username: '', email: '', password: '' })
  const signup = ref(false)
  const busy = ref(false)
  const error = ref('')
  async function submit() {
    if (busy.value) return
    busy.value = true
    error.value = ''
    try {
      const { token } = await bbs.login(
        signup.value ? account : { email: account.email, password: account.password },
        signup.value
      )
      setSession(token)
      await loadProfile()
      if (Taro.getCurrentPages().length > 1) await Taro.navigateBack()
      else await Taro.redirectTo({ url: '/pages/home' })
      notice(signup.value ? '欢迎加入青屿' : '欢迎回来')
    } catch (e) {
      error.value = (e as Error).message
    } finally {
      busy.value = false
    }
  }
</script>
<template>
  <view class="screen account" :class="theme" :style="colors">
    <image
      class="coast"
      :src="'data:image/svg+xml,' + encodeURIComponent(coast)"
      mode="aspectFill"
    />
    <view class="welcome">{{ t(signup ? '加入青屿' : '登录青屿') }}</view>
    <view class="muted">{{ t('记录生活里的小事，和有趣的人聊聊。') }}</view>
    <view class="card column">
      <template v-if="signup">
        <input v-model.trim="account.name" class="field" :placeholder="t('昵称')" />
        <input v-model.trim="account.username" class="field" :placeholder="t('用户名')" />
        <view class="small muted">{{ t('3～30 位小写字母、数字或下划线，首位为字母') }}</view>
      </template>
      <input
        id="identifier"
        v-model.trim="account.email"
        class="field"
        :placeholder="t(signup ? '邮箱' : '用户名或邮箱')"
      />
      <input
        id="password"
        v-model="account.password"
        class="field"
        :password="true"
        :placeholder="t('密码')"
        @confirm="submit"
      />
      <text v-if="error" class="danger small">{{ error }}</text>
      <button
        id="login"
        class="primary"
        :disabled="busy || !account.email || !account.password"
        @tap="submit"
      >
        {{ t(signup ? '注册' : '登录') }}
      </button>
    </view>
    <button class="brand" @tap="((signup = !signup), (error = ''))">
      {{ t(signup ? '已有账号？去登录' : '注册') }}
    </button>
  </view>
</template>
<style>
  .account {
    padding: 10vh 22px 20px;
  }
  .coast {
    width: 100%;
    height: 120px;
    border-radius: 18px;
  }
  .dark .coast {
    filter: brightness(0.75);
  }
  .welcome {
    font-weight: 700;
    font-size: 25px;
    margin: 18px 0 4px;
  }
  .account .card {
    margin: 28px 0 16px;
    padding: 20px;
  }
  .account .primary {
    margin-top: 4px;
    height: 44px;
  }
</style>
