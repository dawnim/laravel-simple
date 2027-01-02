<script setup lang="ts">
  import { computed, ref, watch } from 'vue'
  import { useRouter } from '@tarojs/taro'
  import { billReasons, type Bills } from '../../../resources/js/types'
  import {
    auth,
    bbs,
    colors,
    t,
    theme,
    time,
    token,
    unavailable,
    usePage,
    useRecent,
    viewer
  } from '../forum'

  usePage('账户明细')
  const tabs = { score: '积分流水', balance: '余额流水' }
  const account = ref<keyof typeof tabs>(
    useRouter().params.account === 'balance' ? 'balance' : 'score'
  )
  const pages = {
    score: useRecent<Bills>('bills:score'),
    balance: useRecent<Bills>('bills:balance')
  }
  const bills = computed(() => pages[account.value].value)
  const error = ref('')
  let request = 0
  async function load(page = bills.value?.page || 1) {
    if (!token.value) return
    const id = ++request
    error.value = ''
    try {
      const data = await bbs.bills(page, account.value)
      if (id === request) pages[account.value].value = data
    } catch (e) {
      if (id !== request) return
      if (unavailable(e)) pages[account.value].value = undefined
      error.value = (e as Error).message
    }
  }
  watch([account, () => viewer.value?.[account.value]], () => load(), { immediate: true })
</script>
<template>
  <view class="screen pad" :class="theme" :style="colors">
    <view v-if="token" class="card">
      <view class="tabs row">
        <view
          v-for="(label, id) in tabs"
          :key="id"
          class="option"
          :class="{ active: account === id }"
          @tap="account = id"
        >
          {{ t(label) }}
        </view>
      </view>
      <view class="row between item name">
        {{ t(account === 'score' ? '可用积分' : '余额') }}
        <text class="brand title">{{ bills?.[account] ?? viewer?.[account] }}</text>
      </view>
      <view v-if="error" class="small danger" @tap="load()">{{ error }} · {{ t('重新加载') }}</view>
      <template v-if="bills">
        <view v-for="item in bills.items" :key="item.id" class="item row">
          <view class="grow">
            {{ t(billReasons[item.kind]) }}
            <view class="small muted">{{ time(item.created_at) }}</view>
          </view>
          <view class="amount" :class="item.value > 0 ? 'brand' : 'danger'">
            {{ item.value > 0 ? '+' : '' }}{{ item.value }}
            <view class="small muted">{{ t('变动后') }} {{ item.after }}</view>
          </view>
        </view>
        <view v-if="!bills.total" class="empty">
          {{ t(account === 'score' ? '暂无积分记录' : '暂无余额记录') }}
        </view>
        <view v-if="bills.total > bills.per_page" class="row between small brand">
          <button v-if="bills.page > 1" @tap="load(bills.page - 1)">{{ t('上一页') }}</button>
          <button
            v-if="bills.page * bills.per_page < bills.total"
            class="push"
            @tap="load(bills.page + 1)"
          >
            {{ t('下一页') }}
          </button>
        </view>
      </template>
      <view v-else-if="!error" class="empty">{{ t('正在加载…') }}</view>
    </view>
    <button v-else class="primary" @tap="auth">{{ t('登录青屿') }}</button>
  </view>
</template>
<style>
  .amount {
    text-align: right;
    font-variant-numeric: tabular-nums;
  }
</style>
