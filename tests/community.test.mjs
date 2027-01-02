import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import test from 'node:test'
import { runInNewContext } from 'node:vm'
import { attachmentPath, community } from '../resources/js/api/community.ts'
import { emojiOnly, excerpt, mergeMessages, voiceDuration } from '../resources/js/api/messages.ts'
import { createActivity } from '../resources/js/api/activity.ts'
import { createSubmission } from '../resources/js/api/submission.ts'
import { useList } from '../resources/js/composables/list.ts'
import { avatarSeed } from '../resources/js/types.ts'

test('社区附件共用资源路径，用户编号保留原始字符串', () => {
  for (const base of [
    '/users/98765012345678901',
    '/topics/2',
    '/replies/3',
    '/announcements/4',
    '/messages/5'
  ]) {
    assert.equal(attachmentPath(base, 76), '/api/bbs' + base + '/attachments/76')
  }
})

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

test('公开用户编号不丢精度，私聊只使用返回的会话编号', async () => {
  const unique_id = '98237219198632157'
  const calls = []
  const bbs = community(async (path, method, data) => {
    calls.push([path, method, data])
    return method === 'POST' ? { conversation_id: 'dm:27' } : { unique_id }
  })
  const peer = await bbs.user(unique_id)
  assert.equal(avatarSeed(peer), 632157)
  const msg = await bbs.send('', { user_id: peer.unique_id })
  await bbs.messages(msg.conversation_id)
  assert.deepEqual(calls, [
    ['/users/' + unique_id, undefined, undefined],
    ['/conversations', 'POST', { user_id: unique_id }],
    ['/conversations/dm:27/messages', undefined, undefined]
  ])
})

test('语音消息在会话列表展示类型，隐藏或撤回后不再展示', () => {
  const t = (key) => key
  const msg = { attachments: [{ mime: 'audio/mp4' }] }
  assert.equal(excerpt(t, msg), '[语音]')
  assert.equal(excerpt(t, { ...msg, recalled_at: 1 }), '消息已不可见')
  assert.equal(excerpt(t, { ...msg, hidden_at: 1 }), '消息已不可见')
})

test('录音显示秒数，旧音频等播放后读取，不将时间戳当作时长', () => {
  for (const seconds of [1, 6, 59, 60])
    assert.equal(voiceDuration(`voice-1800000000000-${seconds}.m4a`), seconds)
  for (const name of ['voice-1800000000000.m4a', 'voice-1800000000000-61.m4a', 'other.mp3'])
    assert.equal(voiceDuration(name), 0)
})

test('语音按附件确认已听，重复播放不重复上报，失败保留未听点', async () => {
  const calls = []
  const bbs = community(async (path, method) => {
    calls.push([path, method])
    if (calls.length === 1) throw new Error('offline')
  })
  const voice = { id: 31, played: false }
  await bbs.played(72, voice)
  assert.equal(voice.played, false)
  await Promise.all([bbs.played(72, voice), bbs.played(72, voice)])
  await bbs.played(72, voice)
  assert.equal(voice.played, true)
  assert.deepEqual(calls, Array(2).fill(['/messages/72/attachments/31/played', 'PUT']))
})

test('消息回应按我的选择新增、替换和取消，人数以服务端为准', async () => {
  const calls = []
  const bbs = community(async (path, method, data) => {
    calls.push([path, method, data])
    return { reactions: data ? [{ emoji: data.emoji, count: 3, mine: true }] : [] }
  })
  const msg = { id: 7, reactions: [{ emoji: '👍', count: 2, mine: false }] }
  await bbs.reactMessage(msg, '👍')
  assert.deepEqual(msg.reactions, [{ emoji: '👍', count: 3, mine: true }])
  await bbs.reactMessage(msg, '❤️')
  await bbs.reactMessage(msg, '❤️')
  assert.deepEqual(msg.reactions, [])
  assert.deepEqual(calls, [
    ['/messages/7/reaction', 'PUT', { emoji: '👍' }],
    ['/messages/7/reaction', 'PUT', { emoji: '❤️' }],
    ['/messages/7/reaction', 'DELETE', undefined]
  ])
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

test('设备上报按会话、站点跨日和前台间隔去重，错误按类别限频', async (t) => {
  const token = { value: '' }
  const sent = []
  const report = createActivity(token, async (session, error) => {
    sent.push([session, error])
    return sent.length <= 2 ? 60 : 86400
  })
  let now = new Date(2026, 11, 31, 12, 0).getTime()
  t.mock.method(Date, 'now', () => now)
  await Promise.all([report(), report()])
  await report()
  token.value = 'signed-in'
  await report()
  now += 60_000
  await report()
  now += 899_999
  await report()
  now++
  await report()
  await Promise.all([report('location_timeout'), report('location_timeout'), report('js_error')])
  assert.deepEqual(sent, [
    ['', undefined],
    ['signed-in', undefined],
    ['signed-in', undefined],
    ['signed-in', undefined],
    ['signed-in', 'location_timeout'],
    ['signed-in', 'js_error']
  ])
})

test('持续停在前台，按站点剩余秒数跨日补记，失败时按键不会连续重试', async (t) => {
  let now = new Date(2026, 11, 31, 23, 59).getTime()
  t.mock.method(Date, 'now', () => now)
  const sent = []
  const report = createActivity({ value: '' }, async (_, error, version) => {
    sent.push([error, version])
    if (sent.length === 2) throw new Error('offline')
    return 120
  })
  await report('update_rollback', '1.2.0')
  now += 60_000 // 本地已经跨日，站点还没跨日。
  await report()
  await report.interact()
  assert.deepEqual(sent, [['update_rollback', '1.2.0']])
  now += 60_000
  await report.interact()
  await report.interact()
  assert.equal(sent.length, 2)
  now += 60_000
  await report.interact()
  await report()
  assert.equal(sent.length, 3)
})

test('统计网络失败或返回非成功状态不清登录，恢复后可重试', async () => {
  const token = { value: 'current' }
  let attempts = 0
  const report = createActivity(token, async () => {
    if (++attempts === 1) throw new Error('offline')
    if (attempts === 3) return 3600
  })
  for (let i = 0; i < 4; i++) await report()
  assert.equal(token.value, 'current')
  assert.equal(attempts, 3)
})
