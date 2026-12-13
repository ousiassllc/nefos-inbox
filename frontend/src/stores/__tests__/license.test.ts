import { afterAll, beforeEach, describe, expect, test } from 'bun:test'
import { createPinia, setActivePinia } from 'pinia'
import {
  callsOf,
  failures,
  handlers,
  installMocks,
  resetKit,
  responses,
  restoreMocks,
  unsubscribed,
} from './settingsKit'

installMocks()
afterAll(restoreMocks)

// mock.module を適用した後で読み込む必要があるため、静的 import にできない。
const { useLicenseStore } = await import('../license')
const { useUiStore } = await import('../ui')

const ok = {
  usable: true,
  env: 'production',
  appVersion: '1.0.0',
  reason: 'ok',
  valid: true,
  prioritySupport: false,
  offline: false,
  seat: false,
  checking: false,
}
const banner = () => useUiStore().banners.find((b) => b.key === 'license')

beforeEach(() => {
  setActivePinia(createPinia())
  resetKit()
  responses.GetLicenseStatus = ok
})

describe('licenseStore', () => {
  test('start は今の状態を読み、冪等で、stop で購読を解除する。有効ならバナーなし', async () => {
    const s = useLicenseStore()
    await s.start()
    await s.start()
    expect(callsOf('GetLicenseStatus')).toHaveLength(1)
    expect(s.status?.reason).toBe('ok')
    expect(banner()).toBeUndefined()
    s.stop()
    expect(unsubscribed).toEqual(['license:status'])
  })

  test('license:status で状態を更新し、注意が要るときだけ帯を出す。「ライセンスを開く」でライセンスのタブを開く', async () => {
    const s = useLicenseStore()
    await s.start()
    handlers.get('license:status')?.({ ...ok, reason: 'not_activated', valid: false })
    expect(banner()?.message).toBe('ライセンスキーを入力して有効にしてください')
    banner()?.action?.run()
    const ui = useUiStore()
    expect(ui.dialogs.settings).toBe(true)
    expect(ui.settingsTab).toBe('license')

    handlers.get('license:status')?.(ok)
    expect(banner()).toBeUndefined()
  })

  test('起動時の確認中（checking）は未有効でも帯を出さない', async () => {
    responses.GetLicenseStatus = { ...ok, reason: 'not_activated', valid: false, checking: true }
    await useLicenseStore().start()
    expect(banner()).toBeUndefined()
  })

  test('有効化・解除の戻りで状態と帯を更新する。失敗は AppError で投げ、状態を変えない', async () => {
    const s = useLicenseStore()
    await s.start()
    responses.DeactivateLicense = { ...ok, reason: 'not_activated', valid: false }
    await s.deactivate()
    expect(banner()).toBeDefined()
    responses.ActivateLicense = ok
    await s.activate('TEST-KEY')
    expect(banner()).toBeUndefined()

    failures.ActivateLicense = { code: 'LICENSE_INVALID_KEY', message: 'x', retryable: false }
    await expect(s.activate('TEST-BAD')).rejects.toMatchObject({ code: 'LICENSE_INVALID_KEY' })
    expect(s.status?.reason).toBe('ok')
  })

  test('check はサーバーに確かめた状態で更新する', async () => {
    const s = useLicenseStore()
    await s.start()
    responses.CheckLicense = { ...ok, reason: 'inactive', valid: false, inactiveReason: 'canceled' }
    await s.check()
    expect(banner()?.message).toBe('契約が終了しています')
  })
})
