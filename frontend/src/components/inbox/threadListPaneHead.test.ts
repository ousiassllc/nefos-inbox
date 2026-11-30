import { afterEach, describe, expect, test } from 'bun:test'
import { mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { useInboxStore } from '../../stores/inbox'
import { useLayoutStore } from '../../stores/layout'
import { usePlatformStore } from '../../stores/platform'
import ThreadListPane from './ThreadListPane.vue'

const realMatchMedia = window.matchMedia
afterEach(() => {
  window.matchMedia = realMatchMedia
  // layout.start() が html に付けた属性。残すと、ほかのテスト（本文の srcdoc など）に漏れる
  document.documentElement.removeAttribute('data-touch-ui')
  delete document.documentElement.dataset.layout
})

/** スマホ（タッチ UI・狭い幅）の 1 画面ずつのレイアウトで一覧を開く。 */
function setupPhone() {
  const pinia = createPinia()
  setActivePinia(pinia)
  window.matchMedia = (() => ({
    matches: false,
    addEventListener() {},
    removeEventListener() {},
  })) as unknown as typeof window.matchMedia
  usePlatformStore().capabilities = {
    ...usePlatformStore().capabilities,
    touchUi: true,
  } as never
  const layout = useLayoutStore()
  layout.start()
  expect(layout.hasTabBar).toBe(true)
  const inbox = useInboxStore()
  inbox.load = async () => {}
  return { pinia, inbox, layout }
}

describe('スマホの一覧の上部バーの題（#479）', () => {
  test('送信済み・アーカイブ・迷惑メールは場所の名前、受信箱と検索中はアプリ名', async () => {
    const { pinia, inbox, layout } = setupPhone()
    const w = mount(ThreadListPane, { global: { plugins: [pinia] } })
    const title = () => w.get('.app-name').text()
    expect(title()).toBe('Nefos Inbox')
    for (const [view, name] of [
      ['sent', '送信済み'],
      ['archive', 'アーカイブ'],
      ['spam', '迷惑メール'],
      ['inbox', 'Nefos Inbox'],
    ] as const) {
      inbox.view = view
      await w.vm.$nextTick()
      expect(title()).toBe(name)
    }
    inbox.view = 'spam'
    inbox.mode = 'search'
    await w.vm.$nextTick()
    expect(title()).toBe('Nefos Inbox')
    layout.dispose()
  })
})
