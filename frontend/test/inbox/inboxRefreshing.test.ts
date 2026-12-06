import { afterAll, beforeEach, describe, expect, test } from 'bun:test'
import {
  appError,
  callsOf,
  deferred,
  failures,
  gates,
  installMocks,
  resetKit,
  restoreMocks,
  until,
} from '../inboxKit'

installMocks()
afterAll(restoreMocks)

const { useInboxStore } = await import('../../src/stores/inbox')

beforeEach(resetKit)

// #540: 一覧が出ている状態の再取得（検索・タブなど）と手動更新で、待ち表示の元になる状態が立つ。
describe('一覧がある状態の再取得で loading が立つ（#540）', () => {
  test('行があるまま検索すると、結果が返るまで loading が true で、行は残る', async () => {
    const s = useInboxStore()
    await s.load()
    expect(s.items.length).toBeGreaterThan(0)
    const gate = deferred()
    gates.Search = gate.p
    const p = s.runSearch('見積')
    await until(() => callsOf('Search').length === 1)
    expect(s.loading).toBe(true)
    expect(s.items.length).toBeGreaterThan(0)
    gate.resolve()
    await p
    expect(s.loading).toBe(false)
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
    gate.resolve()
    await p
    expect(s.refreshing).toBe(false)
  })

  test('再取得が失敗しても refreshing は戻る', async () => {
    const s = useInboxStore()
    await s.load()
    failures.ListInbox = appError('INTERNAL')
    await s.refresh()
    expect(s.refreshing).toBe(false)
  })
})
