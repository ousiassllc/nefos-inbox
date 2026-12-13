import { describe, expect, test } from 'bun:test'
import { mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { useLicenseStore } from '../../stores/license'
import { useSettingsStore } from '../../stores/settings'
import { useUpdateStore } from '../../stores/update'
import GeneralSettings from './GeneralSettings.vue'

function setup() {
  const pinia = createPinia()
  setActivePinia(pinia)
  return pinia
}

const licenseStatus = {
  usable: true,
  env: 'production',
  appVersion: '1.2.3',
  reason: 'ok',
  valid: true,
  prioritySupport: false,
  offline: false,
  seat: false,
  checking: false,
}

describe('GeneralSettings の自動アップデート（Windows・macOS 版）', () => {
  const info = {
    version: '1.2.3',
    updateCheckEnabled: true,
    autoUpdateSupported: true,
    autoUpdateEnabled: true,
    sendConfirmEnabled: true,
    notifyScope: 'primary',
    dataDir: '/data/Hitomado',
  }

  test('入れ替えを行えない版では項目を出さない', () => {
    const pinia = setup()
    useSettingsStore().appInfo = { ...info, autoUpdateSupported: false, autoUpdateEnabled: false }
    const w = mount(GeneralSettings, { global: { plugins: [pinia] } })
    expect(w.find('[data-testid="auto-update"]').exists()).toBe(false)
    w.unmount()
  })

  test('説明は「先にダウンロードして検証しておく」で、自動では入れ替えないと書く', () => {
    const pinia = setup()
    useSettingsStore().appInfo = info
    const w = mount(GeneralSettings, { global: { plugins: [pinia] } })
    const text = w.get('[data-testid="auto-update"]').text()
    expect(text).toContain('先にダウンロードして検証しておき')
    expect(text).toContain('入れ替えは自動では行いません')
    w.unmount()
  })

  test('入れ替え待ちなら「再起動して更新」を出し、押すと RestartToUpdate の経路を呼ぶ', async () => {
    const pinia = setup()
    useSettingsStore().appInfo = info
    const update = useUpdateStore()
    update.status = { stage: 'ready', version: '1.3.0' }
    let restarted = 0
    update.restart = async () => {
      restarted++
    }
    const w = mount(GeneralSettings, { global: { plugins: [pinia] } })
    expect(w.get('[data-testid="auto-update-status"]').text()).toContain('1.3.0')
    await w.get('[data-testid="restart-to-update"]').trigger('click')
    expect(restarted).toBe(1)
    w.unmount()
  })

  test('オフのときは「再起動して更新」も進みも出さない', () => {
    const pinia = setup()
    useSettingsStore().appInfo = { ...info, autoUpdateEnabled: false }
    useUpdateStore().status = { stage: 'ready', version: '1.3.0' }
    const w = mount(GeneralSettings, { global: { plugins: [pinia] } })
    expect(w.find('[data-testid="restart-to-update"]').exists()).toBe(false)
    expect(w.find('[data-testid="auto-update-status"]').exists()).toBe(false)
    w.unmount()
  })

  test.each([
    ['not_release', '開発版・nightly は自動アップデートの対象外です'],
    ['no_keys', 'このビルドでは更新を確認できません'],
  ])('updateOff=%s のときは理由を 1 行出し、「今すぐ確認」を押せない', (updateOff, text) => {
    const pinia = setup()
    useSettingsStore().appInfo = info
    useLicenseStore().status = { ...licenseStatus, updateOff }
    const w = mount(GeneralSettings, { global: { plugins: [pinia] } })
    expect(w.get('[data-testid="update-off"]').text()).toBe(text)
    expect(w.get('[data-testid="update-check-now"]').attributes('disabled')).toBeDefined()
    w.unmount()
  })

  test('更新を使えるビルドでは理由の行を出さない', () => {
    const pinia = setup()
    useSettingsStore().appInfo = info
    useLicenseStore().status = { ...licenseStatus }
    const w = mount(GeneralSettings, { global: { plugins: [pinia] } })
    expect(w.find('[data-testid="update-off"]').exists()).toBe(false)
    expect(w.get('[data-testid="update-check-now"]').attributes('disabled')).toBeUndefined()
    w.unmount()
  })
})
