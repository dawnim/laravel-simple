import type {
  Attachment,
  Announcement,
  Bills,
  Board,
  ChatAttachment,
  Conversation,
  History,
  Message,
  Notice,
  Page,
  Profile,
  Reply,
  SiteFooter,
  Topic,
  Unread
} from '../types'

type Request = <T>(path: string, method?: string, data?: unknown) => Promise<T>

export function attachmentPath(base: string, id: string | number) {
  return '/api/bbs' + base + '/attachments/' + id
}

export function community(request: Request) {
  return {
    login: (data: object, register = false) =>
      request<{ token: string }>(register ? '/api/register' : '/api/login', 'POST', data),
    logout: () => request<void>('/api/logout', 'POST'),
    updateProfile: (name: string, avatar: string, id: number) =>
      request<Profile>('/me', 'PATCH', { name, ...(id ? { avatar_id: id } : { avatar }) }),
    importImage(value: string, site: string) {
      const url = value.trim()
      const path = url.startsWith(site) ? url.slice(site.length) : url
      return /^\/media\/[A-Z2-7]{26}\.[a-z0-9]{1,16}$/.test(path)
        ? request<Attachment>('/api/attachments/resolve', 'POST', { path })
        : request<Attachment>('/api/attachments/remote', 'POST', { url })
    },
    bills: (page: number, account: 'score' | 'balance') =>
      request<Bills>((account === 'score' ? '/me/score-bills' : '/me/bills') + '?page=' + page),
    profile: () => request<Profile>('/api/profile'),
    user: (id: string) => request<Profile>('/users/' + encodeURIComponent(id)),
    unread: () =>
      request<Unread & Pick<Profile, 'muted_until' | 'moderator' | 'balance' | 'score'>>('/unread'),
    footer: () => request<SiteFooter>('/footer'),
    boards: async () => (await request<{ items: Board[] }>('/boards')).items,
    topics: (query = '', favorites = false) =>
      request<Page<Topic>>((favorites ? '/me/favorites' : '/topics') + (query && '?' + query)),
    topic: (id: number, preview = false) =>
      request<Topic>('/topics/' + id + (preview ? '?preview=1' : '')),
    publish: (data: object, id?: number) =>
      request<Topic>(id ? '/topics/' + id : '/topics', id ? 'PATCH' : 'POST', data),
    removeTopic: (id: number) => request<void>('/topics/' + id, 'DELETE'),
    async react(topic: Topic, action: 'like' | 'favorite') {
      const on = action === 'like' ? topic.liked : topic.favorited
      Object.assign(
        topic,
        await request('/topics/' + topic.id + '/' + action, on ? 'DELETE' : 'PUT')
      )
    },
    replies: (id: number, query = '') =>
      request<Page<Reply>>('/topics/' + id + '/replies' + (query && '?' + query)),
    reply: (topicId: number, data: object, id?: number) =>
      request<Reply>(
        id ? '/replies/' + id : '/topics/' + topicId + '/replies',
        id ? 'PATCH' : 'POST',
        data
      ),
    removeReply: (id: number) => request<void>('/replies/' + id, 'DELETE'),
    announcements: (page = 1) => request<Page<Announcement>>('/announcements?page=' + page),
    online: (page: number) => request<Page<Profile>>('/lobby/online?page=' + page),
    lobbyMute: (key: 'lobby_mute' | 'lobby_mention_mute', mute: boolean) =>
      request<Profile>('/me', 'PATCH', { [key]: Number(mute) }),
    notices: (page: number, reason = '') =>
      request<Page<Notice> & { through_id: number }>(
        '/notifications?page=' + page + '&reason=' + reason
      ),
    readNotices: (through_id: number) =>
      request<void>('/notifications/read', 'PUT', { through_id }),
    conversations: async () =>
      (await request<{ items: Conversation[] }>('/conversations')).items || [],
    recall: (id: number) => request<void>('/messages/' + id, 'DELETE'),
    async played(message: number, file: ChatAttachment) {
      if (file.played) return
      file.played = true
      try {
        await request<void>(`/messages/${message}/attachments/${file.id}/played`, 'PUT')
      } catch {
        file.played = false
      }
    },
    async reactMessage(message: Message, emoji: string) {
      const remove = message.reactions?.some((item) => item.mine && item.emoji === emoji)
      const path = '/messages/' + message.id + '/reaction'
      const result = await request<Pick<Message, 'reactions'>>(
        path,
        remove ? 'DELETE' : 'PUT',
        remove ? undefined : { emoji }
      )
      message.reactions = result.reactions
    },
    editMessage: (id: number, content: string) =>
      request<void>('/lobby/messages/' + id, 'PATCH', { content }),
    deleteMessage: (id: number) => request<void>('/lobby/messages/' + id, 'DELETE'),
    block: (id: string, blocked: boolean) =>
      request<void>('/conversations/' + id + '/block', blocked ? 'PUT' : 'DELETE'),
    messages: (id: string, query = '') =>
      request<History>('/conversations/' + id + '/messages' + query),
    send: (id: string, data: object) =>
      request<Message>(id ? '/conversations/' + id + '/messages' : '/conversations', 'POST', data),
    read: (id: string, last_read_id: number) =>
      request<void>('/conversations/' + id + '/read', 'PUT', { last_read_id })
  }
}
