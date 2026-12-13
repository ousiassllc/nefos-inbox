import { defineStore } from 'pinia'
import { computed, ref } from 'vue'
import { AppService } from '../../../bindings/github.com/ousiassllc/nefos-inbox/internal/app'
import type { UpdateInfo } from '../../../bindings/github.com/ousiassllc/nefos-inbox/internal/app/dto'
import { call, parseBindingError } from '../../lib/api'
import {
  EVENTS,
  onEvent,
  type UpdateAvailablePayload,
  type UpdateStatusPayload,
} from '../../lib/events'
import { settings as msg } from '../../lib/messages'
import { buildUpdateBanner, UPDATE_BANNER_KEY } from '../../lib/update/updateBanner'
import { useSettingsStore } from '../settings'
import { useUiStore } from '../ui'

/** 手動の確認（設定の「今すぐ確認」・ライセンスの「更新を確認」）の結果。ダイアログで見せる。 */
export type ManualCheck =
  | { kind: 'available'; info: UpdateInfo }
  | { kind: 'latest' }
  | { kind: 'failed'; message: string }

/**
 * 新しい版の確認・お知らせ・更新（L-04）。新しい版は自動では入れず、強制もしない。
 * 起動時のお知らせは通信せず（GetUpdateOffer）、Go が起動時・6 時間ごとに確認した結果を `update:available` で受ける。
 */
