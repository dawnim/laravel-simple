<script setup lang="ts">
  import { computed, onMounted, ref } from 'vue'
  import { useData, withBase } from 'vitepress'
  import { Bot, Check, Copy, GitBranch, Terminal } from 'lucide-vue-next'

  const { lang } = useData()
  const en = computed(() => lang.value === 'en')
  const tabs = [
    { name: 'CLI', icon: Terminal },
    { name: 'GitHub', icon: GitBranch },
    { name: 'Agent', icon: Bot }
  ]
  const active = ref('CLI')
  const command = computed(() => active.value === 'CLI'
    ? 'go run docs.tealisle.com/create@latest my-app --template=bbs'
    : 'git clone https://github.com/dawnim/laravel-simple.git my-app &&\ncd my-app && go run . admin:install')
  const origin = ref('')
  onMounted(() => { origin.value = location.origin })
  const guide = computed(() => origin.value + withBase(en.value ? '/en/install.md' : '/install.md'))
  const prompt = computed(() => en.value
    ? ['Follow ', guide.value, ' to install TealIsle Admin and Community in a new my-app directory. Check both pages and report their local URLs.']
    : ['请按照 ', guide.value, ' 在新目录 my-app 中安装青屿Admin 和青屿社区。确认后台和社区首页可以访问，并返回本地地址。'])
  const copied = ref<boolean>()
  const copyLabel = computed(() => {
    if (copied.value === true) return en.value ? 'Copied' : '已复制'
    if (copied.value === false) return en.value ? 'Select to copy' : '请手动复制'
    return en.value ? 'Copy' : '复制'
  })
  let timer: ReturnType<typeof setTimeout>

  async function copy() {
    try {
      await navigator.clipboard.writeText(active.value === 'Agent' ? prompt.value.join('') : command.value)
      copied.value = true
    } catch {
      copied.value = false
    }
    clearTimeout(timer)
    timer = setTimeout(() => { copied.value = undefined }, 1800)
  }
</script>

<template>
  <section class="install vp-raw" :aria-label="en ? 'Install TealIsle' : '安装青屿'">
    <div class="tools">
      <button
        v-for="tab in tabs"
        :key="tab.name"
        :aria-pressed="active === tab.name"
        @click="active = tab.name; copied = undefined"
      >
        <component :is="tab.icon" :size="16" />{{ tab.name }}
      </button>
      <button class="copy" :aria-label="copyLabel" aria-live="polite" @click="copy">
        <component :is="copied ? Check : Copy" :size="16" />
        {{ copyLabel }}
      </button>
    </div>
    <div v-if="active === 'Agent'" class="prompt">
      {{ prompt[0] }}<a :href="guide">{{ guide }}</a>{{ prompt[2] }}
    </div>
    <div v-else class="command">{{ command }}</div>
  </section>
</template>

<style scoped>
  .install {
    max-width: 600px;
    margin: 0 auto 18px;
    padding: 10px;
    border-radius: 14px;
    background: var(--vp-c-bg-soft);
    font-size: 13px;
    color: var(--vp-c-text-2);
  }
  .tools, button {
    display: flex;
    align-items: center;
    gap: 6px;
  }
  button {
    padding: 4px 10px;
    border-radius: 8px;
    font-weight: 550;
    line-height: 24px;
    white-space: nowrap;
  }
  button:hover, a {
    color: var(--vp-c-brand-1);
  }
  button[aria-pressed="true"] {
    background: var(--vp-c-bg);
    color: var(--vp-c-brand-1);
    box-shadow: 0 1px 3px rgb(0 0 0 / 8%);
  }
  .copy {
    margin-left: auto;
    color: var(--vp-c-brand-1);
  }
  .command, .prompt {
    display: block;
    padding: 10px 10px 4px;
    color: var(--vp-c-text-1);
    font-size: 14px;
    line-height: 23px;
    overflow-wrap: anywhere;
    word-break: break-word;
    white-space: pre-wrap;
    user-select: all;
  }
  .command {
    font-size: 13px;
    font-family: var(--vp-font-family-mono);
  }
  @media (max-width: 460px) {
    .install { padding: 8px; }
    .tools { gap: 2px; }
    .tools button:not(.copy) { gap: 4px; }
    button { padding: 4px 6px; }
    .copy { font-size: 0; gap: 0; padding: 8px; }
    .command, .prompt { padding: 8px 6px 4px; }
  }
  @media (max-width: 370px) {
    .tools button:not(.copy) svg { display: none; }
  }
</style>
