import { describe, expect, test } from 'bun:test'
import { normalizeLinkUrl } from '.'

describe('normalizeLinkUrl', () => {
  test('スキームの扱い', () => {
    expect(normalizeLinkUrl('https://a.example')).toBe('https://a.example')
    expect(normalizeLinkUrl('mailto:a@b.example')).toBe('mailto:a@b.example')
    expect(normalizeLinkUrl('a.example/x')).toBe('https://a.example/x')
    expect(normalizeLinkUrl('a@b.example')).toBe('mailto:a@b.example')
    expect(normalizeLinkUrl('javascript:alert(1)')).toBeUndefined()
    expect(normalizeLinkUrl('data:text/html,x')).toBeUndefined()
    expect(normalizeLinkUrl('//evil.example')).toBeUndefined()
    expect(normalizeLinkUrl(' ')).toBeUndefined()
    for (const u of ['example.com:8080/path', 'localhost:3000', 'a.example:80?q=1'])
      expect(normalizeLinkUrl(u)).toBe(`https://${u}`)
    expect(normalizeLinkUrl('vbscript:msgbox(1)')).toBeUndefined()
  })

  test('「スキーム:数字」や範囲外ポートは https:// を補わず拒否する', () => {
    for (const u of [
      'tel:0312345678',
      'callto:123456',
      'fax:0312345678',
      'sms:12345',
      'javascript:1',
    ])
      expect(normalizeLinkUrl(u)).toBeUndefined()
    for (const u of ['x:99999', 'a.example:70000', 'a.example:0', 'localhost:65536'])
      expect(normalizeLinkUrl(u)).toBeUndefined()
    expect(normalizeLinkUrl('mailto:123')).toBe('mailto:123')
    expect(normalizeLinkUrl('a.example:65535')).toBe('https://a.example:65535')
    expect(normalizeLinkUrl('127.0.0.1:8080/x')).toBe('https://127.0.0.1:8080/x')
  })

  test('スキーム付きでもホスト空の http(s):// や宛先空の mailto: は拒否する', () => {
    for (const u of [
      'https://',
      'http://',
      'http://:80',
      'https:///a',
      'https://.',
      'https://..',
      'mailto:',
      'mailto:?subject=x',
      'mailto:@',
    ])
      expect(normalizeLinkUrl(u)).toBeUndefined()
    expect(normalizeLinkUrl('http://a.example')).toBe('http://a.example')
    expect(normalizeLinkUrl('https://a.example:8080/x?q=1#h')).toBe(
      'https://a.example:8080/x?q=1#h',
    )
    expect(normalizeLinkUrl('mailto:a@b.example?subject=x')).toBe('mailto:a@b.example?subject=x')
  })
})
