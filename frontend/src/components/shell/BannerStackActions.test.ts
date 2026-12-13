import { describe, expect, test } from 'bun:test'
import { mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { useUiStore } from '../../stores/ui'
import BannerStack from './BannerStack.vue'

describe('BannerStack の操作', () => {
  test('主の操作と 2 つ目の操作（あとで）を並べ、押すとそれぞれの処理を呼ぶ。loading の間は主の操作を押せない', async () => {
    const pinia = createPinia()
    setActivePinia(pinia)
    const ran: string[] = []
    useUiStore().setBanner({
      key: 'update',
      kind: 'update',
      message: '新しい版 0.2.0 があります（今は 0.1.0）',
      action: { label: '今すぐ更新', run: () => ran.push('install'), loading: false },
      secondary: { label: 'あとで', run: () => ran.push('later') },
    })
    const w = mount(BannerStack, { global: { plugins: [pinia] } })
    const buttons = w.findAll('button')
    expect(buttons.map((b) => b.text())).toEqual(['今すぐ更新', 'あとで'])
    await buttons[0]?.trigger('click')
    await buttons[1]?.trigger('click')
    expect(ran).toEqual(['install', 'later'])

    useUiStore().setBanner({
      key: 'update',
      kind: 'update',
      message: 'm',
      action: { label: '今すぐ更新', run: () => ran.push('again'), loading: true },
    })
    await w.vm.$nextTick()
    const loading = w.get('button')
    expect(loading.attributes('disabled')).toBeDefined()
    expect(loading.attributes('aria-busy')).toBe('true')
    w.unmount()
  })
})
