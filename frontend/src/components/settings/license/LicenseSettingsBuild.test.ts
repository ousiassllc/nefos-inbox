import { afterAll, beforeEach, describe, expect, test } from 'bun:test'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import {
  callsOf,
  installMocks,
  resetKit,
  responses,
  restoreMocks,
} from '../../../stores/__tests__/settingsKit'

installMocks()
afterAll(restoreMocks)

// mock.module を適用した後で読み込む必要があるため、静的 import にできない。
const { useLicenseStore } = await import('../../../stores/license')
const { default: LicenseSettings } = await import('./LicenseSettings.vue')

const ok = {
  usable: true,
  env: 'production',
  appVersion: '1.0.0',
  reason: 'ok',
  valid: true,
  plan: 'standard',
  prioritySupport: false,
  offline: false,
  maskedKey: 'TEST-****-ABCD',
  seat: false,
  checking: false,
}
async function open(status: unknown) {
  const pinia = createPinia()
  setActivePinia(pinia)
  responses.GetLicenseStatus = status
  await useLicenseStore().start()
  return mount(LicenseSettings, { global: { plugins: [pinia] }, attachTo: document.body })
}

beforeEach(() => {
  resetKit()
  document.body.innerHTML = ''
})

describe('LicenseSettings（このビルド・更新）', () => {
  test('usable=false は「このビルドではライセンスを確認できません」だけで、入力欄を出さない', async () => {
    const w = await open({ ...ok, usable: false, reason: 'unavailable', valid: false })
    expect(w.get('[data-testid="license-unavailable"]').text()).toBe(
      'このビルドではライセンスを確認できません',
    )
    expect(w.find('input').exists()).toBe(false)
    w.unmount()
  })

  test('updateOff は理由を出し、「更新を確認」を押せなくする', async () => {
    const w = await open({ ...ok, updateOff: 'no_keys' })
    expect(w.get('[data-testid="license-update-off"]').text()).toBe(
      'このビルドでは更新を確認できません',
    )
    expect(w.get('[data-testid="license-check-update"]').attributes('disabled')).toBeDefined()
    w.unmount()

    const dev = await open({ ...ok, updateOff: 'not_release' })
    expect(dev.get('[data-testid="license-update-off"]').text()).toBe(
      '開発版・nightly は自動アップデートの対象外です',
    )
    dev.unmount()
  })

  test('「更新を確認」は CheckForUpdate を呼ぶ', async () => {
    const w = await open(ok)
    responses.CheckForUpdate = { available: false }
    await w.get('[data-testid="license-check-update"]').trigger('click')
    await flushPromises()
    expect(callsOf('CheckForUpdate')).toHaveLength(1)
    w.unmount()
  })
})
