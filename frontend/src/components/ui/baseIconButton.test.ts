import { describe, expect, test } from 'bun:test'
import { mount } from '@vue/test-utils'
import { createPinia } from 'pinia'
import BaseIconButton from './BaseIconButton.vue'

const mountBtn = (props: Record<string, unknown>) =>
  mount(BaseIconButton, { props: { label: 'x', ...props }, global: { plugins: [createPinia()] } })

describe('BaseIconButton の blocked', () => {
  test('aria-disabled を付けるが、本物の disabled にはしない（ツールチップ・タップを残す）', () => {
    const btn = mountBtn({ blocked: true }).get('button')
    expect(btn.attributes('aria-disabled')).toBe('true')
    expect(btn.attributes('disabled')).toBeUndefined()
  })

  test('指定しなければ aria-disabled を付けない', () => {
    expect(mountBtn({}).get('button').attributes('aria-disabled')).toBeUndefined()
  })

  test('押せる（クリックが届く）', async () => {
    const w = mountBtn({ blocked: true })
    await w.get('button').trigger('click')
    expect(w.emitted('click')).toBeDefined()
  })
})
