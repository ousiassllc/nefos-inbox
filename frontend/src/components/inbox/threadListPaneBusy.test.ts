import { describe, expect, test } from 'bun:test'
import { mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import type { ThreadSummary } from '../../../bindings/github.com/ousiassllc/nefos-inbox/internal/app/dto'
import { useInboxStore } from '../../stores/inbox'
import Spinner from '../ui/Spinner.vue'
import ThreadListPane from './ThreadListPane.vue'

const item = {
  accountId: 'a1',
  threadId: 't1',
  subject: '件名',
  snippet: '',
  lastMessageAt: 0,
  lastFrom: { name: '田中', email: 't@example.org' },
  messageCount: 1,
  isUnread: false,
  hasAttachment: false,
  inInbox: true,
  labels: [],
} as unknown as ThreadSummary

function setup() {
  const pinia = createPinia()
  setActivePinia(pinia)
  const inbox = useInboxStore()
  inbox.load = async () => {}
  inbox.items = [item]
  const w = mount(ThreadListPane, { global: { plugins: [pinia] } })
  return { inbox, w }
}

// #540: 再取得中の待ち表示は、一覧の真ん中の Spinner だけ。ツールバー・失敗の案内と重ねて出さない。
describe('一覧ペインの待ち表示は 1 つだけ（#540）', () => {
  test('検索・タブ切替などの再取得中は、古い行を隠して中央の Spinner だけ', async () => {
    const { inbox, w } = setup()
    expect(w.findAllComponents(Spinner)).toHaveLength(0)
    expect(w.find('[role="listbox"]').exists()).toBe(true)
    inbox.loading = true
    await w.vm.$nextTick()
    expect(w.findAllComponents(Spinner)).toHaveLength(1)
    expect(w.find('.list .state').findComponent(Spinner).exists()).toBe(true)
    expect(w.find('[role="listbox"]').exists()).toBe(false)
    w.unmount()
  })

  test('手動更新中は、ツールバーに Spinner を出さず、中央の Spinner だけ。ボタンは押せない', async () => {
    const { inbox, w } = setup()
    inbox.refreshing = true
    await w.vm.$nextTick()
    expect(w.findAllComponents(Spinner)).toHaveLength(1)
    expect(w.find('.list .state').findComponent(Spinner).exists()).toBe(true)
    const btn = w.get('button[aria-label="更新"]')
    expect(btn.attributes('disabled')).toBeDefined()
    expect(btn.find('[role="status"]').exists()).toBe(false)
    // 同期が終わって再取得（loading）に移っても 1 つのまま
    inbox.loading = true
    await w.vm.$nextTick()
    expect(w.findAllComponents(Spinner)).toHaveLength(1)
    w.unmount()
  })

  test('一部のアカウントの失敗の案内があっても、再取得中の Spinner は 1 つ（再試行ボタンは押せないだけ）', async () => {
    const { inbox, w } = setup()
    inbox.failures = [{ accountId: 'a1', code: 'RATE_LIMITED', message: '利用制限' }]
    inbox.loading = true
    await w.vm.$nextTick()
    const retry = w.get('[data-testid="inbox-failure-retry"]')
    expect(retry.attributes('disabled')).toBeDefined()
    expect(w.findAllComponents(Spinner)).toHaveLength(1)
    w.unmount()
  })
})
