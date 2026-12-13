// ライセンスの状態の読み取り（画面の状態の表示と上部の帯で共有する）。純関数。
import type { LicenseStatus } from '../../../bindings/github.com/ousiassllc/nefos-inbox/internal/app/dto'
import { license as msg } from '../messages'

/** 上部の帯に出す理由（unavailable と有効は出さない）。 */
const NOTICE_REASONS: ReadonlySet<string> = new Set([
  'not_activated',
  'inactive',
  'offline_expired',
  'clock_rollback',
  'invalid_lease',
])

export const PAYMENT_PAST_DUE = 'payment_past_due'

/** キーの入力欄（L-01）を出す状態。 */
export function needsKey(s: LicenseStatus): boolean {
  return (
    s.usable &&
    (s.reason === 'not_activated' || s.reason === 'inactive' || s.reason === 'invalid_lease')
  )
}

/** 有効だが、お支払いを確認できていない。 */
export function hasPaymentWarning(s: LicenseStatus): boolean {
  return s.valid && s.warning === PAYMENT_PAST_DUE
}

/** 停止の理由の文言（L-03 の表）。 */
export function stopReasonText(reason?: string): string {
  switch (reason) {
    case 'canceled':
    case 'expired':
      return msg.state.stop.canceled
    case 'unpaid':
    case 'incomplete':
    case 'paused':
      return msg.state.stop.payment
    case 'revoked':
      return msg.state.stop.revoked
    case 'unassigned':
      return msg.state.stop.unassigned
    default:
      return msg.state.stopped
  }
}

/** 状態の 1 行。基盤を使えない（unavailable）ときは空。 */
export function stateText(s: LicenseStatus): string {
  if (!s.usable) return ''
  switch (s.reason) {
    case 'ok':
      return hasPaymentWarning(s) ? msg.state.paymentPastDue : msg.state.valid
    case 'not_activated':
      return msg.state.notActivated
    case 'inactive':
      return stopReasonText(s.inactiveReason)
    case 'offline_expired':
      return msg.state.offlineExpired
    case 'clock_rollback':
      return msg.state.clockRollback
    case 'invalid_lease':
      return msg.state.invalidLease
    default:
      return ''
  }
}

/** 上部の帯に出すか。起動時の確認が終わるまで（checking）は「未確認」を警告にしない。 */
export function needsAttention(s: LicenseStatus): boolean {
  if (!s.usable || s.checking) return false
  return NOTICE_REASONS.has(s.reason) || hasPaymentWarning(s)
}
