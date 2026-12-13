import { describe, expect, test } from 'bun:test'
import type { LicenseStatus } from '../../../bindings/github.com/ousiassllc/nefos-inbox/internal/app/dto'
import { buildLicenseBanner } from './licenseBanner'

const base: LicenseStatus = {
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
const opened: string[] = []
const build = (over: Partial<LicenseStatus>) =>
  buildLicenseBanner({ ...base, ...over }, () => opened.push('open'))

describe('buildLicenseBanner', () => {
  test.each([
    ['not_activated', 'ライセンスキーを入力して有効にしてください'],
    [
      'offline_expired',
      '長い間サーバーに接続できていないため、確認が必要です。インターネットに接続してください',
    ],
    ['clock_rollback', '端末の時計がずれています。時刻を合わせてから再度お試しください'],
    ['invalid_lease', 'ライセンス情報を確認できません。キーを入れ直してください'],
  ])('reason=%s は帯を出し、「ライセンスを開く」で設定を開く', (reason, message) => {
    const b = build({ reason, valid: false })
    expect(b).toMatchObject({ key: 'license', kind: 'license', message })
    expect(b?.action?.label).toBe('ライセンスを開く')
    opened.length = 0
    b?.action?.run()
    expect(opened).toEqual(['open'])
  })

  test.each([
    ['canceled', '契約が終了しています'],
    ['expired', '契約が終了しています'],
    ['unpaid', 'お支払いを確認できないため停止しています'],
    ['incomplete', 'お支払いを確認できないため停止しています'],
    ['paused', 'お支払いを確認できないため停止しています'],
    ['revoked', 'このキーは無効になっています。お問い合わせください'],
    ['unassigned', '組織の管理者が席の割り当てを解除しました'],
  ])('停止（%s）は理由の文言を出す', (inactiveReason, message) => {
    expect(build({ reason: 'inactive', valid: false, inactiveReason })?.message).toBe(message)
  })

  test('有効でもお支払いを確認できていないときは出す', () => {
    expect(build({ warning: 'payment_past_due' })?.message).toBe(
      '有効（お支払いを確認できていません）',
    )
  })

  test('有効（警告なし）・unavailable・確認中は出さない', () => {
    expect(build({})).toBeUndefined()
    expect(build({ usable: false, reason: 'unavailable', valid: false })).toBeUndefined()
    expect(build({ reason: 'not_activated', valid: false, checking: true })).toBeUndefined()
    expect(build({ warning: 'payment_past_due', checking: true })).toBeUndefined()
  })
})
