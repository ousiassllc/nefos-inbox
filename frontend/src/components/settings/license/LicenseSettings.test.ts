import { afterAll, beforeEach, describe, expect, test } from 'bun:test'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import {
  callsOf,
  failures,
  handlers,
  installMocks,
  resetKit,
  responses,
  restoreMocks,
} from '../../../stores/__tests__/settingsKit'

installMocks()
afterAll(restoreMocks)

// mock.module を適用した後で読み込む必要があるため、静的 import にできない。
const { useLicenseStore } = await import('../../../stores/license')
const { useUiStore } = await import('../../../stores/ui')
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
const notActivated = {
  ...ok,
  reason: 'not_activated',
  valid: false,
  plan: undefined,
  maskedKey: undefined,
}

const TEST_KEY = 'TEST-AAAA-BBBB'

async function open(status: unknown) {
  const pinia = createPinia()
  setActivePinia(pinia)
  responses.GetLicenseStatus = status
  await useLicenseStore().start()
  const w = mount(LicenseSettings, { global: { plugins: [pinia] }, attachTo: document.body })
  return w
}

beforeEach(() => {
  resetKit()
  document.body.innerHTML = ''
})

describe('LicenseSettings（L-01 キー入力）', () => {
  test('未有効化はキーの入力欄と、マイページから再発行・購入するを出す', async () => {
    const w = await open(notActivated)
    expect(w.find('input').exists()).toBe(true)
    expect(w.text()).toContain('有効にする')
    expect(w.text()).toContain('購入時の画面またはメールに記載のキーを入れてください')
    await w.get('[data-testid="license-reissue"]').trigger('click')
    await w.get('[data-testid="license-purchase"]').trigger('click')
    expect(callsOf('OpenLicensePortal')).toHaveLength(1)
    expect(callsOf('OpenLicensePurchase')).toHaveLength(1)
    w.unmount()
  })

  test('有効にすると ActivateLicense を呼び、状態の表示に切り替わる。入力したキーは画面に残さない', async () => {
    const w = await open(notActivated)
    responses.ActivateLicense = ok
    await w.get('input').setValue(TEST_KEY)
    await w.get('[data-testid="license-activate"]').trigger('click')
    await flushPromises()
    expect(callsOf('ActivateLicense')[0]?.args).toEqual([TEST_KEY])
    expect(w.find('input').exists()).toBe(false)
    expect(w.get('[data-testid="license-status-text"]').text()).toBe('有効')
    expect(w.get('[data-testid="license-key"]').text()).toBe('TEST-****-ABCD')
    w.unmount()
  })

  test('空のキーは呼ばずに入力を促す', async () => {
    const w = await open(notActivated)
    await w.get('[data-testid="license-activate"]').trigger('click')
    expect(callsOf('ActivateLicense')).toHaveLength(0)
    expect(w.text()).toContain('ライセンスキーを入力してください')
    w.unmount()
  })

  test.each([
    [
      { code: 'LICENSE_INVALID_KEY', message: 'x' },
      'キーが正しくないか、この製品のキーではありません',
    ],
    [
      { code: 'LICENSE_INACTIVE', message: 'x', details: { inactiveReason: 'canceled' } },
      '契約が終了しています',
    ],
    [
      { code: 'OFFLINE', message: 'x' },
      'サーバーに接続できません。初回の有効化にはインターネット接続が必要です',
    ],
  ])('失敗（%j）は決まった文言を出す', async (failure, text) => {
    const w = await open(notActivated)
    failures.ActivateLicense = { ...failure, retryable: false }
    await w.get('input').setValue(TEST_KEY)
    await w.get('[data-testid="license-activate"]').trigger('click')
    await flushPromises()
    expect(w.get('[role="alert"]').text()).toBe(text)
    w.unmount()
  })
})

describe('LicenseSettings（L-02 台数の上限）', () => {
  const limit = {
    code: 'LICENSE_DEVICE_LIMIT',
    message: 'x',
    retryable: false,
    details: {
      devices: [
        { id: 'd1', label: '会社のPC', lastSeenAt: '2026-12-01T03:00:00Z' },
        { id: 'd2', label: '自宅のPC', lastSeenAt: '' },
      ],
    },
  }

  test('端末を並べ、選んだ端末を DeactivateLicenseDevice で解除して有効にし直す', async () => {
    const w = await open(notActivated)
    failures.ActivateLicense = limit
    await w.get('input').setValue(TEST_KEY)
    await w.get('[data-testid="license-activate"]').trigger('click')
    await flushPromises()

    const devices = w.get('[data-testid="license-devices"]')
    expect(devices.text()).toContain('このキーで使える 2 台がすべて使われています')
    expect(devices.text()).toContain('すべての製品の登録が消えます')
    expect(devices.text()).toContain('会社のPC')
    expect(devices.text()).toContain('最終確認: 不明')
    const release = w.get('[data-testid="license-release"]')
    expect(release.attributes('disabled')).toBeDefined()

    await devices.findAll('input[type="radio"]')[1]?.trigger('change')
    expect(release.attributes('disabled')).toBeUndefined()
    delete failures.ActivateLicense
    responses.DeactivateLicenseDevice = ok
    await release.trigger('click')
    await flushPromises()
    expect(callsOf('DeactivateLicenseDevice')[0]?.args).toEqual([TEST_KEY, 'd2'])
    expect(w.find('[data-testid="license-devices"]').exists()).toBe(false)
    expect(w.get('[data-testid="license-status-text"]').text()).toBe('有効')
    w.unmount()
  })
})

