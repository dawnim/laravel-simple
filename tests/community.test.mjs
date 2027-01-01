import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import test from 'node:test'
import { runInNewContext } from 'node:vm'
import { community } from '../resources/js/api/community.ts'
import { emojiOnly, mergeMessages } from '../resources/js/api/messages.ts'
import { createSubmission } from '../resources/js/api/submission.ts'
import { useList } from '../resources/js/composables/list.ts'

test('点击推送只复用论坛窗口，只有文档和后台时新开帖子', async () => {
  const origin = 'https://example.com'
  const path = '/t/12?reply=34#reply-34'
  const events = {}
  const calls = []
  const pages = ['/docs/', '/admin/', '/messages/chat'].map((route) => ({
    url: origin + route,
    focused: true,
    postMessage: (message) => calls.push([route, message.type, message.path])
  }))
  const self = {
    location: new URL(origin),
    addEventListener: (type, handler) => (events[type] = handler),
    clients: { matchAll: async () => pages, openWindow: (url) => calls.push(url) }
  }
  runInNewContext(readFileSync(new URL('../public/sw.js', import.meta.url), 'utf8'), { self, URL })
  let done
  const event = { notification: { close() {}, data: path }, waitUntil: (task) => (done = task) }
  events.notificationclick(event)
  await done
  pages.pop()
  events.notificationclick(event)
  await done
  assert.deepEqual(calls, [['/messages/chat', 'bbs.open', path], origin + path])
})

test('连续切换通知筛选时，旧请求不会覆盖新结果或提前结束加载', async () => {
  const calls = []
  const list = useList(() => new Promise((resolve) => calls.push(resolve)))
  const first = list.load()
  const second = list.load()
  const last = list.load()
  calls[1]('回复')
  await second
  assert.equal(list.loading.value, true)
  assert.equal(list.data.value, undefined)
  calls[2]('引用')
  await last
  calls[0]('全部')
  await first
  assert.equal(list.loading.value, false)
  assert.equal(list.data.value, '引用')
})

test('纯表情允许换行、组合表情和旗帜，输入文字或数字后隐藏快捷发送', () => {
  for (const text of ['🌊', ' 👍🏽 ❤️\n👨‍👩‍👧‍👦', '🇨🇳 1️⃣']) assert.ok(emojiOnly(text))
  for (const text of ['', '  \n', '1', '谢谢😊', '🌊!']) assert.ok(!emojiOnly(text))
})

test('同一条消息重试复用请求号，修改内容或发送成功后重新生成', () => {
  const request = createSubmission()
  const data = { content: '潮汐', attachment_ids: [3] }
  const first = request(data)
  assert.equal(request({ ...data }), first)
  data.attachment_ids.push(7)
  const second = request(data)
  assert.notEqual(second, first)
  request.reset()
  assert.notEqual(request(data), second)
})

test('补拉历史记录与实时消息重叠时去重，保留最新的撤回状态', () => {
  const rows = [{ id: 2, content: '旧消息' }, { id: 3 }]
  const patch = [{ id: 1 }, { id: 2, recalled_at: 123 }]
  assert.deepEqual(mergeMessages(rows, patch), [...patch, rows[1]])
  assert.deepEqual(mergeMessages(patch, rows), [...patch, rows[1]])
})

test('撤回或隐藏原消息时，同一会话其他页里的引用也不再显示原文', () => {
  const reply = { id: 60, reply_to_id: 2, quote: { id: 2, name: '青屿', content: '原文' } }
  for (const state of [{ recalled_at: 123 }, { hidden_at: 123 }]) {
    const source = { id: 2, ...state }
    const [, row] = mergeMessages([reply], [source])
    assert.deepEqual(row.quote, { id: 2, name: '', content: '' })
    assert.deepEqual(mergeMessages([source], [reply])[1].quote, row.quote)
  }
  assert.equal(mergeMessages([], [reply])[0].quote.content, '原文')
})

test('广场消息修改后同步更新跨页引用，管理员操作与本人撤回使用独立路由', async () => {
  const reply = { id: 60, quote: { id: 2, name: '听海', content: '旧内容' } }
  const source = { id: 2, sender: { name: '听海' }, content: '🌊'.repeat(81) }
  const [, row] = mergeMessages([reply], [source])
  assert.equal(row.quote.content, '🌊'.repeat(80) + '...')
  const bbs = community(async (...args) => args)
  assert.deepEqual(await bbs.editMessage(2, '新内容'), [
    '/lobby/messages/2',
    'PATCH',
    { content: '新内容' }
  ])
  assert.deepEqual(await bbs.deleteMessage(2), ['/lobby/messages/2', 'DELETE'])
  assert.deepEqual(await bbs.recall(2), ['/messages/2', 'DELETE'])
})

test('从图库换头像只提交附件编号，预览地址不进入用户资料', async () => {
  const bbs = community(async (...args) => args)
  assert.deepEqual(await bbs.updateProfile('青屿', 'blob:preview', 12), [
    '/me',
    'PATCH',
    { name: '青屿', avatar_id: 12 }
  ])
})

test('阅读和编辑预览使用不同的计数路径，翻页仅查询回复', async () => {
  const bbs = community(async (path) => path)
  assert.equal(await bbs.topic(42), '/topics/42')
  assert.equal(await bbs.topic(42, true), '/topics/42?preview=1')
  assert.equal(await bbs.replies(42, 'page=2'), '/topics/42/replies?page=2')
})

test('收藏和取消收藏按服务端返回的状态切换', async () => {
  const topic = { id: 42, favorited: false }
  const methods = []
  const bbs = community(async (path, method) => {
    assert.equal(path, '/topics/42/favorite')
    methods.push(method)
    return { favorited: method === 'PUT' }
  })
  await bbs.react(topic, 'favorite')
  assert.equal(topic.favorited, true)
  await bbs.react(topic, 'favorite')
  assert.equal(topic.favorited, false)
  assert.deepEqual(methods, ['PUT', 'DELETE'])
})

test('列表在等待和断网期间保留原内容，恢复后再替换，权限失效时清空', async () => {
  let resolve, reject
  const list = useList(
    () =>
      new Promise((yes, no) => {
        resolve = yes
        reject = no
      })
  )
  for (const name of ['NotFoundError', 'NotAllowedError']) {
    let pending = list.load()
    resolve(['原消息'])
    await pending
    pending = list.load()
    assert.deepEqual(list.data.value, ['原消息'])
    reject(new TypeError('断网'))
    await assert.rejects(pending)
    assert.deepEqual(list.data.value, ['原消息'])
    pending = list.load()
    resolve(['新消息'])
    await pending
    assert.deepEqual(list.data.value, ['新消息'])
    pending = list.load()
    reject(new DOMException('不可见', name))
    await assert.rejects(pending)
    assert.equal(list.data.value, undefined)
  }
})
