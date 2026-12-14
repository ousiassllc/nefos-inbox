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
} from '../src/stores/__tests__/settingsKit'

installMocks()
afterAll(restoreMocks)

// mock.module を適用した後で読み込む必要があるため、静的 import にできない。
const { useUpdateStore } = await import('../src/stores/update')
const { useSettingsStore } = await import('../src/stores/settings')
const { useUiStore } = await import('../src/stores/ui')

const baseInfo = {
  version: '0.1.0',
  updateCheckEnabled: true,
  autoUpdateSupported: false,
  autoUpdateEnabled: false,
  sendConfirmEnabled: true,
  notifyScope: 'primary',
  dataDir: '/data',
}
const offer = {
  available: true,
  version: '0.2.0',
  currentVersion: '0.1.0',
  notes: '- 修正',
  size: 1048576,
}
// GetAIConfig の応答は他のテストファイルへ残る（モックの状態はファイルをまたいで共有される）ので、機能ごとの設定まで揃えた完全な設定にする。
const f = (provider: string, model: string) => ({ provider, model })
const baseAI = {
  features: { draft: f('anthropic', 'm'), threadAi: f('', ''), inboxZero: f('', '') },
  consentedProviders: null,
}
const banner = () => useUiStore().banners.find((b) => b.key === 'update')
const flush = () => new Promise((r) => setTimeout(r, 0))

beforeEach(() => {
  setActivePinia(createPinia())
  resetKit()
  Object.assign(responses, {
    GetAIConfig: baseAI,
    GetAppInfo: baseInfo,
    GetUpdateOffer: offer,
    GetUpdateStatus: { stage: 'none' },
    CheckForUpdate: offer,
    InstallUpdate: undefined,
    SkipUpdate: undefined,
    RestartToUpdate: undefined,
    SetUpdateCheckEnabled: undefined,
    SetAutoUpdateEnabled: undefined,
  })
})

