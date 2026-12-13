import { defineStore } from 'pinia'
import { ref } from 'vue'
import {
  AIService,
  AppService,
  LogService,
  MCPService,
  ThreadService,
} from '../../bindings/github.com/ousiassllc/nefos-inbox/internal/app'
import type {
  AIConfig,
  AIModelList,
  AppInfo,
  ExportLogsResult,
  MCPConfig,
  MCPStatus,
} from '../../bindings/github.com/ousiassllc/nefos-inbox/internal/app/dto'
import { aiModelsKey, normalizeAIConfig } from '../lib/aiConfig'
import { call, list, parseBindingError } from '../lib/api'
import { settings as msg } from '../lib/messages'
import { useUiStore } from './ui'

export const useSettingsStore = defineStore('settings', () => {
  const ui = useUiStore()
  const aiConfig = ref<AIConfig>()
  /** 送信先（プロバイダ・OpenAI 互換は Base URL。`aiModelsKey`）ごとの、最後に取得したモデル一覧。 */
  const aiModels = ref<Record<string, AIModelList>>({})
  const appInfo = ref<AppInfo>()
  const mcp = ref<MCPStatus>()
  let started = false

  /** 外部リンク（README・リリースノートのリンク）は ThreadService.OpenExternal のみで開く。失敗はトーストで知らせる。 */
  async function openExternal(url: string): Promise<void> {
    try {
      await call(ThreadService.OpenExternal(url))
    } catch (e) {
      ui.pushAlert(parseBindingError(e).message || msg.update.openFailed)
    }
  }

  /** AI 設定とアプリ情報を読み込む。失敗時はエラートーストを出して投げ直さない。 */
  async function load(): Promise<void> {
    try {
      const [cfg, info] = await Promise.all([
        call(AIService.GetAIConfig()),
        call(AppService.GetAppInfo()),
      ])
      aiConfig.value = normalizeAIConfig(cfg)
      appInfo.value = info
    } catch (e) {
      ui.pushAlert(parseBindingError(e).message || msg.loadFailed)
    }
  }

  /** MCP の設定と待ち受けの状態を読み込む。失敗時はエラートーストを出して投げ直さない。 */
  async function loadMcp(): Promise<void> {
    try {
      mcp.value = await call(MCPService.GetMCPStatus())
    } catch (e) {
      ui.pushAlert(parseBindingError(e).message || msg.loadFailed)
    }
  }

  async function setMcpConfig(cfg: MCPConfig): Promise<void> {
    mcp.value = await call(MCPService.SetMCPConfig(cfg))
  }

  /** トークンを（再）発行して値を返す。値は呼び出し側が 1 回だけ表示し、ストアには残さない。 */
  async function issueMcpToken(): Promise<string> {
    const res = await call(MCPService.IssueMCPToken())
    mcp.value = res.status
    return res.token
  }

  async function revokeMcpToken(): Promise<void> {
    mcp.value = await call(MCPService.RevokeMCPToken())
  }

  async function openLogFolder(): Promise<void> {
    await call(LogService.OpenLogFolder())
  }

  async function exportLogs(): Promise<ExportLogsResult> {
    return await call(LogService.ExportLogs())
  }

  /** 冪等。起動時に AI 設定とアプリ情報を読み込む。 */
  async function start(): Promise<void> {
    if (started) return
    started = true
    await load()
  }

  /** 機能（draft／threadAi／inboxZero）で使う AI・モデルを保存する（#376）。effort は draft・threadAi だけで、空は「モデルの既定」（#111）。 */
  async function setAIFeature(
    feature: string,
    provider: string,
    model: string,
    effort = '',
  ): Promise<void> {
    aiConfig.value = normalizeAIConfig(
      await call(AIService.SetAIFeature(feature, provider, model, effort)),
    )
  }

  /** OpenAI 互換の Base URL（つなぎ先の設定）を保存する。空は OpenAI の既定の送信先。 */
  async function setAIBaseURL(baseUrl: string): Promise<void> {
    aiConfig.value = normalizeAIConfig(await call(AIService.SetAIBaseURL(baseUrl)))
  }

  async function setAIApiKey(provider: string, apiKey: string): Promise<void> {
    aiConfig.value = normalizeAIConfig(await call(AIService.SetAIApiKey(provider, apiKey)))
  }

  async function clearAIApiKey(provider: string): Promise<void> {
    aiConfig.value = normalizeAIConfig(await call(AIService.ClearAIApiKey(provider)))
  }

  /** 送信への同意を保存する。baseUrl は OpenAI 互換のみ有効で、保存前に選んだ送信先にも同意できる。 */
  async function recordAIConsent(provider: string, baseUrl = ''): Promise<void> {
    aiConfig.value = normalizeAIConfig(await call(AIService.RecordAIConsent(provider, baseUrl)))
  }

  /** 送信先（provider と、OpenAI 互換の baseUrl）のモデル一覧を取得する。取得できないときも例外にせず、reason つきの空の一覧が入る（手入力へ切り替える）。 */
  async function loadAIModels(provider: string, baseUrl = ''): Promise<AIModelList> {
    const r = await call(AIService.ListAIModels(provider, baseUrl))
    const res = { ...r, models: list(r.models) }
    aiModels.value = { ...aiModels.value, [aiModelsKey(provider, baseUrl)]: res }
    return res
  }

  /** ChatGPT にログインする。accountId が空なら別のアカウントを追加し、指定したときはその登録で再ログインする。 */
  async function signInChatGPT(accountId: string): Promise<void> {
    aiConfig.value = normalizeAIConfig(await call(AIService.SignInChatGPT(accountId)))
  }

  async function cancelSignInChatGPT(): Promise<void> {
    await call(AIService.CancelSignInChatGPT())
  }

  /** 下書きに使う ChatGPT アカウントを切り替える（ログイン中のアカウントだけ）。 */
  async function selectChatGPTAccount(accountId: string): Promise<void> {
    aiConfig.value = normalizeAIConfig(await call(AIService.SelectChatGPTAccount(accountId)))
  }

  /** 選んだ ChatGPT アカウントだけログアウトする。OpenAI 側の失効を確認できたかを返す。 */
  async function signOutChatGPT(accountId: string): Promise<boolean> {
    const r = await call(AIService.SignOutChatGPT(accountId))
    aiConfig.value = normalizeAIConfig(r.config)
    return r.revocationConfirmed
  }

  /** 返信の下書きを生成する（cancelGenerate で中止できる。requestId は呼び出しごとに一意）。instruction は任意の「AI への指示」（保存しない）。 */
  const generateReplyDraft = (sessionId: string, requestId: string, instruction = '') =>
    call(AIService.GenerateReplyDraft(sessionId, requestId, instruction))

  /** 新規作成の下書きを生成する（#365）。instruction は必須の「AI への指示」、content は入力済みの件名・宛先。どちらも保存しない。 */
  const generateNewDraft = (...args: Parameters<typeof AIService.GenerateNewDraft>) =>
    call(AIService.GenerateNewDraft(...args))

  async function cancelGenerate(requestId: string): Promise<void> {
    await call(AIService.CancelGenerate(requestId))
  }

  /** 「You're using your ChatGPT plan」の確認を済みにする（そのアカウントでは以後出さない）。 */
  async function ackChatGPTPlanNotice(accountId: string): Promise<void> {
    aiConfig.value = normalizeAIConfig(await call(AIService.AckChatGPTPlanNotice(accountId)))
  }

  /** ログアウト済みの ChatGPT アカウントの登録を忘れる。 */
  async function removeChatGPTAccount(accountId: string): Promise<void> {
    aiConfig.value = normalizeAIConfig(await call(AIService.RemoveChatGPTAccount(accountId)))
  }

  return {
    aiConfig,
    aiModels,
    appInfo,
    mcp,
    load,
    loadMcp,
    setMcpConfig,
    issueMcpToken,
    revokeMcpToken,
    openLogFolder,
    exportLogs,
    start,
    openExternal,
    setAIFeature,
    setAIBaseURL,
    setAIApiKey,
    clearAIApiKey,
    recordAIConsent,
    loadAIModels,
    signInChatGPT,
    cancelSignInChatGPT,
    selectChatGPTAccount,
    signOutChatGPT,
    removeChatGPTAccount,
    ackChatGPTPlanNotice,
    generateReplyDraft,
    generateNewDraft,
    cancelGenerate,
  }
})
