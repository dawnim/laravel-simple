import type { Message } from '../types'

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
