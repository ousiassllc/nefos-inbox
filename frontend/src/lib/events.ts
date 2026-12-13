// Go → フロントのイベント（バインディング仕様 §8）の購読ラッパー。
import { Events } from '@wailsio/runtime'

export const EVENTS = {
  SYNC_UPDATED: 'sync:updated',
  ACCOUNT_STATUS: 'account:status',
  BEFORE_QUIT: 'app:before-quit',
  NOTIFY_OPEN_THREAD: 'notify:open-thread',
  UPDATE_AVAILABLE: 'update:available',
  UPDATE_STATUS: 'update:status',
  LICENSE_STATUS: 'license:status',
  LOCAL_AI_STATUS: 'localai:status',
} as const

export type AccountStatus = 'active' | 'syncing' | 'needs_reauth' | 'error'

export interface SyncUpdatedPayload {
  accountId: string
  changedThreadIds: string[]
}

export interface AccountStatusPayload {
  accountId: string
  status: AccountStatus
  message?: string
}

export interface NotifyOpenThreadPayload {
  accountId: string
  threadId: string
}

/** 新しい版のお知らせ（L-04）。「あとで」にした版は届かない。 */
export interface UpdateAvailablePayload {
  version: string
  currentVersion: string
  /** リリースノート（Markdown のテキスト）。 */
  notes: string
  /** 更新ファイルの大きさ（バイト）。 */
  size: number
}

/** 自動アップデートの進み（Windows・macOS 版）。ready は、ダウンロードと検証が済んで入れ替え待ちの状態。 */
export interface UpdateStatusPayload {
  stage: 'none' | 'downloading' | 'ready' | 'failed'
  version?: string
  message?: string
}

/**
 * イベントを購読し、解除関数を返す。ハンドラには `WailsEvent.data`（ペイロード）を渡す。
 */
export function onEvent<T>(name: string, handler: (data: T) => void): () => void {
  return Events.On(name, (ev) => handler(ev.data as T))
}