describe('updateStore（L-04 のお知らせ）', () => {
  test('起動時は GetUpdateOffer で読み出し、通信する CheckForUpdate は呼ばない。バナーは今すぐ更新・あとで', async () => {
    const u = useUpdateStore()
    await u.start()
    expect(callsOf('GetUpdateOffer')).toHaveLength(1)
    expect(callsOf('CheckForUpdate')).toHaveLength(0)
    const b = banner()
    expect(b?.kind).toBe('update')
    expect(b?.message).toBe('新しい版 0.2.0 があります（今は 0.1.0）')
    expect(b?.action?.label).toBe('今すぐ更新')
    expect(b?.secondary?.label).toBe('あとで')
  })

  test('更新確認がオフなら読み出さず、バナーも出さない', async () => {
    responses.GetAppInfo = { ...baseInfo, updateCheckEnabled: false }
    await useUpdateStore().start()
    expect(callsOf('GetUpdateOffer')).toHaveLength(0)
    expect(banner()).toBeUndefined()
  })

  test('update:available でバナーを出す。あとで（SkipUpdate）で消え、同じ版は再び出ない', async () => {
    const u = useUpdateStore()
    responses.GetUpdateOffer = { available: false }
    await u.start()
    expect(banner()).toBeUndefined()
    const { available: _a, ...payload } = offer
    handlers.get('update:available')?.(payload)
    expect(banner()?.message).toContain('0.2.0')

    banner()?.secondary?.run()
    await flush()
    expect(callsOf('SkipUpdate')[0]?.args).toEqual(['0.2.0'])
    expect(banner()).toBeUndefined()

    handlers.get('update:available')?.(payload)
    expect(banner()).toBeUndefined()
    handlers.get('update:available')?.({ ...payload, version: '0.3.0' })
    expect(banner()?.message).toContain('0.3.0')
  })

  test('「今すぐ更新」は InstallUpdate を呼び、完了までボタンをロード中にする。失敗は理由をアラートで出す', async () => {
    const u = useUpdateStore()
    await u.start()
    let done: () => void = () => {}
    responses.InstallUpdate = new Promise<void>((r) => {
      done = r
    })
    banner()?.action?.run()
    await flush()
    expect(callsOf('InstallUpdate')).toHaveLength(1)
    expect(banner()?.action?.loading).toBe(true)
    done()
    await flush()
    expect(banner()?.action?.loading).toBe(false)

    failures.InstallUpdate = {
      code: 'VALIDATION',
      message: '更新ファイルを確認できなかったため中止しました。今のバージョンのまま使えます。',
      retryable: false,
    }
    await u.install()
    expect(useUiStore().alerts.at(-1)?.message).toContain('更新ファイルを確認できなかった')
  })

  test('自動アップデート: downloading は操作なし、ready は再起動して更新とあとで、failed は理由と今すぐ更新', async () => {
    responses.GetAppInfo = { ...baseInfo, autoUpdateSupported: true, autoUpdateEnabled: true }
    const u = useUpdateStore()
    await u.start()
    handlers.get('update:status')?.({ stage: 'downloading', version: '0.2.0' })
    expect(banner()?.message).toBe('新しい版 0.2.0 をダウンロードしています')
    expect(banner()?.action).toBeUndefined()

    handlers.get('update:status')?.({ stage: 'ready', version: '0.2.0' })
    expect(banner()?.message).toBe('新しい版 0.2.0 の準備ができました')
    expect(banner()?.action?.label).toBe('再起動して更新')
    expect(banner()?.secondary?.label).toBe('あとで')
    banner()?.action?.run()
    await flush()
    expect(callsOf('RestartToUpdate')).toHaveLength(1)

    handlers.get('update:status')?.({
      stage: 'failed',
      version: '0.2.0',
      message: '失敗しました。',
    })
    expect(banner()?.message).toBe('失敗しました。')
    expect(banner()?.action?.label).toBe('今すぐ更新')
  })

  test('start は購読前に始まっていた進みを GetUpdateStatus で取り込む。使えない設定では呼ばない', async () => {
    responses.GetAppInfo = { ...baseInfo, autoUpdateSupported: true, autoUpdateEnabled: true }
    responses.GetUpdateStatus = { stage: 'ready', version: '0.2.0' }
    const u = useUpdateStore()
    await u.start()
    expect(u.status.stage).toBe('ready')
    u.stop()
    expect(unsubscribed).toEqual(['update:available', 'update:status'])

    setActivePinia(createPinia())
    resetKit()
    Object.assign(responses, { GetAIConfig: baseAI, GetAppInfo: baseInfo, GetUpdateOffer: offer })
    await useUpdateStore().start()
    expect(callsOf('GetUpdateStatus')).toHaveLength(0)
  })

  test('再起動して更新が拒否されたらアラートで知らせる', async () => {
    failures.RestartToUpdate = {
      code: 'VALIDATION',
      message: '送信中のため更新できません。',
      retryable: false,
    }
    await useUpdateStore().restart()
    expect(useUiStore().alerts.at(-1)?.message).toContain('送信中のため')
  })

  test('更新確認をオフにすると、バナーも用意済みの更新も消える', async () => {
    const u = useUpdateStore()
    await u.start()
    expect(banner()).toBeDefined()
    await u.setCheckEnabled(false)
    expect(callsOf('SetUpdateCheckEnabled')[0]?.args).toEqual([false])
    expect(useSettingsStore().appInfo?.updateCheckEnabled).toBe(false)
    expect(u.offer).toBeUndefined()
    expect(banner()).toBeUndefined()
    expect(callsOf('CheckForUpdate')).toHaveLength(0)
  })

  test('更新確認をオンにすると確認し、更新ありならバナーを出す。失敗は知らせない', async () => {
    responses.GetAppInfo = { ...baseInfo, updateCheckEnabled: false }
    const u = useUpdateStore()
    await u.start()
    await u.setCheckEnabled(true)
    expect(callsOf('CheckForUpdate')).toHaveLength(1)
    expect(banner()).toBeDefined()

    failures.CheckForUpdate = { code: 'OFFLINE', message: 'オフライン', retryable: true }
    await u.setCheckEnabled(true)
    expect(useUiStore().alerts).toHaveLength(0)
  })

  test('自動アップデートをオフにすると進みを捨て、オンにすると確認し直す', async () => {
    responses.GetAppInfo = { ...baseInfo, autoUpdateSupported: true, autoUpdateEnabled: true }
    const u = useUpdateStore()
    await u.start()
    handlers.get('update:status')?.({ stage: 'ready', version: '0.2.0' })
    await u.setAutoEnabled(false)
    expect(callsOf('SetAutoUpdateEnabled')[0]?.args).toEqual([false])
    expect(u.status.stage).toBe('none')
    expect(banner()?.action?.label).toBe('今すぐ更新')
    await u.setAutoEnabled(true)
    expect(useSettingsStore().appInfo?.autoUpdateEnabled).toBe(true)
    expect(callsOf('CheckForUpdate')).toHaveLength(1)
  })
})

describe('updateStore（手動の確認）', () => {
  test('更新ありは available、なしは latest', async () => {
    const u = useUpdateStore()
    await u.checkNow()
    expect(u.manual).toEqual({ kind: 'available', info: offer })
    u.closeManual()
    responses.CheckForUpdate = { available: false }
    await u.checkNow()
    expect(u.manual).toEqual({ kind: 'latest' })
  })

  test('失敗は「更新を確認できませんでした」。キー無し（VALIDATION）はその message', async () => {
    const u = useUpdateStore()
    failures.CheckForUpdate = { code: 'OFFLINE', message: '別の文面', retryable: true }
    await u.checkNow()
    expect(u.manual).toEqual({ kind: 'failed', message: '更新を確認できませんでした' })
    failures.CheckForUpdate = { code: 'VALIDATION', message: 'キーが必要です。', retryable: false }
    await u.checkNow()
    expect(u.manual).toEqual({ kind: 'failed', message: 'キーが必要です。' })
  })

  test('ダイアログの「あとで」は閉じて SkipUpdate を報告する', async () => {
    const u = useUpdateStore()
    await u.checkNow()
    await u.skipManual('0.2.0')
    expect(u.manual).toBeUndefined()
    expect(callsOf('SkipUpdate')[0]?.args).toEqual(['0.2.0'])
  })
})
