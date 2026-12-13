// 新しい版のバナー（L-04）。起動時・6 時間ごとの確認の結果と、自動アップデート（先にダウンロードして検証しておく設定）の進みを 1 つのバナーにする。
import type { Banner } from '../../stores/ui'
import type { UpdateStatusPayload } from '../events'
import { settings as msg } from '../messages'

export const UPDATE_BANNER_KEY = 'update'

export interface UpdateOffer {
  available: boolean
  version?: string
  currentVersion?: string
}

export interface UpdateBannerInput {
  /** 知らされている新しい版（「あとで」にした版は含まない）。 */
  offer?: UpdateOffer
  /** 自動アップデートの進み。 */
  status: UpdateStatusPayload
  /** 自動アップデート（先にダウンロードして検証しておく）がオンか。 */
  autoUpdate: boolean
  /** 「今すぐ更新」を押して、ダウンロードして入れ替えるまでの間。 */
  installing: boolean
  /** 「あとで」にした版。同じ版のバナーは出さない。 */
  dismissed?: string
  install: () => void
  restart: () => void
  skip: (version: string) => void
}

/** 出すバナー。出さないときは undefined。 */
export function buildUpdateBanner(i: UpdateBannerInput): Banner | undefined {
  const banner = pick(i)
  return banner && banner.version !== i.dismissed ? banner.banner : undefined
}

function pick(i: UpdateBannerInput): { version: string; banner: Banner } | undefined {
  const { offer, status } = i
  const key = UPDATE_BANNER_KEY
  const kind = 'update'
  const offered = offer?.available && offer.version ? offer.version : undefined
  const install = offered
    ? { label: msg.update.installNow, run: i.install, loading: i.installing }
    : undefined

  if ((i.autoUpdate || i.installing) && status.stage !== 'none') {
    const version = status.version ?? offered ?? ''
    const later = { label: msg.update.later, run: () => i.skip(version) }
    switch (status.stage) {
      case 'ready':
        return {
          version,
          banner: {
            key,
            kind,
            message: [msg.update.ready(version), status.message].filter(Boolean).join(' '),
            action: { label: msg.update.restart, run: i.restart },
            secondary: later,
          },
        }
      case 'downloading':
        return { version, banner: { key, kind, message: msg.update.downloading(version) } }
      default:
        // 失敗（通信・検証・入れ替え）。今の版のまま使え、新しい版が知らされていれば「今すぐ更新」で取り直せる。
        return {
          version,
          banner: {
            key,
            kind,
            message: status.message || msg.update.banner(version),
            action: install,
          },
        }
    }
  }
  if (!offered) return undefined
  return {
    version: offered,
    banner: {
      key,
      kind,
      message: msg.update.banner(offered, offer?.currentVersion),
      action: install,
      secondary: { label: msg.update.later, run: () => i.skip(offered) },
    },
  }
}