describe('LicenseSettings（L-03 状態）', () => {
  test('プラン・優先サポート・契約者（席）・マスクしたキー・オフラインを出す', async () => {
    const w = await open({
      ...ok,
      prioritySupport: true,
      seat: true,
      organizationName: 'Ousias 株式会社',
      offline: true,
      leaseExpiresAt: '2026-12-20T00:00:00Z',
    })
    expect(w.get('[data-testid="license-plan"]').text()).toContain('standard')
    expect(w.find('[data-testid="license-priority"]').exists()).toBe(true)
    expect(w.get('[data-testid="license-licensee"]').text()).toBe('Ousias 株式会社 の席')
    expect(w.get('[data-testid="license-offline"]').text()).toContain('オフラインで確認しました。')
    expect(w.get('[data-testid="license-offline"]').text()).toContain(
      'までに一度インターネットに接続してください',
    )
    w.unmount()
  })

  test('個人で有効なら契約者の行は出さず、優先サポートでなければ印も出さない', async () => {
    const w = await open(ok)
    expect(w.find('[data-testid="license-licensee"]').exists()).toBe(false)
    expect(w.find('[data-testid="license-priority"]').exists()).toBe(false)
    expect(w.find('[data-testid="license-offline"]').exists()).toBe(false)
    w.unmount()
  })

  test('お支払いを確認できていない: 個人は「支払い方法を更新」（マイページ）、席は管理者への案内', async () => {
    const w = await open({ ...ok, warning: 'payment_past_due' })
    expect(w.get('[data-testid="license-status-text"]').text()).toBe(
      '有効（お支払いを確認できていません）',
    )
    await w.get('[data-testid="license-update-payment"]').trigger('click')
    expect(callsOf('OpenLicensePortal')).toHaveLength(1)
    w.unmount()

    const seat = await open({
      ...ok,
      warning: 'payment_past_due',
      seat: true,
      organizationName: 'O',
    })
    expect(seat.find('[data-testid="license-update-payment"]').exists()).toBe(false)
    expect(seat.get('[data-testid="license-warning"]').text()).toBe(
      '組織の管理者にお問い合わせください',
    )
    seat.unmount()
  })

  test('停止は理由とキーの入力欄、時計のずれ・期限切れは理由だけ（利用は止めない）', async () => {
    const stopped = await open({
      ...ok,
      reason: 'inactive',
      valid: false,
      inactiveReason: 'revoked',
    })
    expect(stopped.get('[data-testid="license-status-text"]').text()).toBe(
      'このキーは無効になっています。お問い合わせください',
    )
    expect(stopped.find('input').exists()).toBe(true)
    stopped.unmount()

    const clock = await open({ ...ok, reason: 'clock_rollback', valid: false })
    expect(clock.get('[data-testid="license-status-text"]').text()).toContain(
      '端末の時計がずれています',
    )
    expect(clock.find('input').exists()).toBe(false)
    clock.unmount()
  })

  test('invalid_lease は理由とキーの入れ直し', async () => {
    const w = await open({ ...ok, reason: 'invalid_lease', valid: false, maskedKey: undefined })
    expect(w.get('[data-testid="license-status-text"]').text()).toBe(
      'ライセンス情報を確認できません。キーを入れ直してください',
    )
    expect(w.find('input').exists()).toBe(true)
    w.unmount()
  })

  test('登録の解除は確認のあとに DeactivateLicense を呼び、未有効の表示に戻る', async () => {
    const w = await open(ok)
    await w.get('[data-testid="license-deactivate"]').trigger('click')
    expect(callsOf('DeactivateLicense')).toHaveLength(0)
    expect(document.body.textContent).toContain('この端末の登録を解除しますか？')

    responses.DeactivateLicense = notActivated
    const confirm = [...document.body.querySelectorAll('button')].find(
      (b) => b.textContent?.trim() === '解除する',
    )
    confirm?.click()
    await flushPromises()
    expect(callsOf('DeactivateLicense')).toHaveLength(1)
    expect(w.find('input').exists()).toBe(true)
    w.unmount()
  })

  test('license:status を受けると表示を更新する', async () => {
    const w = await open(ok)
    handlers.get('license:status')?.({ ...ok, reason: 'clock_rollback', valid: false })
    await flushPromises()
    expect(w.get('[data-testid="license-status-text"]').text()).toContain('時計がずれています')
    w.unmount()
  })

  test('マイページ・更新確認の操作。開けなければアラートで知らせる', async () => {
    const w = await open(ok)
    await w.get('[data-testid="license-portal"]').trigger('click')
    expect(callsOf('OpenLicensePortal')).toHaveLength(1)
    failures.OpenLicensePortal = { code: 'INTERNAL', message: '開けません', retryable: false }
    await w.get('[data-testid="license-portal"]').trigger('click')
    await flushPromises()
    expect(useUiStore().alerts.at(-1)?.message).toBe('開けません')
    w.unmount()
  })
})
