import { defineStore } from 'pinia'
import { ref } from 'vue'
import { LicenseService } from '../../../bindings/github.com/ousiassllc/nefos-inbox/internal/app'
import type { LicenseStatus } from '../../../bindings/github.com/ousiassllc/nefos-inbox/internal/app/dto'
import { call, parseBindingError } from '../../lib/api'
import { EVENTS, onEvent } from '../../lib/events'
import { buildLicenseBanner, LICENSE_BANNER_KEY } from '../../lib/license/licenseBanner'
import { license as msg } from '../../lib/messages'
import { useUiStore } from '../ui'

/** ライセンスの状態（ousiass-license）。利用は止めず、設定の「ライセンス」タブと上部の帯で知らせるだけ。 */
export const useLicenseStore = defineStore('license', () => {
  const ui = useUiStore()
  const status = ref<LicenseStatus>()
  let started = false
  let stopEvents: (() => void) | undefined

  function apply(s: LicenseStatus): LicenseStatus {
    status.value = s
    const banner = buildLicenseBanner(s, () => ui.openSettings('license'))
    if (banner) ui.setBanner(banner)
    else ui.clearBanner(LICENSE_BANNER_KEY)
    return s
  }

  /** 冪等。`license:status` を購読して、今の状態を読む。 */
  async function start(): Promise<void> {
    if (started) return
    started = true
    stopEvents = onEvent<LicenseStatus>(EVENTS.LICENSE_STATUS, apply)
    try {
      apply(await call(LicenseService.GetLicenseStatus()))
    } catch {
      // 表示だけの情報。次の license:status で追いつく。
    }
  }

  /** テスト・HMR 用の購読解除。 */
  function stop(): void {
    stopEvents?.()
    stopEvents = undefined
    started = false
  }

  /** キーで有効にする。失敗は AppError（LICENSE_INVALID_KEY など）で投げる。 */
  async function activate(key: string): Promise<LicenseStatus> {
    return apply(await call(LicenseService.ActivateLicense(key)))
  }

  /** 台数の上限のとき、選んだ端末を解除して有効にし直す。 */
  async function deactivateDevice(key: string, deviceId: string): Promise<LicenseStatus> {
    return apply(await call(LicenseService.DeactivateLicenseDevice(key, deviceId)))
  }

  /** この端末の登録を解除する（確認のあとに呼ぶ）。 */
  async function deactivate(): Promise<LicenseStatus> {
    return apply(await call(LicenseService.DeactivateLicense()))
  }

  /** サーバーに確かめて状態を更新する。 */
  async function check(): Promise<LicenseStatus> {
    return apply(await call(LicenseService.CheckLicense()))
  }

  /** マイページ・購入の案内を外部ブラウザで開く。失敗はアラートで知らせる。 */
  async function open(target: 'portal' | 'purchase'): Promise<void> {
    try {
      await call(
        target === 'portal'
          ? LicenseService.OpenLicensePortal()
          : LicenseService.OpenLicensePurchase(),
      )
    } catch (e) {
      ui.pushAlert(parseBindingError(e).message || msg.actions.openFailed)
    }
  }

  return { status, start, stop, activate, deactivateDevice, deactivate, check, open }
})
