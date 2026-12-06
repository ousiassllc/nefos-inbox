// 一覧の 1 ページ分の取得（検索・受信箱・ほかの場所で呼び先を出し分ける）。
import type { Ref } from 'vue'
import type { ThreadPage } from '../../bindings/github.com/ousiassllc/nefos-inbox/internal/app/dto'
import * as InboxService from '../../bindings/github.com/ousiassllc/nefos-inbox/internal/app/inboxservice'
import type { InboxTab } from '../lib/inboxTabs'
import * as views from '../lib/inboxViews'
import type { makeApi } from './apiCall'

const PAGE_SIZE = 50

/** 取得条件（ストアの状態そのもの。呼ぶ時点の値を読む） */
export interface PageQuery {
  mode: Ref<'inbox' | 'search'>
  searchQuery: Ref<string>
  view: Ref<views.InboxView>
  tab: Ref<InboxTab>
  filter: Ref<{ accountIds: string[]; unreadOnly: boolean }>
}

export async function fetchPageOf(
  api: ReturnType<typeof makeApi>,
  cursor: string | undefined,
  query: PageQuery,
): Promise<ThreadPage> {
  const { unreadOnly, accountIds } = query.filter.value
  const base = { accountIds: [...accountIds], limit: PAGE_SIZE, cursor }
  if (query.mode.value === 'search')
    return api(InboxService.Search({ q: query.searchQuery.value, ...base }))
  const other = await views.fetchViewPage(query.view.value, unreadOnly, (q, inSpam) =>
    api(InboxService.Search({ q, inSpam, ...base })),
  )
  if (other) return other
  return api(InboxService.ListInbox({ unreadOnly, tab: query.tab.value, ...base }))
}
