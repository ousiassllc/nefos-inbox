import { afterEach, describe, expect, test } from 'bun:test'
import { guardPageZoom } from './pageZoomGuard'

function wheel(target: EventTarget, init: WheelEventInit): WheelEvent {
  const ev = new WheelEvent('wheel', { bubbles: true, cancelable: true, deltaY: -40, ...init })
  // happy-dom の WheelEvent は ctrlKey を初期値から取り込まない（MouseEvent は取り込む）ので、ブラウザの実物と同じ値を直接置く。
  Object.defineProperty(ev, 'ctrlKey', { value: init.ctrlKey ?? false })
  target.dispatchEvent(ev)
  return ev
}

describe('guardPageZoom', () => {
  let off: (() => void) | undefined
  afterEach(() => off?.())

  test('Ctrl 付きのホイール（トラックパッドのピンチ）の既定の動作を止める', () => {
    off = guardPageZoom(document)
    expect(wheel(document.body, { ctrlKey: true }).defaultPrevented).toBe(true)
  })

  test('Ctrl なしのホイール（二本指スクロール・マウスホイール）は止めない', () => {
    off = guardPageZoom(document)
    expect(wheel(document.body, {}).defaultPrevented).toBe(false)
  })

  test('外したあとは止めない', () => {
    guardPageZoom(document)()
    expect(wheel(document.body, { ctrlKey: true }).defaultPrevented).toBe(false)
  })
})
