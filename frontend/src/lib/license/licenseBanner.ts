// ライセンスの注意の帯（上部）。未有効・停止・オフライン期限切れ・時計のずれ・お支払い未確認だけを知らせ、機能は止めない。
import type { LicenseStatus } from '../../../bindings/github.com/ousiassllc/nefos-inbox/internal/app/dto'
import type { Banner } from '../../stores/ui'
import { license as msg } from '../messages'
import { needsAttention, stateText } from './status'

export const LICENSE_BANNER_KEY = 'license'

/** 出すバナー。出さないときは undefined。open は設定の「ライセンス」タブを開く。 */
export function buildLicenseBanner(s: LicenseStatus, open: () => void): Banner | undefined {
  if (!needsAttention(s)) return undefined
  return {
    key: LICENSE_BANNER_KEY,
    kind: 'license',
    message: stateText(s),
    action: { label: msg.banner.open, run: open },
  }
}