export const useUpdateStore = defineStore('update', () => {
  const ui = useUiStore()
  const settings = useSettingsStore()
  /** 知らされている新しい版（「あとで」にした版は含まない）。 */
  const offer = ref<UpdateInfo>()
  /** 自動アップデート（先にダウンロードして検証しておく）の進み。使えない OS・設定オフでは none。 */
  const status = ref<UpdateStatusPayload>({ stage: 'none' })
  /** 「今すぐ更新」を押して、ダウンロードして入れ替えるまでの間。 */
  const installing = ref(false)
  /** 「あとで」にした版。同じ版のバナーは次の起動まで出さない。 */
  const dismissed = ref<string>()
  const checking = ref(false)
  const manual = ref<ManualCheck>()
  let started = false
  let stops: (() => void)[] = []

  const info = computed(() => settings.appInfo)

  function showBanner(): void {
    const banner = buildUpdateBanner({
      offer: offer.value,
      status: status.value,
      autoUpdate: !!info.value?.autoUpdateSupported && !!info.value.autoUpdateEnabled,
      installing: installing.value,
      dismissed: dismissed.value,
      install: () => void install(),
      restart: () => void restart(),
      skip: (version) => void skip(version),
    })
    if (banner) ui.setBanner(banner)
    else ui.clearBanner(UPDATE_BANNER_KEY)
  }

  function applyOffer(next: UpdateInfo): void {
    offer.value = next.available ? next : undefined
    showBanner()
  }

  function applyStatus(next: UpdateStatusPayload): void {
    status.value = next
    showBanner()
  }

  /** 冪等。`update:available`・`update:status` を購読して、起動時のお知らせと進みを読む（通信しない）。 */
  async function start(): Promise<void> {
    if (started) return
    started = true
    stops = [
      onEvent<UpdateAvailablePayload>(EVENTS.UPDATE_AVAILABLE, (p) =>
        applyOffer({ available: true, ...p }),
      ),
      onEvent<UpdateStatusPayload>(EVENTS.UPDATE_STATUS, applyStatus),
    ]
    await settings.start()
    // 購読前に出たお知らせ・始まっていた進みは再送されないので、ここで読み出す。
    if (info.value?.updateCheckEnabled) {
      try {
        applyOffer(await call(AppService.GetUpdateOffer()))
      } catch {
        // 表示だけの情報。次の update:available で追いつく。
      }
    }
    if (info.value?.autoUpdateSupported) {
      try {
        applyStatus((await call(AppService.GetUpdateStatus())) as UpdateStatusPayload)
      } catch {
        // 表示だけの情報。次の update:status で追いつく。
      }
    }
  }

  /** テスト・HMR 用の購読解除。 */
  function stop(): void {
    for (const s of stops) s()
    stops = []
    started = false
  }

  /** 「今すぐ更新」。ダウンロード・検証して、アプリを終了して入れ替える。失敗は理由をアラートで知らせる（今の版のまま使える）。 */
  async function install(): Promise<void> {
    if (installing.value) return
    installing.value = true
    showBanner()
    try {
      await call(AppService.InstallUpdate())
    } catch (e) {
      ui.pushAlert(parseBindingError(e).message || msg.update.installFailed)
    } finally {
      installing.value = false
      showBanner()
    }
  }

  /** 「あとで」。同じ版のバナーは次の起動まで出さない。 */
  async function skip(version: string): Promise<void> {
    dismissed.value = version
    showBanner()
    try {
      await call(AppService.SkipUpdate(version))
    } catch (e) {
      ui.pushAlert(parseBindingError(e).message || msg.update.skipFailed)
    }
  }

  /** 「再起動して更新」。送信中などで始められなければアラートで知らせる（今の版のまま使える）。 */
  async function restart(): Promise<void> {
    try {
      await call(AppService.RestartToUpdate())
    } catch (e) {
      ui.pushAlert(parseBindingError(e).message || msg.update.restartFailed)
    }
  }

  /** 更新を今すぐ確認する。結果は `manual`（ダイアログ）に入れる。 */
  async function checkNow(): Promise<void> {
    if (checking.value) return
    checking.value = true
    try {
      const r = await call(AppService.CheckForUpdate())
      manual.value = r.available ? { kind: 'available', info: r } : { kind: 'latest' }
    } catch (e) {
      const err = parseBindingError(e)
      manual.value = {
        kind: 'failed',
        message: err.code === 'VALIDATION' ? err.message : msg.update.dialog.failed,
      }
    } finally {
      checking.value = false
    }
  }

  function closeManual(): void {
    manual.value = undefined
  }

  /** ダイアログの「あとで」。 */
  async function skipManual(version: string): Promise<void> {
    closeManual()
    await skip(version)
  }

  /** 背景の確認（設定をオンにしたとき）。更新があるときだけ反映し、失敗は知らせない。 */
  async function checkQuietly(): Promise<void> {
    try {
      const r = await call(AppService.CheckForUpdate())
      if (r.available) applyOffer(r)
    } catch {
      // 設定の変更自体は成功している。次の確認で再試行される。
    }
  }

  /** 更新確認のオン／オフ。オフなら通信せず、バナーも用意済みの更新も消す。 */
  async function setCheckEnabled(enabled: boolean): Promise<void> {
    await call(AppService.SetUpdateCheckEnabled(enabled))
    if (settings.appInfo) settings.appInfo = { ...settings.appInfo, updateCheckEnabled: enabled }
    if (!enabled) {
      offer.value = undefined
      status.value = { stage: 'none' }
      showBanner()
      return
    }
    await checkQuietly()
  }

  /** 自動アップデート（先にダウンロードして検証しておく）のオン／オフ。オフなら用意済みの更新を捨て、「今すぐ更新」でダウンロードを始める。 */
  async function setAutoEnabled(enabled: boolean): Promise<void> {
    await call(AppService.SetAutoUpdateEnabled(enabled))
    if (settings.appInfo) settings.appInfo = { ...settings.appInfo, autoUpdateEnabled: enabled }
    if (!enabled) {
      status.value = { stage: 'none' }
      showBanner()
      return
    }
    if (info.value?.updateCheckEnabled) await checkQuietly()
  }

  return {
    offer,
    status,
    installing,
    checking,
    manual,
    start,
    stop,
    install,
    skip,
    restart,
    checkNow,
    closeManual,
    skipManual,
    setCheckEnabled,
    setAutoEnabled,
  }
})
