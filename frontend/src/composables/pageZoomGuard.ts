// 画面全体のピンチズームを止める（#477）。Windows（WebView2）はトラックパッドのピンチを Ctrl 付きのホイールとして届け、
// 既定の動作（ページの拡大）を許すと、レイアウトの表示領域だけが拡大・移動して UI が右下へずれ、上と左に余白が出て右端が切れる。
// Ctrl 付きのホイールだけ既定の動作を止める。Ctrl なしのホイール（二本指スクロール・マウスホイール）は止めず、一覧や本文のスクロールはそのまま動く。

/**
 * 文書（アプリ本体・メール本文の iframe の文書）に、ピンチによるページ拡大を止めるリスナーを付ける。外す関数を返す。
 * window・document・body へのホイールのリスナーは、passive を明示しないと passive 扱いになって preventDefault が効かないので、passive: false を付ける。
 */
export function guardPageZoom(doc: Document): () => void {
  const onWheel = (ev: WheelEvent): void => {
    if (ev.ctrlKey) ev.preventDefault()
  }
  doc.addEventListener('wheel', onWheel, { passive: false })
  return () => doc.removeEventListener('wheel', onWheel)
}
