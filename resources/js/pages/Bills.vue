<script setup lang="ts">
  import { ref, watch } from 'vue'
  import { useRoute } from 'vue-router'
  import { Coins, Wallet } from 'lucide-vue-next'
  import { bbs } from '../api/request'
  import { mobile, time } from '../forum'
  import { locale, t } from '../i18n'
  import { requireLogin, viewer } from '../session'
  import { billReasons } from '../types'
  import { usePage } from '../composables/pages'
  import { useList } from '../composables/list'
  import ContentSkeleton from '../components/ContentSkeleton.vue'
  import Pager from '../components/Pager.vue'

  const account = useRoute().query.account === 'balance' ? 'balance' : 'score'
  const { page, list } = usePage('bills:' + account, () => {
    const page = ref(1)
    return { page, list: useList(() => bbs.bills(page.value, account)) }
  })
  const { data: bills, loading, load } = list
  watch(
    [page, () => viewer.value?.score, () => viewer.value?.balance],
    () => {
      if (viewer.value) return load()
    },
    { immediate: true }
  )
</script>
<template>
  <section class="panel stack settings ledger">
    <h2 v-if="!mobile">{{ t('账户明细') }}</h2>
    <template v-if="viewer">
      <nav class="accounts" :aria-label="t('账户明细')">
        <RouterLink
          v-for="(label, key) in { score: '积分流水', balance: '余额流水' }"
          :key="key"
          replace
          :to="{ query: key === 'score' ? {} : { account: key } }"
          :aria-current-value="key === account ? 'page' : 'false'"
          :class="{ chosen: key === account }"
        >
          <span class="row"> <Coins v-if="key === 'score'" /><Wallet v-else />{{ t(label) }} </span>
          <strong>{{ (bills?.[key] ?? viewer[key])?.toLocaleString(locale) }}</strong>
        </RouterLink>
      </nav>
      <div v-if="bills">
        <div class="row bill" v-for="bill in bills.items" :key="bill.id">
          <div>
            {{ t(billReasons[bill.kind]) }}<small>{{ time(bill.created_at) }}</small>
          </div>
          <div class="push">
            <b :class="bill.value > 0 ? 'accent' : 'danger'">
              {{ bill.value.toLocaleString(locale, { signDisplay: 'always' }) }}
            </b>
            <small>{{ t('变动后') }} {{ bill.after.toLocaleString(locale) }}</small>
          </div>
        </div>
        <p class="empty" v-if="!bills.total">
          {{ t(account === 'score' ? '暂无积分记录' : '暂无余额记录') }}
        </p>
        <Pager v-bind="bills" @go="page = $event" />
      </div>
      <ContentSkeleton v-else-if="loading" :count="3" compact />
      <div v-else class="empty"
        ><button @click="load">{{ t('重新加载') }}</button></div
      >
    </template>
    <button v-else class="primary" @click="requireLogin">{{ t('登录') }}</button>
  </section>
</template>
<style scoped>
  .ledger {
    font-variant-numeric: tabular-nums;
  }
  .accounts {
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 12px;
  }
  .accounts a {
    border: 1px solid var(--line);
    padding: 12px 15px;
    border-radius: 14px;
    color: var(--muted);
    font-size: 13px;
  }
  .accounts .chosen {
    background: var(--wash);
    border-color: var(--accent);
    color: var(--accent);
  }
  .accounts .row {
    gap: 6px;
  }
  .accounts svg {
    width: 16px;
  }
  .accounts strong {
    display: block;
    font-size: 23px;
    overflow-wrap: anywhere;
  }
  .bill {
    padding-block: 12px;
  }
  .bill + .bill {
    border-top: 1px solid var(--line);
  }
  .bill .push {
    text-align: right;
  }
  .bill small {
    display: block;
    color: var(--muted);
  }
</style>
