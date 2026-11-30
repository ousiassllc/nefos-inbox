// Ousiass デザインガイド準拠の回帰テスト（C6・C7・#481）。ドロップ中の補助文字の色を確かめる。
import { describe, expect, test } from 'bun:test'
import { readFileSync } from 'node:fs'
import { parse } from '@vue/compiler-sfc'

describe('ドロップ中の補助文字は、コアトークン --mute を上書きせず局所変数で解く（C6・C7・#481）', () => {
  const read = (rel: string) =>
    parse(readFileSync(new URL(`./${rel}`, import.meta.url), 'utf8')).descriptor.styles[0].content

  test('ドロップ中の ComposePane は --compose-mute を --mute-on-soft にし、--mute を再定義しない', () => {
    const style = read('ComposePane.vue')
    expect(style).toMatch(
      /\.compose-pane\.file-drop-target-active \{[^}]*--compose-mute: var\(--mute-on-soft\);/,
    )
    expect(style).not.toMatch(/(^|[\s{;])--mute:/)
  })

  test.each([
    'AttachmentBar.vue',
    'ComposeFields.vue',
    'SenderField.vue',
    'ai/AiDraftInstruction.vue',
    'ai/UsageLimitNotice.vue',
  ])('%s の補助文字は --compose-mute に追従する（既定は --mute のまま）', (rel) => {
    expect(read(rel)).toMatch(/color: var\(--compose-mute, var\(--mute\)\);/)
  })
})
