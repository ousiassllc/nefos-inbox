// Ousiass デザインガイド準拠の回帰テスト（O3・#483）。名前つきのトーストで、長い名前だけを省略することを確かめる。
import { afterEach, describe, expect, test } from 'bun:test'
import { mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { nextTick } from 'vue'
import { rule } from '../../../test/design/styleRule'
import { useUiStore } from '../../stores/ui'
import ToastHost from './ToastHost.vue'

afterEach(() => {
  document.body.innerHTML = ''
})

describe('名前つきのトースト（O3・#483）: 長い名前は名前のほうを省略し、結果の動詞を残す', () => {
  test('名前を文頭に置く文言は、名前と残り（動詞）を別の要素にし、本文は変わらない', async () => {
    setActivePinia(createPinia())
    const ui = useUiStore()
    const w = mount(ToastHost, { attachTo: document.body })
    ui.pushToast('success', 'とても長い名前 を削除しました。', 'とても長い名前')
    await nextTick()
    expect(w.find('.msg .name').text()).toBe('とても長い名前')
    expect(w.find('.msg .rest').element.textContent).toBe(' を削除しました。')
    expect(w.find('.msg').text()).toBe('とても長い名前 を削除しました。')
    w.unmount()
  })

  test('名前がない・文頭と一致しないときは、これまでどおり 1 つの文字列で出す', async () => {
    setActivePinia(createPinia())
    const ui = useUiStore()
    const w = mount(ToastHost, { attachTo: document.body })
    ui.pushToast('success', '保存しました。')
    await nextTick()
    expect(w.find('.name').exists()).toBe(false)
    ui.pushToast('success', '保存しました。', '別の名前')
    await nextTick()
    expect(w.find('.name').exists()).toBe(false)
    expect(w.find('.msg').text()).toBe('保存しました。')
    w.unmount()
  })

  test('省略するのは名前だけ（縮む・… つき）。動詞の側は縮めず、先頭の空白も残す', () => {
    const name = rule('shell/ToastHost.vue', '.name {')
    expect(name).toContain('flex: 0 1 auto')
    expect(name).toContain('overflow: hidden')
    expect(name).toContain('text-overflow: ellipsis')
    const rest = rule('shell/ToastHost.vue', '.rest {')
    expect(rest).toContain('flex: none')
    expect(rest).toContain('white-space: pre')
  })

  // happy-dom はレイアウトを持たないので、縮む経路（.toasts の max-width → .toast → .msg → .name）の宣言を検査する。
  // .toast に min-width: 0 が無いと、flex アイテムの自動最小幅（名前の幅）で縮まず、外枠を超えて広がる（Chromium で 832px > 480px を確認）。
  test('.toast は外枠 .toasts の max-width まで縮められる（min-width: 0）。.snackbar と同じ', () => {
    expect(rule('shell/ToastHost.vue', '.toasts {')).toContain('max-width: min(480px')
    expect(rule('shell/ToastHost.vue', '.toast {')).toContain('min-width: 0')
    expect(rule('shell/ToastHost.vue', '.snackbar {')).toContain('min-width: 0')
    expect(rule('shell/ToastHost.vue', '.msg {')).toContain('min-width: 0')
    expect(rule('shell/ToastHost.vue', '.name {')).toContain('min-width: 0')
  })
})
