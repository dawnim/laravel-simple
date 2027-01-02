import type { Attachment } from '@dawnim/laravel-admin/media'
export type { Attachment }

interface FooterLink {
  label: string
  url: string
}

export interface SiteFooter {
  copyright: string
  links?: FooterLink[]
  records?: FooterLink[]
}

export interface Profile {
  unique_id: string
  login_region?: string
  name: string
  username: string
  avatar: string
  moderator?: number
  balance?: number
  score?: number
  email?: string
  lobby_mute?: number
  lobby_mention_mute?: number
  muted_until?: number | null
}
// 仅取编号末六位给头像配色，用户标识始终保留完整字符串。
export const avatarSeed = (user: Profile) => parseInt(user.unique_id.slice(-6), 10)

export interface Notice {
  id: number
  actor: Profile
  reasons: string[]
  source_type: string
  source_id: number
  topic_id: number
  excerpt: string
  read_at?: number
  created_at: number
}
export interface Announcement {
  id: number
  title: string
  content: string
  starts_at?: number
  created_at: number
}
export interface Board {
  id: number
  name: string
  description: string
  icon: string
}
export interface Page<T> {
  items: T[]
  total: number
  per_page: number
  page: number
}
export const billReasons = {
  topic: '发布长帖',
  moment: '发布动态',
  reply: '回复主题',
  adjust: '管理员调整'
}
export interface Bill {
  id: number
  kind: keyof typeof billReasons
  before: number
  value: number
  after: number
  created_at: number
}
export type Bills = Page<Bill> & { balance: number; score: number }
export interface Quote {
  id: number
  name: string
  content: string
}
export interface Topic {
  id: number
  board_id: number
  board_name: string
  board_icon: string
  region?: string
  place?: string
  title?: string
  page_title?: string
  text: string
  content?: string
  author: Profile
  image_ids: number[]
  gallery_ids?: Record<number, number>
  mentions: Record<string, Profile>
  created_at: number
  pinned_at?: number
  locked_at?: number
  view_count: number
  reply_count: number
  like_count: number
  favorite_count: number
  liked: boolean
  favorited: boolean
}
export interface Reply {
  id: number
  inline_ids?: number[]
  topic_id: number
  topic_title: string
  content: string
  image_ids: number[]
  author: Profile
  created_at: number
  deleted_at?: number
  quote?: Quote
  reply_to_id?: number
  is_quote: boolean
  mentions: Record<string, Profile>
}
export type ChatAttachment = Attachment & { played: boolean }
export interface Message {
  id: number
  conversation_id: string
  sender: Profile
  request_id: string
  content: string
  attachments: ChatAttachment[]
  reactions: { emoji: string; count: number; mine: boolean }[]
  reply_to_id?: number
  is_quote: boolean
  quote?: Quote
  created_at: number
  hidden_at?: number
  recalled_at?: number
}
export interface Conversation {
  id: string
  peer?: Profile
  last_message?: Message
  unread_count: number
  last_read_id: number
  peer_last_read_id: number
  first_unread_id: number
  blocked: boolean
}
export type Layout = 'auto' | 'compact' | 'square'

export interface History {
  items: Message[]
  has_more_before: boolean
  has_more_after: boolean
  mentions?: Record<string, Profile>
}
export interface Unread {
  notifications: number
  messages: number
  lobby_enabled: boolean
}
