import { afterAll, beforeEach, describe, expect, test } from 'bun:test'
import { createPinia, setActivePinia } from 'pinia'
import {
  callsOf,
  failures,
  installMocks,
  resetKit,
  responses,
  restoreMocks,
} from '../src/stores/__tests__/settingsKit'

installMocks()
// 他のテストファイルへモックが漏れないよう、終了時に本物へ戻す。
afterAll(restoreMocks)

// mock.module を適用した後で読み込む必要があるため、静的 import にできない。
const { useSettingsStore } = await import('../src/stores/settings')
const { useUiStore } = await import('../src/stores/ui')

const f = (provider: string, model: string) => ({ provider, model })
const features = { draft: f('anthropic', 'm'), threadAi: f('', ''), inboxZero: f('', '') }
const baseAI = { features, consentedProviders: null }
const baseMcp = {
  enabled: false,
  host: '127.0.0.1',
  port: 47650,
  allowNonLoopback: false,
  hasToken: false,
  listening: false,
  endpoint: 'http://127.0.0.1:47650/mcp',
}
const baseInfo = {
  version: '0.1.0',
  updateCheckEnabled: true,
  autoUpdateSupported: false,
  autoUpdateEnabled: false,
  sendConfirmEnabled: true,
  notifyScope: 'primary',
  dataDir: '/data',
}

beforeEach(() => {
  setActivePinia(createPinia())
  resetKit()
  Object.assign(responses, {
    GetAIConfig: baseAI,
    GetAppInfo: baseInfo,
    SetAIFeature: { ...baseAI, features: { ...features, inboxZero: f('openai', 'x') } },
    SetAIBaseURL: { ...baseAI, baseUrl: 'https://llm.example/v1' },
    SetAIApiKey: { ...baseAI, apiKeyProviders: ['anthropic'], consentedProviders: ['anthropic'] },
    ClearAIApiKey: baseAI,
    RecordAIConsent: { ...baseAI, consentedProviders: ['anthropic'] },
    OpenExternal: undefined,
    GetMCPStatus: baseMcp,
    SetMCPConfig: { ...baseMcp, enabled: true, listening: true },
    IssueMCPToken: { token: 'hmcp_example', status: { ...baseMcp, hasToken: true } },
    RevokeMCPToken: baseMcp,
    OpenLogFolder: undefined,
    ExportLogs: { saved: true, path: '/tmp/logs.zip' },
  })
})

describe('settingsStore', () => {
  test('load は AI 設定とアプリ情報を取得し、consentedProviders の null を空配列にする', async () => {
    const s = useSettingsStore()
    await s.load()
    expect(s.aiConfig?.consentedProviders).toEqual([])
    expect(s.appInfo?.dataDir).toBe('/data')
  })

  test('load 失敗時はエラーアラートを出し、例外にしない', async () => {
    failures.GetAIConfig = { code: 'INTERNAL', message: '読み込めません', retryable: false }
    const s = useSettingsStore()
    await s.load()
    expect(s.aiConfig).toBeUndefined()
    const ui = useUiStore()
    expect(ui.alerts.at(-1)).toMatchObject({ kind: 'error', message: '読み込めません' })
  })

  test('AI 設定の各保存は戻り値で aiConfig を更新する', async () => {
    const s = useSettingsStore()
    await s.setAIFeature('inboxZero', 'openai', 'x')
    await s.setAIFeature('draft', 'openai', 'x', 'high')
    expect(callsOf('SetAIFeature').map((c) => c.args)).toEqual([
      ['inboxZero', 'openai', 'x', ''],
      ['draft', 'openai', 'x', 'high'],
    ])
    expect(s.aiConfig?.features.inboxZero.provider).toBe('openai')
    await s.setAIBaseURL('https://llm.example/v1')
    expect(s.aiConfig?.baseUrl).toBe('https://llm.example/v1')

    await s.setAIApiKey('anthropic', 'secret')
    expect(callsOf('SetAIApiKey')[0]?.args).toEqual(['anthropic', 'secret'])
    expect(s.aiConfig?.apiKeyProviders).toEqual(['anthropic'])

    await s.clearAIApiKey('anthropic')
    expect(s.aiConfig?.apiKeyProviders).toEqual([])

    await s.recordAIConsent('anthropic')
    expect(s.aiConfig?.consentedProviders).toEqual(['anthropic'])
  })

  test('AI 設定の保存失敗は AppError として投げ直し、state を変えない', async () => {
    const s = useSettingsStore()
    await s.load()
    failures.SetAIFeature = { cause: { code: 'VALIDATION', message: '不正', retryable: false } }
    const save = s.setAIFeature('draft', 'openai', '')
    await expect(save).rejects.toMatchObject({ code: 'VALIDATION' })
    expect(s.aiConfig?.features.draft.provider).toBe('anthropic')
  })

  test('start は冪等で、AI 設定とアプリ情報を 1 回だけ読む（更新の確認は通信しない）', async () => {
    const s = useSettingsStore()
    await s.start()
    await s.start()
    expect(callsOf('GetAIConfig')).toHaveLength(1)
    expect(callsOf('CheckForUpdate')).toHaveLength(0)
  })

  test('openExternal の失敗はエラーアラートにする', async () => {
    failures.OpenExternal = { code: 'VALIDATION', message: '開けません', retryable: false }
    const s = useSettingsStore()
    await s.openExternal('ftp://x')
    expect(useUiStore().alerts.at(-1)).toMatchObject({ kind: 'error', message: '開けません' })
  })

  test('MCP: 既定はオフ。設定の反映・トークンの発行と無効化は戻り値の状態で更新し、トークンの値は状態に残さない', async () => {
    const s = useSettingsStore()
    await s.loadMcp()
    expect(s.mcp).toMatchObject({ enabled: false, listening: false, hasToken: false })

    await s.setMcpConfig({ enabled: true, host: '127.0.0.1', port: 47650, allowNonLoopback: false })
    expect(callsOf('SetMCPConfig')[0]?.args).toEqual([
      { enabled: true, host: '127.0.0.1', port: 47650, allowNonLoopback: false },
    ])
    expect(s.mcp?.listening).toBe(true)

    const token = await s.issueMcpToken()
    expect(token).toBe('hmcp_example')
    expect(s.mcp?.hasToken).toBe(true)
    expect(JSON.stringify(s.mcp)).not.toContain('hmcp_example')

    await s.revokeMcpToken()
    expect(s.mcp?.hasToken).toBe(false)
  })

  test('MCP: 設定の検証エラーは AppError として投げ直し、状態を変えない', async () => {
    const s = useSettingsStore()
    await s.loadMcp()
    failures.SetMCPConfig = { code: 'VALIDATION', message: '不正', retryable: false }
    await expect(
      s.setMcpConfig({ enabled: true, host: '0.0.0.0', port: 47650, allowNonLoopback: false }),
    ).rejects.toMatchObject({ code: 'VALIDATION' })
    expect(s.mcp?.enabled).toBe(false)
  })

  test('ログ: フォルダを開く・書き出す', async () => {
    const s = useSettingsStore()
    await s.openLogFolder()
    expect(callsOf('OpenLogFolder')).toHaveLength(1)
    expect(await s.exportLogs()).toEqual({ saved: true, path: '/tmp/logs.zip' })
  })
})
