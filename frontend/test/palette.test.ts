import { describe, expect, test } from 'bun:test'
import { readFileSync } from 'node:fs'
import { contrastRatio, parseHex, relativeLuminance } from '../src/lib/contrast'
import {
  ACCOUNT_COLOR_KEYS,
  accountColorVar,
  accountTextVar,
  isAccountColorKey,
} from '../src/lib/palette'

const css = readFileSync(new URL('../src/styles/tokens.css', import.meta.url), 'utf8')
const darkStart = css.indexOf('@media (prefers-color-scheme: dark)')
const darkEnd = css.indexOf('@media (prefers-reduced-motion')

function vars(block: string): Record<string, string> {
  const out: Record<string, string> = {}
  for (const m of block.matchAll(/(--[a-z0-9-]+):\s*(#[0-9a-fA-F]{3,6})\s*;/g)) out[m[1]] = m[2]
  return out
}

// ライトの --row-hover は var(--accent-soft)（従来のホバーと同じ値）なので、値の解決はここで行う。
const light = vars(css.slice(0, darkStart))
light['--row-hover'] = light['--accent-soft']
const dark = { ...light, ...vars(css.slice(darkStart, darkEnd)) }

// 帯・チップが載り得る背景。ページ（--bone）とカード（--surface）では 4.5:1、ホバー/選択（--row-hover・--accent-soft）では
// 非テキストの UI（帯）の基準 3:1 を満たす。
const BACKGROUNDS = ['--bone', '--surface']
const HOVER_BACKGROUNDS = ['--accent-soft', '--row-hover']

describe('contrast', () => {
  test('白と黒は 21:1', () => {
    expect(contrastRatio('#ffffff', '#000000')).toBeCloseTo(21, 5)
    expect(contrastRatio('#000', '#fff')).toBeCloseTo(21, 5)
  })

  test('同色は 1:1', () => {
    expect(contrastRatio('#336699', '#336699')).toBeCloseTo(1, 5)
  })

  test('相対輝度（sRGB の閾値付近）', () => {
    expect(relativeLuminance(parseHex('#ffffff'))).toBeCloseTo(1, 5)
    expect(relativeLuminance(parseHex('#000000'))).toBe(0)
    expect(relativeLuminance(parseHex('#808080'))).toBeCloseTo(0.2159, 3)
  })

  test('不正な色は例外', () => {
    expect(() => parseHex('red')).toThrow()
  })
})

describe('ガイドの色トークン', () => {
  test('文字（--ink）は背景（--bone・--surface）で 4.5:1 以上（ライト・ダーク）', () => {
    for (const v of [light, dark]) {
      for (const name of ['--bone', '--surface']) {
        expect(contrastRatio(v['--ink'], v[name])).toBeGreaterThanOrEqual(4.5)
      }
    }
  })

  test('補助テキスト（--mute）は通常の文字色より薄い（区別できる）', () => {
    for (const v of [light, dark]) {
      expect(contrastRatio(v['--mute'], v['--bone'])).toBeLessThan(
        contrastRatio(v['--ink'], v['--bone']),
      )
    }
  })

  test('状態色（--success・--warning・--danger・--info）は背景（--bone・--surface）で 4.5:1 以上', () => {
    for (const v of [light, dark]) {
      for (const state of ['--success', '--warning', '--danger', '--info']) {
        for (const name of ['--bone', '--surface']) {
          expect(contrastRatio(v[state], v[name])).toBeGreaterThanOrEqual(4.5)
        }
      }
    }
  })
})

// ダークの地・面・行ホバー・選択（#544・#545）。地は平らなベタ #0e0e0e、面は不透明の #1c1c1a、行ホバー #262624、選択 #2a2a2a。
// ライトの --row-hover は従来のホバー（--accent-soft）と同じで、ライトの見た目は変えない。
describe('ダークの地・面・行ホバー・選択（#545）', () => {
  const darkOwn = vars(css.slice(darkStart, darkEnd))

  test('値はガイドどおり（旧値 #050505・#141414 を使わない）', () => {
    expect(darkOwn['--bone']).toBe('#0e0e0e')
    expect(darkOwn['--surface']).toBe('#1c1c1a')
    expect(darkOwn['--row-hover']).toBe('#262624')
    expect(darkOwn['--accent-soft']).toBe('#2a2a2a')
  })

  test('ライトは変えない（--row-hover は従来のホバーと同じ --accent-soft）', () => {
    expect(light['--bone']).toBe('#f5f5f4')
    expect(light['--surface']).toBe('#ffffff')
    expect(light['--accent-soft']).toBe('#e7e7e5')
    expect(css).toMatch(/:root \{[^@]*--row-hover: var\(--accent-soft\);/)
  })

  // --mute-on-soft は --mute を --ink へ 15% 寄せた値（sRGB の color-mix）。
  const mix = (a: string, b: string, aRatio: number) => {
    const ca = parseHex(a)
    const cb = parseHex(b)
    const h = (x: number, y: number) =>
      Math.round(x * aRatio + y * (1 - aRatio))
        .toString(16)
        .padStart(2, '0')
    return `#${h(ca.r, cb.r)}${h(ca.g, cb.g)}${h(ca.b, cb.b)}`
  }

  test('--mute は面（--surface）の上で、--mute-on-soft はホバー（--row-hover）・選択（--accent-soft）の上で 4.5:1 以上', () => {
    expect(css).toContain('--mute-on-soft: color-mix(in srgb, var(--mute) 85%, var(--ink));')
    expect(contrastRatio(dark['--mute'], dark['--surface'])).toBeGreaterThanOrEqual(4.5)
    const muteOnSoft = mix(dark['--mute'], dark['--ink'], 0.85)
    for (const bg of [dark['--row-hover'], dark['--accent-soft']]) {
      expect(contrastRatio(muteOnSoft, bg)).toBeGreaterThanOrEqual(4.5)
    }
  })

  // 状態色の 10% の地（--surface に重ねる）の上の補助文字（#551）。Dark だけ --mute-on-soft に切り替える。
  test('Dark の --warning-soft の地では --mute-on-soft が、ドロップ中（--accent-soft に重なる）は --ink が 4.5:1 以上', () => {
    const muteOnSoft = mix(dark['--mute'], dark['--ink'], 0.85)
    const warningOnSurface = mix(dark['--warning'], dark['--surface'], 0.1)
    const warningOnDrop = mix(dark['--warning'], dark['--accent-soft'], 0.1)
    expect(contrastRatio(dark['--mute'], warningOnSurface)).toBeLessThan(4.5)
    expect(contrastRatio(muteOnSoft, warningOnSurface)).toBeGreaterThanOrEqual(4.5)
    expect(contrastRatio(muteOnSoft, warningOnDrop)).toBeLessThan(4.5)
    expect(contrastRatio(dark['--ink'], warningOnDrop)).toBeGreaterThanOrEqual(4.5)
  })

  test('Dark の中立・情報のピル（--mute の 10% の地）では --mute-on-soft が 4.5:1 以上（--info は --mute と同じ値）', () => {
    expect(dark['--info']).toBe(dark['--mute'])
    const muteOnSoft = mix(dark['--mute'], dark['--ink'], 0.85)
    const pill = mix(dark['--mute'], dark['--surface'], 0.1)
    expect(contrastRatio(dark['--mute'], pill)).toBeLessThan(4.5)
    expect(contrastRatio(muteOnSoft, pill)).toBeGreaterThanOrEqual(4.5)
  })
})

describe('palette', () => {
  test('10 色・Go 側と同じ順序', () => {
    expect([...ACCOUNT_COLOR_KEYS]).toEqual([
      'red',
      'orange',
      'amber',
      'green',
      'teal',
      'cyan',
      'blue',
      'indigo',
      'purple',
      'pink',
    ])
    expect(isAccountColorKey('teal')).toBe(true)
    expect(isAccountColorKey('black')).toBe(false)
    expect(accountColorVar('red')).toBe('var(--account-red)')
    expect(accountTextVar('red')).toBe('var(--account-red-text)')
  })

  const themes: [string, Record<string, string>][] = [
    ['ライト', light],
    ['ダーク', dark],
  ]
  for (const [theme, v] of themes) {
    for (const key of ACCOUNT_COLOR_KEYS) {
      test(`${theme}: ${key} は帯はページ・カードの背景で 4.5:1 以上（ホバーでは 3:1 以上）、チップ文字は 4.5:1 以上`, () => {
        const bg = v[`--account-${key}`]
        const fg = v[`--account-${key}-text`]
        expect(bg).toBeDefined()
        expect(fg).toBeDefined()
        for (const name of BACKGROUNDS) {
          expect(contrastRatio(bg, v[name])).toBeGreaterThanOrEqual(4.5)
        }
        for (const name of HOVER_BACKGROUNDS) {
          expect(contrastRatio(bg, v[name])).toBeGreaterThanOrEqual(3)
        }
        expect(contrastRatio(bg, fg)).toBeGreaterThanOrEqual(4.5)
      })
    }
  }
})
