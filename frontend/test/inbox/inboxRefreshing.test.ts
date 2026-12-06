import { afterAll, beforeEach, describe, expect, test } from 'bun:test'
import {
  appError,
  callsOf,
  deferred,
  failures,
  gates,
  handlers,
  installMocks,
  page,
  ref,
  resetKit,
  responses,
  restoreMocks,
  thread,
  until,
} from '../inboxKit'

installMocks()
afterAll(restoreMocks)

const { useInboxStore } = await import('../../src/stores/inbox')

beforeEach(resetKit)

// #540: 一覧が出ている状態の再取得（検索・タブなど）と手動更新で、待ち表示（listBusy）が立つ。バックグラウンド同期と受信箱以外の後始末は静かなまま。
describe('一覧がある状態の再取得で listBusy が立つ（#540）', () => {
  test('行があるまま検索すると、結果が返るまで listBusy が true で、結果が出たら戻る', async () => {
    const s = useInboxStore()
    await s.load()
    expect(s.items.length).toBeGreaterThan(0)
    const gate = deferred()
    gates.Search = gate.p
    const p = s.runSearch('見積')
    await until(() => callsOf('Search').length === 1)
    expect(s.listBusy).toBe(true)
    gate.resolve()
    await p
    expect(s.listBusy).toBe(false)
  })

  test('タブ切替・未読のみ・検索解除も同じ', async () => {
    const s = useInboxStore()
    await s.load()
    for (const act of [
      () => s.setTab('primary'),
      () => s.setFilter({ accountIds: [], unreadOnly: true }),
    ]) {
      const gate = deferred()
      gates.ListInbox = gate.p
      const before = callsOf('ListInbox').length
      const p = act()
      await until(() => callsOf('ListInbox').length === before + 1)
      expect(s.listBusy).toBe(true)
      gate.resolve()
      await p
      expect(s.listBusy).toBe(false)
    }
    responses.Search = page([thread('a1', 's1', 100)])
    await s.runSearch('見積')
    const gate = deferred()
    gates.ListInbox = gate.p
    const before = callsOf('ListInbox').length
    const p = s.clearSearch()
    await until(() => callsOf('ListInbox').length === before + 1)
    expect(s.listBusy).toBe(true)
    gate.resolve()
    await p
    expect(s.listBusy).toBe(false)
  })

  test('見る場所を切り替えるあいだも listBusy が立つ', async () => {
    const s = useInboxStore()
    await s.load()
    const gate = deferred()
    gates.Search = gate.p
    const p = s.setView('sent')
    await until(() => callsOf('Search').length === 1)
    expect(s.listBusy).toBe(true)
    gate.resolve()
    await p
    expect(s.listBusy).toBe(false)
  })
})

describe('バックグラウンド同期と受信箱以外の後始末は静か（#540）', () => {
  test('同期の更新（reloadHead）の再取得では listBusy も loading も立たず、一覧は残る', async () => {
    const s = useInboxStore()
    await s.start()
    const before = callsOf('ListInbox').length
    const gate = deferred()
    gates.ListInbox = gate.p
    handlers.get('sync:updated')?.({ accountId: 'a1', changedThreadIds: [] })
    await until(() => callsOf('ListInbox').length === before + 1)
    expect(s.listBusy).toBe(false)
    expect(s.loading).toBe(false)
    expect(s.items.length).toBeGreaterThan(0)
    gate.resolve()
    s.stop()
  })

  test('受信箱以外（迷惑メール）での操作のあとの再取得は一覧を隠さない', async () => {
    responses.Search = page([thread('a1', 'sp1', 100), thread('a1', 'sp2', 90)])
    const s = useInboxStore()
    await s.setView('spam')
    expect(s.items).toHaveLength(2)
    const gate = deferred()
    gates.Search = gate.p
    const n = callsOf('Search').length
    const done = s.markRead([ref('a1', 'sp1')], true)
    await until(() => callsOf('Search').length === n + 1)
    expect(s.loading).toBe(true)
    expect(s.listBusy).toBe(false)
    expect(s.items.length).toBeGreaterThan(0)
    gate.resolve()
    await done
    await until(() => !s.loading)
  })

  test('静かな再取得のあとの通常の再取得は、また待ち表示を出す', async () => {
    responses.Search = page([thread('a1', 'sp1', 100)])
    const s = useInboxStore()
    await s.setView('spam')
    const gate = deferred()
    gates.Search = gate.p
    const n = callsOf('Search').length
    const p = s.load()
    await until(() => callsOf('Search').length === n + 1)
    expect(s.listBusy).toBe(true)
    gate.resolve()
    await p
  })
})

describe('手動更新は一覧の再取得が終わるまで refreshing が続く（#540）', () => {
  test('同期が終わっても、ListInbox が返るまで refreshing は true', async () => {
    const s = useInboxStore()
    await s.load()
    const before = callsOf('ListInbox').length
    const gate = deferred()
    gates.ListInbox = gate.p
    const p = s.refresh()
    await until(() => callsOf('ListInbox').length === before + 1)
    expect(s.refreshing).toBe(true)
    expect(s.listBusy).toBe(true)
    gate.resolve()
    await p
    expect(s.refreshing).toBe(false)
    expect(s.listBusy).toBe(false)
  })

  test('再取得が失敗しても refreshing は戻る', async () => {
    const s = useInboxStore()
    await s.load()
    failures.ListInbox = appError('INTERNAL')
    await s.refresh()
    expect(s.refreshing).toBe(false)
  })
})
