import { describe, expect, test } from 'bun:test'
import { buildUpdateBanner, type UpdateBannerInput } from './updateBanner'

const log: string[] = []
function input(over: Partial<UpdateBannerInput> = {}): UpdateBannerInput {
  log.length = 0
  return {
    offer: { available: true, version: '0.2.0', currentVersion: '0.1.0' },
    status: { stage: 'none' },
    autoUpdate: false,
    installing: false,
    install: () => log.push('install'),
    restart: () => log.push('restart'),
    skip: (v) => log.push(`skip:${v}`),
    ...over,
  }
}

describe('buildUpdateBanner', () => {
  test('新しい版: 見出し・今すぐ更新・あとで', () => {
    const b = buildUpdateBanner(input())
    expect(b?.message).toBe('新しい版 0.2.0 があります（今は 0.1.0）')
    b?.action?.run()
    b?.secondary?.run()
    expect(log).toEqual(['install', 'skip:0.2.0'])
  })

  test('今すぐ更新の最中はボタンをロード中にする', () => {
    expect(buildUpdateBanner(input({ installing: true }))?.action?.loading).toBe(true)
    expect(buildUpdateBanner(input())?.action?.loading).toBe(false)
  })

  test('新しい版がなく、進みもなければ出さない', () => {
    expect(buildUpdateBanner(input({ offer: { available: false } }))).toBeUndefined()
    expect(buildUpdateBanner(input({ offer: undefined }))).toBeUndefined()
  })

  test('あとで にした版は出さない。別の版は出す', () => {
    expect(buildUpdateBanner(input({ dismissed: '0.2.0' }))).toBeUndefined()
    expect(buildUpdateBanner(input({ dismissed: '0.1.9' }))).toBeDefined()
  })

  test('ready は「再起動して更新」とあとで。注意の文面を添える', () => {
    const b = buildUpdateBanner(
      input({
        autoUpdate: true,
        status: { stage: 'ready', version: '0.2.0', message: '前回は完了しませんでした。' },
      }),
    )
    expect(b?.message).toBe('新しい版 0.2.0 の準備ができました 前回は完了しませんでした。')
    b?.action?.run()
    b?.secondary?.run()
    expect(log).toEqual(['restart', 'skip:0.2.0'])
  })

  test('ready で あとで にした版は出さない', () => {
    const b = buildUpdateBanner(
      input({ autoUpdate: true, status: { stage: 'ready', version: '0.2.0' }, dismissed: '0.2.0' }),
    )
    expect(b).toBeUndefined()
  })

  test('ダウンロード中は操作なし', () => {
    const b = buildUpdateBanner(
      input({ autoUpdate: true, status: { stage: 'downloading', version: '0.2.0' } }),
    )
    expect(b?.message).toBe('新しい版 0.2.0 をダウンロードしています')
    expect(b?.action).toBeUndefined()
    expect(b?.secondary).toBeUndefined()
  })

  test('「今すぐ更新」を押したあとの進みは、自動アップデートがオフでも出す', () => {
    const b = buildUpdateBanner(
      input({ installing: true, status: { stage: 'downloading', version: '0.2.0' } }),
    )
    expect(b?.message).toContain('ダウンロードしています')
  })

  test('失敗は文面と、知らされた版があれば今すぐ更新（取り直し）。無ければ操作なし', () => {
    const failed = { stage: 'failed', version: '0.2.0', message: '失敗しました。' } as const
    const b = buildUpdateBanner(input({ autoUpdate: true, status: failed }))
    expect(b?.message).toBe('失敗しました。')
    expect(b?.action?.label).toBe('今すぐ更新')
    const none = buildUpdateBanner(
      input({ autoUpdate: true, status: failed, offer: { available: false } }),
    )
    expect(none?.message).toBe('失敗しました。')
    expect(none?.action).toBeUndefined()
  })

  test('自動アップデートがオフなら、進みがあっても新しい版のお知らせだけ', () => {
    const b = buildUpdateBanner(input({ status: { stage: 'ready', version: '0.2.0' } }))
    expect(b?.message).toBe('新しい版 0.2.0 があります（今は 0.1.0）')
  })
})
