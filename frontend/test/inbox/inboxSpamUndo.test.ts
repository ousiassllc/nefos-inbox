import { afterAll, beforeEach, describe, expect, test } from 'bun:test'
import { createPinia, setActivePinia } from 'pinia'
import type { ThreadSummary } from '../../bindings/github.com/ousiassllc/nefos-inbox/internal/app/dto'
import {
  appError,
  callsOf,
  ctl,
  installMocks,
  REF,
  resetState,
  restoreMocks,
  until,
} from '../../src/components/thread/threadTestKit'

installMocks()
afterAll(restoreMocks)

const { useInboxStore } = await import('../../src/stores/inbox')
const { useUiStore } = await import('../../src/stores/ui')

function summary(threadId: string, extra: Partial<ThreadSummary> = {}): ThreadSummary {
  return {
    accountId: 'a1',
    threadId,
    subject: `件名 ${threadId}`,
    snippet: '',
    lastMessageAt: threadId === 't1' ? 20 : 10,
    lastFrom: { email: 'x@example.com' },
    messageCount: 1,
    isUnread: true,
    hasAttachment: false,
    inInbox: true,
    labels: null,
    ...extra,
  }
}

const T1 = summary('t1')
const T2 = summary('t2')

beforeEach(() => {
  setActivePinia(createPinia())
  resetState()
  ctl.responses.Archive = []
  ctl.responses.Trash = []
  ctl.responses.Unarchive = [T1]
  ctl.responses.Untrash = [T1]
  // サーバーの状態: 取り消されていないアーカイブ・ゴミ箱の分だけ t1 が受信箱から外れている
  ctl.responses.ListInbox = () => {
    const removed =
      callsOf('Archive').length +
      callsOf('Trash').length -
      callsOf('Unarchive').length -
      callsOf('Untrash').length
    return { items: removed > 0 ? [T2] : [T1, T2], failures: [] }
  }
})

async function loaded() {
  const inbox = useInboxStore()
  await inbox.load()
  return inbox
}

describe('迷惑メールの報告・戻す（スナックバーの「元に戻す」。#479）', () => {
  test('迷惑メールとして報告すると一覧から外れ、「元に戻す」で受信箱にあったスレッドは INBOX へ戻す', async () => {
    ctl.responses.ReportSpam = []
    ctl.responses.NotSpam = [T1]
    const inbox = await loaded()
    const ui = useUiStore()
    expect(await inbox.reportSpam([REF])).toBe(true)
    expect(callsOf('ReportSpam')[0].args).toEqual([[REF]])
    expect(inbox.items.map((t) => t.threadId)).toEqual(['t2'])
    expect(ui.toast?.message).toBe('迷惑メールとして報告しました。')
    expect(ui.toast?.action?.label).toBe('元に戻す')

    ctl.responses.ListInbox = () => ({ items: [T1, T2], failures: [] })
    ui.toast?.action?.run()
    await until(() => callsOf('NotSpam').length === 1)
    expect(callsOf('NotSpam')[0].args).toEqual([[REF], true])
    await until(() => inbox.items.length === 2)
  })

  test('受信箱にないスレッド（検索結果）の報告を取り消すときは INBOX を付けない', async () => {
    const archived = summary('t1', { inInbox: false })
    ctl.responses.Search = { items: [archived], failures: [] }
    ctl.responses.ReportSpam = []
    ctl.responses.NotSpam = [archived]
    const inbox = useInboxStore()
    await inbox.runSearch('is:archived')
    const ui = useUiStore()
    expect(await inbox.reportSpam([REF])).toBe(true)
    ui.toast?.action?.run()
    await until(() => callsOf('NotSpam').length === 1)
    expect(callsOf('NotSpam')[0].args).toEqual([[REF], false])
  })

  test('迷惑メールではない: 受信箱へ戻し（INBOX を付ける）、「元に戻す」で迷惑メールとして報告し直す', async () => {
    const spam = summary('t1', { inInbox: false })
    ctl.responses.Search = { items: [spam], failures: [] }
    ctl.responses.NotSpam = [{ ...spam, inInbox: true }]
    ctl.responses.ReportSpam = [spam]
    const inbox = useInboxStore()
    await inbox.setView('spam')
    const ui = useUiStore()
    expect(inbox.items.map((t) => t.threadId)).toEqual(['t1'])
    expect(await inbox.notSpam([REF])).toBe(true)
    expect(callsOf('NotSpam')[0].args).toEqual([[REF], true])
    expect(inbox.items).toEqual([])
    expect(ui.toast?.message).toBe('受信箱に戻しました。')

    ui.toast?.action?.run()
    await until(() => callsOf('ReportSpam').length === 1)
    expect(callsOf('ReportSpam')[0].args).toEqual([[REF]])
    await until(() => inbox.items.length === 1)
    expect(inbox.items[0].threadId).toBe('t1')
  })

  test('迷惑メールの一覧からゴミ箱へ移した行の「元に戻す」は、ゴミ箱から戻したあと SPAM も付け直す', async () => {
    const spam = summary('t1', { inInbox: false })
    ctl.responses.Search = { items: [spam], failures: [] }
    ctl.responses.Untrash = [spam]
    ctl.responses.ReportSpam = [spam]
    const inbox = useInboxStore()
    await inbox.setView('spam')
    const ui = useUiStore()
    expect(await inbox.trash([REF])).toBe(true)
    expect(inbox.items).toEqual([])

    ui.toast?.action?.run()
    await until(() => callsOf('ReportSpam').length === 1)
    expect(callsOf('Untrash')[0].args).toEqual([[REF], false])
    expect(callsOf('ReportSpam')[0].args).toEqual([[REF]])
    await until(() => inbox.items.length === 1)
    expect(inbox.items[0].threadId).toBe('t1')
  })

  test('迷惑メール以外の場所でゴミ箱へ移した行の取り消しは、SPAM を付けない', async () => {
    const sent = summary('s1', { inInbox: false })
    ctl.responses.Search = { items: [sent], failures: [] }
    ctl.responses.Untrash = [sent]
    const inbox = useInboxStore()
    await inbox.setView('sent')
    const ui = useUiStore()
    await inbox.trash([{ accountId: 'a1', threadId: 's1' }])
    ui.toast?.action?.run()
    await until(() => callsOf('Untrash').length === 1)
    expect(callsOf('ReportSpam')).toHaveLength(0)
  })

  test('迷惑メールの操作が失敗したら一覧を元に戻し、エラーアラートで知らせる', async () => {
    const spam = summary('t1', { inInbox: false })
    ctl.responses.Search = { items: [spam], failures: [] }
    ctl.failures.NotSpam = appError('RATE_LIMITED', '混み合っています')
    const inbox = useInboxStore()
    await inbox.setView('spam')
    const ui = useUiStore()
    expect(await inbox.notSpam([REF])).toBe(false)
    expect(inbox.items.map((t) => t.threadId)).toEqual(['t1'])
    expect(ui.toast).toBeUndefined()
    expect(ui.alerts[0].message).toBe(
      '受信箱への移動に失敗しました。元に戻しました。混み合っています',
    )
  })
})
