import { afterAll, beforeEach, describe, expect, test } from 'bun:test'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import {
  callsOf,
  failures,
  installMocks,
  resetKit,
  responses,
  restoreMocks,
} from '../../../stores/__tests__/settingsKit'

installMocks()
afterAll(restoreMocks)

// mock.module を適用した後で読み込む必要があるため、静的 import にできない。
const { useUpdateStore } = await import('../../../stores/update')
const { default: UpdateDialog } = await import('./UpdateDialog.vue')

const offer = {
  available: true,
  version: '0.2.0',
  currentVersion: '0.1.0',
  notes: '- 修正\n- 詳しくは https://example.com/notes を見てください',
  size: 5 * 1024 * 1024,
}

function setup() {
  const pinia = createPinia()
  setActivePinia(pinia)
  const w = mount(UpdateDialog, { global: { plugins: [pinia] }, attachTo: document.body })
  return { w, update: useUpdateStore() }
}

const text = () => document.body.textContent ?? ''
const byTestId = (id: string) => document.body.querySelector<HTMLElement>(`[data-testid="${id}"]`)

beforeEach(() => {
  resetKit()
  document.body.innerHTML = ''
  Object.assign(responses, {
    CheckForUpdate: offer,
    InstallUpdate: undefined,
    SkipUpdate: undefined,
  })
})

describe('UpdateDialog（手動の更新確認の結果）', () => {
  test('確認する前は開かない', () => {
    const { w } = setup()
    expect(document.body.querySelector('[role="dialog"]')).toBeNull()
    w.unmount()
  })

  test('新しい版: 見出し・リリースノート（テキスト）・大きさ（MB）・今すぐ更新・あとで', async () => {
    const { w, update } = setup()
    responses.CheckForUpdate = { ...offer, notes: '<img src=x onerror=alert(1)> ほか' }
    await update.checkNow()
    await flushPromises()
    expect(text()).toContain('新しい版 0.2.0 があります（今は 0.1.0）')
    expect(byTestId('update-size')?.textContent).toContain('5.0 MB')
    const notes = byTestId('update-notes')
    expect(notes?.textContent).toContain('<img src=x onerror=alert(1)>')
    expect(notes?.querySelector('img')).toBeNull()
    expect(byTestId('update-install')?.textContent?.trim()).toBe('今すぐ更新')
    expect(byTestId('update-later')?.textContent?.trim()).toBe('あとで')
    w.unmount()
  })

  test('リリースノートの URL はリンクにして、外部ブラウザで開く（ページ内で遷移しない）', async () => {
    const { w, update } = setup()
    await update.checkNow()
    await flushPromises()
    const link = byTestId('update-notes')?.querySelector('a')
    expect(link?.getAttribute('href')).toBe('https://example.com/notes')
    link?.click()
    await flushPromises()
    expect(callsOf('OpenExternal')[0]?.args).toEqual(['https://example.com/notes'])
    w.unmount()
  })

  test('「今すぐ更新」は InstallUpdate、「あとで」は SkipUpdate を呼んで閉じる', async () => {
    const { w, update } = setup()
    await update.checkNow()
    await flushPromises()
    byTestId('update-install')?.click()
    await flushPromises()
    expect(callsOf('InstallUpdate')).toHaveLength(1)

    byTestId('update-later')?.click()
    await flushPromises()
    expect(callsOf('SkipUpdate')[0]?.args).toEqual(['0.2.0'])
    expect(update.manual).toBeUndefined()
    w.unmount()
  })

  test('更新なしは「最新の版です」', async () => {
    const { w, update } = setup()
    responses.CheckForUpdate = { available: false }
    await update.checkNow()
    await flushPromises()
    expect(byTestId('update-message')?.textContent).toBe('最新の版です')
    expect(byTestId('update-install')).toBeNull()
    w.unmount()
  })

  test('失敗は「更新を確認できませんでした」。キー無しはその message', async () => {
    const { w, update } = setup()
    failures.CheckForUpdate = { code: 'OFFLINE', message: 'x', retryable: true }
    await update.checkNow()
    await flushPromises()
    expect(byTestId('update-message')?.textContent).toBe('更新を確認できませんでした')

    failures.CheckForUpdate = {
      code: 'VALIDATION',
      message: 'キーを入力してください。',
      retryable: false,
    }
    await update.checkNow()
    await flushPromises()
    expect(byTestId('update-message')?.textContent).toBe('キーを入力してください。')
    w.unmount()
  })

  test('閉じるで結果を消す', async () => {
    const { w, update } = setup()
    responses.CheckForUpdate = { available: false }
    await update.checkNow()
    await flushPromises()
    byTestId('update-close')?.click()
    await flushPromises()
    expect(update.manual).toBeUndefined()
    w.unmount()
  })
})
