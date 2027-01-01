import type { Message } from '../types'

export const reactionChoices = ['👍', '❤️', '😂', '😮', '😢', '🙏', '🔥', '🎉']

// 不为显示时长下载整段录音，旧录音首次播放后从播放器读取。
export function voiceDuration(name: string) {
  return Number(/^voice-\d{13}-([1-9]|[1-5]\d|60)\.m4a$/.exec(name)?.[1] || 0)
}

export function excerpt(t: (key: string) => string, m?: Message) {
  if (!m) return t('来聊聊吧')
  if (m.recalled_at || m.hidden_at) return t('消息已不可见')
  if (m.content) return m.content
  const mime = m.attachments?.[0]?.mime
  if (mime?.startsWith('audio/')) return t('[语音]')
  return t(mime?.startsWith('image/') ? '[图片]' : '[文件]')
}

export function emojiOnly(text: string) {
  return /^(?:[\p{Extended_Pictographic}\p{Regional_Indicator}\p{Emoji_Modifier}\u200d\ufe0f\s]|[#*0-9]\ufe0f?\u20e3)+$/u.test(
    text.trim()
  )
}

export function mergeMessages(current: Message[], incoming: Message[]) {
  const rows = new Map(current.map((item) => [item.id, item]))
  const changed = new Set<number>()
  for (const item of incoming) {
    if (rows.get(item.id)?.recalled_at && !item.recalled_at) continue
    if (rows.get(item.id)?.content !== item.content) changed.add(item.id)
    rows.set(item.id, item)
  }
  // 更新原消息时，引用它的消息可能不在本次拉取的范围内。
  for (const item of rows.values()) {
    if (!item.quote) continue
    const source = rows.get(item.quote.id)
    if (source?.recalled_at || source?.hidden_at)
      rows.set(item.id, { ...item, quote: { id: source.id, name: '', content: '' } })
    else if (source && changed.has(source.id)) {
      const text = [...source.content]
      const content =
        text.length > 80 ? text.slice(0, 80).join('').trimEnd() + '...' : source.content
      rows.set(item.id, { ...item, quote: { id: source.id, name: source.sender.name, content } })
    }
  }
  return [...rows.values()].sort((a, b) => a.id - b.id)
}
